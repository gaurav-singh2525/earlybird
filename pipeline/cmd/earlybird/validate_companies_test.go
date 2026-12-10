package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestValidateCompanies(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string // exact
		wantStderr string // exact
	}{
		{
			name:       "valid file",
			args:       []string{"validate-companies", "-file", "testdata/companies_valid.yaml"},
			wantCode:   exitOK,
			wantStdout: "testdata/companies_valid.yaml: 2 companies OK\n",
		},
		{
			name:     "invalid file reports every problem with file:line",
			args:     []string{"validate-companies", "-file", "testdata/companies_invalid.yaml"},
			wantCode: exitFailure,
			wantStderr: `testdata/companies_invalid.yaml:10: company "acme": bord: unknown field (allowed: id, name, domain, ats, board, region_hint, added_by, verified_at)
testdata/companies_invalid.yaml:12: company "acme-two": domain: must be a bare hostname like acme.com, not a URL
testdata/companies_invalid.yaml:12: company "acme-two": board: greenhouse board "Acme" is already listed as company "acme" (line 2)
earlybird validate-companies: 3 problem(s) in testdata/companies_invalid.yaml
`,
		},
		{
			name:       "missing file",
			args:       []string{"validate-companies", "-file", "testdata/nope.yaml"},
			wantCode:   exitFailure,
			wantStderr: "earlybird validate-companies: open testdata/nope.yaml: no such file or directory\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			got := run(context.Background(), tt.args, &stdout, &stderr)
			if got != tt.wantCode {
				t.Errorf("exit code = %d, want %d", got, tt.wantCode)
			}
			if stdout.String() != tt.wantStdout {
				t.Errorf("stdout:\n%s\nwant:\n%s", stdout.String(), tt.wantStdout)
			}
			if stderr.String() != tt.wantStderr {
				t.Errorf("stderr:\n%s\nwant:\n%s", stderr.String(), tt.wantStderr)
			}
		})
	}
}

func TestValidateCompaniesUsage(t *testing.T) {
	var stdout, stderr bytes.Buffer
	got := run(context.Background(), []string{"validate-companies", "extra.yaml"}, &stdout, &stderr)
	if got != exitUsage || !strings.Contains(stderr.String(), "unexpected arguments") {
		t.Errorf("exit %d, stderr %q; want usage error (did you mean -file extra.yaml?)", got, stderr.String())
	}
}
