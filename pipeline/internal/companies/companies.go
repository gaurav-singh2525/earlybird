// Package companies reads and checks data/companies.yaml: the list of ATS job
// boards the pipeline polls (blueprint §7.1).
//
// Parse and Validate never stop at the first mistake. They return every
// Problem they find, each with a line number, so one CI run shows everything
// that is wrong with a pull request that adds many boards.
package companies

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// Company is one job board to poll. Every field is a string so that YAML never
// converts a value behind our back (a board named 0123 stays "0123"); Validate
// checks the formats.
type Company struct {
	ID         string `yaml:"id"`          // lowercase slug, unique
	Name       string `yaml:"name"`        // display name
	Domain     string `yaml:"domain"`      // company's bare domain, e.g. acme.com
	ATS        string `yaml:"ats"`         // one of ATSNames
	Board      string `yaml:"board"`       // board token / slug for that ATS
	RegionHint string `yaml:"region_hint"` // one of RegionHints
	AddedBy    string `yaml:"added_by"`    // one of AddedBy
	VerifiedAt string `yaml:"verified_at"` // YYYY-MM-DD, last time a human or the agent confirmed the board

	// Line is the entry's line in the source file (0 if unknown). Not part of the file format.
	Line int `yaml:"-"`
}

// Allowed values. Slices (not maps) so error messages list them in a stable order.
var (
	ATSNames    = []string{"greenhouse", "lever", "ashby", "smartrecruiters", "workable", "recruitee"}
	RegionHints = []string{"india", "global", "apac"}
	AddedBy     = []string{"seed", "agent", "maintainer"}
)

// subdomainATS are the ATS whose board is a DNS subdomain ({board}.recruitee.com),
// so the board must be a valid DNS label.
var subdomainATS = []string{"recruitee", "workable"}

// knownKeys is every key a company entry may have. Anything else is a typo.
var knownKeys = []string{"id", "name", "domain", "ats", "board", "region_hint", "added_by", "verified_at"}

const (
	maxIDLen    = 64
	maxNameLen  = 200
	dateLayout  = "2006-01-02"
	futureSlack = 24 * time.Hour // maintainers in IST are up to 5.5 h ahead of CI's UTC clock
)

var (
	// idRe: lowercase letters and digits in groups joined by single hyphens ("acme-labs").
	idRe = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	// domainRe: lowercase DNS labels (1–63 chars, no leading/trailing hyphen) and an alphabetic TLD.
	domainRe = regexp.MustCompile(`^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$`)
	// boardRe: characters that are safe in a URL path segment. No '/', '?', '#', '%' or spaces,
	// so a board can never change which URL an adapter requests.
	boardRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,99}$`)
	// dnsLabelRe: one lowercase DNS label, for boards that are subdomains.
	dnsLabelRe = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)
	// yamlLineRe pulls the line number out of yaml's "line N: message" errors.
	yamlLineRe = regexp.MustCompile(`^(?:yaml: )?line (\d+): (.*)$`)
)

// Problem is one thing wrong with the file.
type Problem struct {
	Line    int    // 1-based line in the file; 0 if unknown
	Company string // company id, if known
	Field   string // YAML key, if the problem is about one field
	Msg     string
}

func (p Problem) String() string {
	var b strings.Builder
	if p.Company != "" {
		fmt.Fprintf(&b, "company %q: ", p.Company)
	}
	if p.Field != "" {
		b.WriteString(p.Field + ": ")
	}
	b.WriteString(p.Msg)
	return b.String()
}

// Parse decodes a companies file. It returns the entries it could decode and a
// problem for everything structurally wrong: YAML syntax, a top level that is
// not a list, entries that are not mappings, unknown or duplicate keys, wrong
// value types. An empty file (or one with only comments) has zero companies.
func Parse(data []byte) ([]Company, []Problem) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, yamlProblems(err, 0)
	}
	if len(doc.Content) == 0 {
		return nil, nil // empty document
	}

	root := doc.Content[0]
	if root.Kind != yaml.SequenceNode {
		return nil, []Problem{{Line: root.Line, Msg: "the file must be a YAML list of companies (entries starting with '- ')"}}
	}

	var (
		out      []Company
		problems []Problem
	)
	for _, item := range root.Content {
		if item.Kind != yaml.MappingNode {
			problems = append(problems, Problem{Line: item.Line, Msg: "each entry must be a mapping of fields (id: ..., name: ...)"})
			continue
		}

		id := mappingValue(item, "id")
		// A mapping node's Content alternates key, value, key, value.
		for i := 0; i < len(item.Content); i += 2 {
			key := item.Content[i]
			if !slices.Contains(knownKeys, key.Value) {
				problems = append(problems, Problem{
					Line: key.Line, Company: id, Field: key.Value,
					Msg: fmt.Sprintf("unknown field (allowed: %s)", strings.Join(knownKeys, ", ")),
				})
			}
		}

		var c Company
		if err := item.Decode(&c); err != nil {
			// Wrong value types and duplicate keys. Skip the entry: half-decoded
			// values would only cause confusing follow-up problems.
			problems = append(problems, withCompany(yamlProblems(err, item.Line), id)...)
			continue
		}
		c.Line = item.Line
		out = append(out, c)
	}
	return out, problems
}

// Validate checks field formats, allowed values and duplicates. today is
// passed in (not read from the clock) so tests are deterministic.
func Validate(companies []Company, today time.Time) []Problem {
	var problems []Problem
	add := func(c Company, field, format string, args ...any) {
		problems = append(problems, Problem{Line: c.Line, Company: c.ID, Field: field, Msg: fmt.Sprintf(format, args...)})
	}

	firstID := map[string]Company{}
	firstBoard := map[string]Company{}

	for _, c := range companies {
		// id
		switch {
		case c.ID == "":
			add(c, "id", "required")
		case len(c.ID) > maxIDLen:
			add(c, "id", "longer than %d characters", maxIDLen)
		case !idRe.MatchString(c.ID):
			add(c, "id", "must be lowercase letters and digits joined by single hyphens, like acme-labs")
		}
		if c.ID != "" {
			if prev, dup := firstID[c.ID]; dup {
				add(c, "id", "duplicate id (first used on line %d)", prev.Line)
			} else {
				firstID[c.ID] = c
			}
		}

		// name
		switch {
		case strings.TrimSpace(c.Name) == "":
			add(c, "name", "required")
		case c.Name != strings.TrimSpace(c.Name):
			add(c, "name", "has leading or trailing spaces")
		case strings.ContainsAny(c.Name, "\r\n\t"):
			add(c, "name", "must be one line")
		case len(c.Name) > maxNameLen:
			add(c, "name", "longer than %d characters", maxNameLen)
		}

		// domain
		switch d := c.Domain; {
		case d == "":
			add(c, "domain", "required")
		case strings.Contains(d, "://") || strings.ContainsAny(d, "/?#"):
			add(c, "domain", "must be a bare hostname like acme.com, not a URL")
		case strings.HasPrefix(d, "www."):
			add(c, "domain", "drop the www. prefix (use %s)", strings.TrimPrefix(d, "www."))
		case !domainRe.MatchString(d):
			add(c, "domain", "not a valid lowercase hostname like acme.com")
		}

		// ats
		atsOK := slices.Contains(ATSNames, c.ATS)
		switch {
		case c.ATS == "":
			add(c, "ats", "required")
		case !atsOK:
			add(c, "ats", "unsupported %q (allowed: %s)", c.ATS, strings.Join(ATSNames, ", "))
		}

		// board
		boardOK := false
		switch {
		case c.Board == "":
			add(c, "board", "required")
		case slices.Contains(subdomainATS, c.ATS) && !dnsLabelRe.MatchString(c.Board):
			add(c, "board", "for %s the board is a subdomain: lowercase letters, digits and hyphens only", c.ATS)
		case !boardRe.MatchString(c.Board):
			add(c, "board", "may contain only letters, digits, '.', '_' and '-' (max 100), starting with a letter or digit")
		default:
			boardOK = true
		}
		if atsOK && boardOK {
			// Case-insensitive: "Acme" and "acme" on the same ATS are almost certainly one board.
			key := c.ATS + "|" + strings.ToLower(c.Board)
			if prev, dup := firstBoard[key]; dup {
				add(c, "board", "%s board %q is already listed as company %q (line %d)", c.ATS, c.Board, prev.ID, prev.Line)
			} else {
				firstBoard[key] = c
			}
		}

		checkEnum(c, "region_hint", c.RegionHint, RegionHints, add)
		checkEnum(c, "added_by", c.AddedBy, AddedBy, add)

		// verified_at
		if c.VerifiedAt == "" {
			add(c, "verified_at", "required")
		} else if t, err := time.Parse(dateLayout, c.VerifiedAt); err != nil {
			add(c, "verified_at", "must be a date like 2026-12-20 (YYYY-MM-DD)")
		} else if t.After(today.Add(futureSlack)) {
			add(c, "verified_at", "is in the future")
		}
	}
	return problems
}

// SortProblems orders problems by line, keeping the original order within a line.
func SortProblems(ps []Problem) {
	slices.SortStableFunc(ps, func(a, b Problem) int { return cmp.Compare(a.Line, b.Line) })
}

func checkEnum(c Company, field, value string, allowed []string, add func(Company, string, string, ...any)) {
	switch {
	case value == "":
		add(c, field, "required")
	case !slices.Contains(allowed, value):
		add(c, field, "%q is not one of: %s", value, strings.Join(allowed, ", "))
	}
}

// mappingValue returns the scalar value of key in a mapping node, or "".
func mappingValue(m *yaml.Node, key string) string {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key && m.Content[i+1].Kind == yaml.ScalarNode {
			return m.Content[i+1].Value
		}
	}
	return ""
}

// yamlProblems turns a yaml error into problems. A *yaml.TypeError holds one
// message per failed field; each starts with "line N: ".
func yamlProblems(err error, fallbackLine int) []Problem {
	var msgs []string
	if te, ok := errors.AsType[*yaml.TypeError](err); ok {
		msgs = te.Errors
	} else {
		msgs = []string{err.Error()}
	}

	out := make([]Problem, 0, len(msgs))
	for _, m := range msgs {
		p := Problem{Line: fallbackLine, Msg: m}
		if sub := yamlLineRe.FindStringSubmatch(m); sub != nil {
			if n, convErr := strconv.Atoi(sub[1]); convErr == nil {
				p.Line, p.Msg = n, sub[2]
			}
		}
		out = append(out, p)
	}
	return out
}

func withCompany(ps []Problem, id string) []Problem {
	for i := range ps {
		ps[i].Company = id
	}
	return ps
}
