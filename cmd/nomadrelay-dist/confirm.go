package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Lakamark/nomad-relay-dist/internal/git"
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
		label = "configured repository (see nomadrelay-dist.json)"
	}
	_, err := fmt.Fprintf(w, "Publish %s to %s [%s]?\n%s -> %s\nType yes to publish: ",
		p.Name, printable(label), printable(p.Branch), target, p.Commit)
	if err != nil {
		return err
	}
	return readConsent(ctx, os.Stdin)
}

func readConsent(ctx context.Context, in io.Reader) error {
	answer := make(chan bool, 1)
	go func() {
		line, err := bufio.NewReader(in).ReadString('\n')
		answer <- err == nil && strings.TrimSpace(line) == "yes"
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case yes := <-answer:
		if !yes {
			return fmt.Errorf("publication canceled")
		}
		return ctx.Err()
	}
}
