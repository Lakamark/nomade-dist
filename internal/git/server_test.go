package git

import (
	"net"
	"sync"
	"testing"
	"time"
)

// newBlockingGitServer starts a local TCP server that accepts
// a connection without completing the TLS handshake.
func newBlockingGitServer(
	t testing.TB,
	onConnect func(),
) (string, <-chan struct{}) {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("unable to create listener: %v", err)
	}

	connected := make(chan struct{})
	done := make(chan struct{})

	var wg sync.WaitGroup

	t.Cleanup(func() {
		close(done)
		listener.Close()
		wg.Wait()
	})

	wg.Go(func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}

		defer conn.Close()

		if err := conn.SetReadDeadline(
			time.Now().Add(5 * time.Second),
		); err != nil {
			return
		}

		var buffer [1]byte

		if _, err := conn.Read(buffer[:]); err != nil {
			return
		}

		close(connected)

		if onConnect != nil {
			onConnect()
		}

		<-done
	})

	remote := "https://" + listener.Addr().String() + "/repository"

	return remote, connected
}
