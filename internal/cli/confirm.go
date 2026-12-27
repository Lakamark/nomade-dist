package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/Lakamark/nomade-dist/internal/git"
)

func canPrompt(stderr io.Writer) bool {
	out, ok := stderr.(*os.File)
	if !ok || os.Getenv("CI") != "" {
		return false
	}
	inTTY, _ := terminal(os.Stdin)
	outTTY, _ := terminal(out)
	return inTTY && outTTY
}

func confirmPush(ctx context.Context, w io.Writer, p git.Preparation, target string) error {
	label := remoteLabel(p.Remote)

	if label == "" && !strings.ContainsAny(p.Remote, "@?#") && !strings.Contains(p.Remote, "://") {
		label = p.Remote
	}

	if label == "" {
		label = "configured repository (see nomade-dist.json)"
	}

	_, err := fmt.Fprintf(w, "Publish %s to %s [%s]?\n%s -> %s\nType yes to publish: ",
		p.Name, printable(label), printable(p.Branch), target, p.Commit)

	if err != nil {
		return err
	}

	return readPublicationConsent(ctx, os.Stdin)
}

// readPublicationConsent reads explicit publication consent and
// normalizes console EOF handling across publication commands.
//
// On Windows, console reads may return EOF before the interrupt
// signal reaches the Go runtime. Allow a pending interruption
// to propagate before treating EOF as a declined publication.
func readPublicationConsent(ctx context.Context, in io.Reader) error {
	err := readConsent(ctx, in)

	if !errors.Is(err, io.EOF) {
		return err
	}

	if runtime.GOOS == "windows" {
		return resolveConsentEOF(ctx)
	}

	return fmt.Errorf("publication canceled")
}

func readConsent(ctx context.Context, in io.Reader) error {
	result := make(chan error, 1)

	go func() {
		line, err := bufio.NewReader(in).ReadString('\n')

		if err != nil {
			result <- err
			return
		}

		if strings.TrimSpace(line) != "yes" {
			result <- fmt.Errorf("publication canceled")
			return
		}

		result <- nil
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()

	case err := <-result:
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}

		return err
	}
}

// resolveConsentEOF allows a pending console interrupt to reach
// the context before treating EOF as a declined publication.
func resolveConsentEOF(ctx context.Context) error {
	const interruptGracePeriod = 100 * time.Millisecond

	timer := time.NewTimer(interruptGracePeriod)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()

	case <-timer.C:
		if err := ctx.Err(); err != nil {
			return err
		}

		return fmt.Errorf("publication canceled")
	}
}
