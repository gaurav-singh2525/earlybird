package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
)

// Exit codes follow the Unix convention also used by Go's flag package.
const (
	exitOK      = 0 // success
	exitFailure = 1 // the command ran and failed
	exitUsage   = 2 // the command was called incorrectly
)

var (
	// errUsage marks errors caused by bad arguments (exit code 2).
	errUsage = errors.New("invalid usage")
	// errNotImplemented is returned by subcommands that are not built yet.
	errNotImplemented = errors.New("not implemented yet")
)

// command is one subcommand of the CLI.
type command struct {
	name    string
	summary string
	run     func(ctx context.Context, args []string, stdout, stderr io.Writer) error
}

// commands returns every subcommand in the order shown by help.
// A slice (not a map) keeps the help output in a stable, deliberate order.
func commands() []command {
	return []command{
		stub("poll", "Fetch due ATS boards, detect new/changed/closed jobs", "Phase 2"),
		stub("extract", "Extract structured fields for relevant jobs (rules, then LLM)", "Phase 4"),
		stub("publish", "Write public snapshots, per-job JSON and RSS to R2", "Phase 5"),
		stub("notify", "Send Telegram alerts and channel posts for new matches", "Phase 6"),
		{name: "validate-companies", summary: "Check data/companies.yaml (schema, duplicates)", run: runValidateCompanies},
		stub("validate-board", "Check that one ATS board exists and returns jobs", "Phase 2"),
		stub("eval", "Measure extraction accuracy on the labelled set", "Phase 4"),
	}
}

// stub builds a placeholder subcommand. It already owns a FlagSet so that
// `earlybird <cmd> -h` works, and real flags can be added when it is built.
func stub(name, summary, phase string) command {
	return command{
		name:    name,
		summary: fmt.Sprintf("%s (%s)", summary, phase),
		run: func(_ context.Context, args []string, _, stderr io.Writer) error {
			fs := newFlagSet(name, stderr)
			if err := parseFlags(fs, args); err != nil {
				return err
			}
			return fmt.Errorf("%w (planned for %s)", errNotImplemented, phase)
		},
	}
}

// run dispatches args to a subcommand and returns the process exit code.
// It takes its inputs and outputs as parameters (instead of using os.Args and
// os.Stdout directly) so tests can call it like a normal function.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return exitUsage
	}

	switch args[0] {
	case "help", "-h", "-help", "--help":
		printUsage(stdout)
		return exitOK
	}

	cmd, ok := lookup(args[0])
	if !ok {
		fmt.Fprintf(stderr, "earlybird: unknown command %q\n\n", args[0])
		printUsage(stderr)
		return exitUsage
	}

	err := cmd.run(ctx, args[1:], stdout, stderr)
	switch {
	case err == nil:
		return exitOK
	case errors.Is(err, flag.ErrHelp):
		return exitOK // `earlybird <cmd> -h` printed its help
	case errors.Is(err, errUsage):
		fmt.Fprintf(stderr, "earlybird %s: %v\n", cmd.name, err)
		return exitUsage
	default:
		fmt.Fprintf(stderr, "earlybird %s: %v\n", cmd.name, err)
		return exitFailure
	}
}

func lookup(name string) (command, bool) {
	for _, c := range commands() {
		if c.name == name {
			return c, true
		}
	}
	return command{}, false
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, "Usage: earlybird <command> [flags]\n\nCommands:\n")
	for _, c := range commands() {
		fmt.Fprintf(w, "  %-20s %s\n", c.name, c.summary)
	}
	fmt.Fprint(w, "\nRun 'earlybird <command> -h' for command flags.\n")
}

// newFlagSet returns a FlagSet that reports errors instead of exiting, so run
// decides the exit code and tests can observe it.
func newFlagSet(name string, output io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet("earlybird "+name, flag.ContinueOnError)
	fs.SetOutput(output)
	return fs
}

// parseFlags parses args and rejects leftover positional arguments.
func parseFlags(fs *flag.FlagSet, args []string) error {
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return err
		}
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("%w: unexpected arguments %q", errUsage, fs.Args())
	}
	return nil
}
