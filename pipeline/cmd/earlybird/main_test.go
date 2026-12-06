package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string // substring; empty = don't check
		wantStderr string // substring; empty = don't check
	}{
		{name: "no args prints usage", args: nil, wantCode: exitUsage, wantStderr: "Usage: earlybird"},
		{name: "help", args: []string{"help"}, wantCode: exitOK, wantStdout: "Commands:"},
		{name: "--help", args: []string{"--help"}, wantCode: exitOK, wantStdout: "Commands:"},
		{name: "unknown command", args: []string{"frobnicate"}, wantCode: exitUsage, wantStderr: `unknown command "frobnicate"`},
		{name: "stub reports not implemented", args: []string{"poll"}, wantCode: exitFailure, wantStderr: "not implemented yet (planned for Phase 2)"},
		{name: "subcommand -h", args: []string{"poll", "-h"}, wantCode: exitOK, wantStderr: "Usage of earlybird poll"},
		{name: "unknown flag", args: []string{"poll", "--nope"}, wantCode: exitUsage, wantStderr: "flag provided but not defined"},
		{name: "unexpected positional arg", args: []string{"poll", "extra"}, wantCode: exitUsage, wantStderr: "unexpected arguments"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			got := run(context.Background(), tt.args, &stdout, &stderr)

			if got != tt.wantCode {
				t.Errorf("exit code = %d, want %d\nstderr: %s", got, tt.wantCode, stderr.String())
			}
			if tt.wantStdout != "" && !strings.Contains(stdout.String(), tt.wantStdout) {
				t.Errorf("stdout = %q, want substring %q", stdout.String(), tt.wantStdout)
			}
			if tt.wantStderr != "" && !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want substring %q", stderr.String(), tt.wantStderr)
			}
		})
	}
}

// Every command must be reachable by name and listed in help exactly once.
func TestCommandsAreUniqueAndListed(t *testing.T) {
	var help bytes.Buffer
	printUsage(&help)

	seen := map[string]bool{}
	for _, c := range commands() {
		if seen[c.name] {
			t.Errorf("duplicate command %q", c.name)
		}
		seen[c.name] = true

		if _, ok := lookup(c.name); !ok {
			t.Errorf("lookup(%q) failed", c.name)
		}
		if !strings.Contains(help.String(), "  "+c.name+" ") {
			t.Errorf("help does not list %q", c.name)
		}
	}
}
