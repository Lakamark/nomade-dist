package git

import (
	"net"
	"testing"
)

// newSilentRemote starts a local TCP server that accepts a
// connection without completing the TLS handshake.
//
// The returned channel is closed when a connection is accepted.
// All server resources are released automatically after the test.
func newSilentRemote(t *testing.T) (string, <-chan struct{}) {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("start silent server: %v", err)
	}

	accepted := make(chan struct{})
	release := make(chan struct{})
	done := make(chan struct{})

	go func() {
		defer close(done)

		connection, err := listener.Accept()
		if err != nil {
			return
		}
		defer connection.Close()

		close(accepted)

		// Keep the connection open without sending a response.
		<-release
	}()

	t.Cleanup(func() {
		close(release)
		listener.Close()
		<-done
	})

	remote := "https://" + listener.Addr().String() + "/core.git"

	return remote, accepted
}

// isolateNetworkTestConfig isolates Git network tests from
// external configuration, proxies and interactive prompts.
func isolateNetworkTestConfig(t *testing.T) {
	t.Helper()

	isolateGitConfig(t)

	t.Setenv("GIT_ALLOW_PROTOCOL", "https")
	t.Setenv("GIT_TERMINAL_PROMPT", "0")
	t.Setenv("NO_PROXY", "*")
	t.Setenv("HTTP_PROXY", "")
	t.Setenv("HTTPS_PROXY", "")
	t.Setenv("ALL_PROXY", "")
}

// assertRemoteConnectionAccepted verifies that the operation
// reached the local server.
func assertRemoteConnectionAccepted(
	t *testing.T,
	accepted <-chan struct{},
) {
	t.Helper()

	select {
	case <-accepted:
	default:
		t.Fatal("silent server did not receive a connection")
	}
}
