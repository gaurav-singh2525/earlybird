 // Command earlybird is the Earlybird pipeline CLI.
//
// It is one binary with subcommands (poll, extract, publish, notify, …) that the
// scheduled GitHub Actions workflows run. See README sections 4.2 and 8–11.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// Cancel ctx on Ctrl-C (SIGINT) or SIGTERM. GitHub Actions sends these when a
	// run is cancelled or times out, so long-running commands can stop cleanly
	// (e.g. not write half-finished state) instead of being killed mid-write.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)

	// os.Exit skips deferred calls, so release the signal handler explicitly.
	stop()
	os.Exit(code)
}
