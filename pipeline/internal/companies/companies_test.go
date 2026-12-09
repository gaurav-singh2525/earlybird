package companies

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

var today = time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)

// entry renders one valid company entry, with fields overridden or removed.
// An override value of "<omit>" drops the key.
func entry(overrides map[string]string) string {
	fields := [][2]string{
		{"id", "acme"},
		{"name", "Acme Labs"},
		{"domain", "acme.com"},
		{"ats", "greenhouse"},
		{"board", "acme"},
		{"region_hint", "india"},
		{"added_by", "seed"},
		{"verified_at", "2026-12-01"},
	}
	var b strings.Builder
	prefix := "- "
	for _, f := range fields {
		v, ok := overrides[f[0]]
		if !ok {
			v = f[1]
		}
		if v == "<omit>" {
			continue
		}
		fmt.Fprintf(&b, "%s%s: %s\n", prefix, f[0], v)
		prefix = "  "
	}
	for k, v := range overrides { // extra keys not in the schema
		if !isKnownKey(k) {
			fmt.Fprintf(&b, "  %s: %s\n", k, v)
		}
	}
	return b.String()
}

func isKnownKey(k string) bool { return slices.Contains(knownKeys, k) }

// check runs Parse then Validate, like the CLI does.
func check(src string) ([]Company, []Problem) {
	cs, ps := Parse([]byte(src))
	ps = append(ps, Validate(cs, today)...)
	SortProblems(ps)
	return cs, ps
}

func TestValidFiles(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want int // companies
	}{
		{"empty file", "", 0},
		{"comments only", "# header\n# more\n", 0},
		{"explicit empty list", "[]\n", 0},
		{"one entry", entry(nil), 1},
		{"two entries", entry(nil) + entry(map[string]string{"id": "beta", "board": "beta"}), 2},
		{"all ATS and enums", entry(map[string]string{"ats": "smartrecruiters", "board": "BoschGroup", "region_hint": "apac", "added_by": "maintainer"}), 1},
		{"numeric-looking board stays text", entry(map[string]string{"board": "0123"}), 1},
		{"quoted date", entry(map[string]string{"verified_at": `"2026-12-01"`}), 1},
		{"verified today in IST, still yesterday in UTC", entry(map[string]string{"verified_at": "2026-12-10"}), 1},
		{"same domain, two boards", entry(nil) + entry(map[string]string{"id": "acme-india", "ats": "lever"}), 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs, ps := check(tt.src)
			if len(ps) != 0 {
				t.Fatalf("unexpected problems: %v\nsource:\n%s", ps, tt.src)
			}
			if len(cs) != tt.want {
				t.Errorf("got %d companies, want %d", len(cs), tt.want)
			}
		})
	}
}

func TestParseKeepsValuesAndLines(t *testing.T) {
	src := "# header\n" + entry(nil) + entry(map[string]string{"id": "beta", "board": "0042"})
	cs, ps := check(src)
	if len(ps) != 0 {
		t.Fatalf("unexpected problems: %v", ps)
	}
	if cs[0].Line != 2 || cs[1].Line != 10 {
		t.Errorf("lines = %d, %d; want 2, 10", cs[0].Line, cs[1].Line)
	}
	want := Company{ID: "acme", Name: "Acme Labs", Domain: "acme.com", ATS: "greenhouse", Board: "acme",
		RegionHint: "india", AddedBy: "seed", VerifiedAt: "2026-12-01", Line: 2}
	if cs[0] != want {
		t.Errorf("company = %+v\nwant      %+v", cs[0], want)
	}
	if cs[1].Board != "0042" {
		t.Errorf("board = %q, want leading zeros kept", cs[1].Board)
	}
}

// Each case is a file and the problems it must produce, as "line: text" substrings,
// in order. Every problem must be matched: no extra ones allowed.
func TestProblems(t *testing.T) {
	ov := func(kv ...string) string {
		m := map[string]string{}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		return entry(m)
	}

	tests := []struct {
		name string
		src  string
		want []string
	}{
		// Structure (Parse).
		{"syntax error", "- id: a\n  name: [\n", []string{"2: did not find expected node content"}},
		{"top level is a mapping", "id: acme\n", []string{"1: the file must be a YAML list"}},
		{"entry is a scalar", "- acme\n", []string{"1: each entry must be a mapping"}},
		{"unknown field (typo)", ov("bord", "x"), []string{`9: company "acme": bord: unknown field`}},
		{"duplicate key", entry(nil) + "  id: again\n", []string{`9: company "acme": mapping key "id" already defined at line 1`}},
		{"wrong type", ov("name", "[a, b]"), []string{`2: company "acme": cannot unmarshal !!seq into string`}},

		// Required fields.
		{"missing id", ov("id", "<omit>"), []string{"1: id: required"}},
		{"null name", ov("name", "~"), []string{`1: company "acme": name: required`}},
		{"missing everything", "- {}\n", []string{
			"1: id: required", "1: name: required", "1: domain: required", "1: ats: required",
			"1: board: required", "1: region_hint: required", "1: added_by: required", "1: verified_at: required",
		}},

		// id.
		{"id uppercase", ov("id", "Acme"), []string{"id: must be lowercase letters and digits"}},
		{"id underscore", ov("id", "acme_labs"), []string{"id: must be lowercase"}},
		{"id leading hyphen", ov("id", "-acme"), []string{"id: must be lowercase"}},
		{"id double hyphen", ov("id", "acme--labs"), []string{"id: must be lowercase"}},
		{"id too long", ov("id", strings.Repeat("a", 65)), []string{"id: longer than 64 characters"}},
		{"duplicate id", entry(nil) + ov("board", "other"), []string{`9: company "acme": id: duplicate id (first used on line 1)`}},

		// name.
		{"name trailing space", ov("name", `"Acme "`), []string{"name: has leading or trailing spaces"}},
		{"name newline", ov("name", `"Acme\nLabs"`), []string{"name: must be one line"}},

		// domain.
		{"domain is a URL", ov("domain", "https://acme.com"), []string{"domain: must be a bare hostname"}},
		{"domain has path", ov("domain", "acme.com/careers"), []string{"domain: must be a bare hostname"}},
		{"domain www", ov("domain", "www.acme.com"), []string{"domain: drop the www. prefix (use acme.com)"}},
		{"domain uppercase", ov("domain", "Acme.com"), []string{"domain: not a valid lowercase hostname"}},
		{"domain no tld", ov("domain", "acme"), []string{"domain: not a valid lowercase hostname"}},

		// ats and board.
		{"ats unsupported", ov("ats", "workday"), []string{`ats: unsupported "workday" (allowed: greenhouse, lever`}},
		{"board with slash", ov("board", "acme/../x"), []string{"board: may contain only letters"}},
		{"board with query", ov("board", "acme?x=1"), []string{"board: may contain only letters"}},
		{"board with space", ov("board", `"acme labs"`), []string{"board: may contain only letters"}},
		{"board too long", ov("board", strings.Repeat("b", 101)), []string{"board: may contain only letters"}},
		{"recruitee board underscore", ov("ats", "recruitee", "board", "acme_labs"), []string{"board: for recruitee the board is a subdomain"}},
		{"workable board uppercase", ov("ats", "workable", "board", "Acme"), []string{"board: for workable the board is a subdomain"}},
		{"duplicate board, different case", entry(nil) + ov("id", "acme2", "board", "ACME"),
			[]string{`9: company "acme2": board: greenhouse board "ACME" is already listed as company "acme" (line 1)`}},

		// enums.
		{"region unknown", ov("region_hint", "europe"), []string{`region_hint: "europe" is not one of: india, global, apac`}},
		{"added_by unknown", ov("added_by", "bot"), []string{`added_by: "bot" is not one of: seed, agent, maintainer`}},

		// verified_at.
		{"date wrong format", ov("verified_at", "20/12/2026"), []string{"verified_at: must be a date like 2026-12-20"}},
		{"date not zero-padded", ov("verified_at", "2026-1-5"), []string{"verified_at: must be a date"}},
		{"date impossible", ov("verified_at", "2026-02-30"), []string{"verified_at: must be a date"}},
		{"date with time", ov("verified_at", "2026-12-01T10:00:00Z"), []string{"verified_at: must be a date"}},
		{"date in the future", ov("verified_at", "2026-12-11"), []string{"verified_at: is in the future"}},

		// Several problems in one file are all reported, in line order.
		{"reports everything", ov("id", "Bad", "ats", "workday") + ov("id", "beta", "board", "beta", "domain", "www.beta.io"), []string{
			"1: company \"Bad\": id:", "1: company \"Bad\": ats:", "9: company \"beta\": domain:",
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, ps := check(tt.src)
			got := make([]string, len(ps))
			for i, p := range ps {
				got[i] = fmt.Sprintf("%d: %s", p.Line, p)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %d problems, want %d\ngot:  %q\nwant: %q\nsource:\n%s", len(got), len(tt.want), got, tt.want, tt.src)
			}
			for i := range tt.want {
				if !strings.Contains(got[i], tt.want[i]) {
					t.Errorf("problem %d = %q\nwant substring %q", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestProblemString(t *testing.T) {
	tests := []struct {
		p    Problem
		want string
	}{
		{Problem{Msg: "bad"}, "bad"},
		{Problem{Company: "acme", Msg: "bad"}, `company "acme": bad`},
		{Problem{Company: "acme", Field: "board", Msg: "bad"}, `company "acme": board: bad`},
		{Problem{Field: "id", Msg: "required"}, "id: required"},
	}
	for _, tt := range tests {
		if got := tt.p.String(); got != tt.want {
			t.Errorf("String() = %q, want %q", got, tt.want)
		}
	}
}
