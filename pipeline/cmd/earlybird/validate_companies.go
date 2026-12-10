package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/gaurav-singh2525/earlybird/pipeline/internal/companies"
)

// runValidateCompanies checks a companies file and reports every problem as
// "path:line: message", the format editors and CI logs link to the source.
func runValidateCompanies(_ context.Context, args []string, stdout, stderr io.Writer) error {
	fs := newFlagSet("validate-companies", stderr)
	file := fs.String("file", "data/companies.yaml", "path to the companies file")
	if err := parseFlags(fs, args); err != nil {
		return err
	}

	data, err := os.ReadFile(*file)
	if err != nil {
		return err
	}

	list, problems := companies.Parse(data)
	problems = append(problems, companies.Validate(list, time.Now().UTC())...)

	if len(problems) > 0 {
		companies.SortProblems(problems)
		for _, p := range problems {
			if p.Line > 0 {
				fmt.Fprintf(stderr, "%s:%d: %s\n", *file, p.Line, p)
			} else {
				fmt.Fprintf(stderr, "%s: %s\n", *file, p)
			}
		}
		return fmt.Errorf("%d problem(s) in %s", len(problems), *file)
	}

	fmt.Fprintf(stdout, "%s: %d companies OK\n", *file, len(list))
	return nil
}
