package carbon_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/dromara/carbon/v2"
)

type timezoneConstant struct {
	name string
	zone string
}

// timezoneConstants reads the const block commented "timezone constants" in
// constants.go, so a zone constant added later is covered without editing
// this test.
func timezoneConstants(t *testing.T) []timezoneConstant {
	t.Helper()

	file, err := parser.ParseFile(token.NewFileSet(), "constants.go", nil, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}

	var zones []timezoneConstant
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST || gen.Doc == nil {
			continue
		}
		if strings.TrimSpace(gen.Doc.Text()) != "timezone constants" {
			continue
		}
		for _, spec := range gen.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, ident := range vs.Names {
				if i >= len(vs.Values) {
					t.Fatalf("constant %s has no value", ident.Name)
				}
				lit, ok := vs.Values[i].(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					t.Fatalf("constant %s is not a string literal", ident.Name)
				}
				zone, err := strconv.Unquote(lit.Value)
				if err != nil {
					t.Fatalf("constant %s: %v", ident.Name, err)
				}
				zones = append(zones, timezoneConstant{name: ident.Name, zone: zone})
			}
		}
	}

	if len(zones) == 0 {
		t.Fatal("no timezone constants found in constants.go")
	}
	return zones
}

// every timezone constant must be a zone that time.LoadLocation accepts,
// otherwise carbon returns an invalid Carbon when it is used.
func TestTimezoneConstantsLoad(t *testing.T) {
	for _, tz := range timezoneConstants(t) {
		t.Run(tz.name, func(t *testing.T) {
			if _, err := time.LoadLocation(tz.zone); err != nil {
				t.Fatalf("carbon.%s = %q: time.LoadLocation failed: %v", tz.name, tz.zone, err)
			}
			if c := carbon.CreateFromTimestamp(0, tz.zone); c.Error != nil {
				t.Fatalf("carbon.%s = %q: CreateFromTimestamp failed: %v", tz.name, tz.zone, c.Error)
			}
		})
	}
}

// carbon.UCT used to be "MST" (UTC-7), which made every time created with it
// seven hours behind UTC.
func TestUCTIsUTC(t *testing.T) {
	if carbon.UCT != "UCT" {
		t.Fatalf("carbon.UCT = %q, want %q", carbon.UCT, "UCT")
	}

	loc, err := time.LoadLocation(carbon.UCT)
	if err != nil {
		t.Fatal(err)
	}
	if _, offset := time.Date(2020, 8, 5, 13, 14, 15, 0, loc).Zone(); offset != 0 {
		t.Fatalf("time.LoadLocation(carbon.UCT) offset = %d, want 0", offset)
	}

	c := carbon.CreateFromTimestamp(0, carbon.UCT)
	if c.Error != nil {
		t.Fatal(c.Error)
	}
	if got := c.ZoneOffset(); got != 0 {
		t.Fatalf("CreateFromTimestamp(0, carbon.UCT).ZoneOffset() = %d, want 0", got)
	}
	if got, want := c.ToDateTimeString(), "1970-01-01 00:00:00"; got != want {
		t.Fatalf("CreateFromTimestamp(0, carbon.UCT) = %q, want %q", got, want)
	}
}

// the corrected constants map to the intended zones and offsets.
func TestChangedTimezoneConstants(t *testing.T) {
	// 2020-01-01 00:00:00 UTC, outside any DST period for these zones
	const timestamp = 1577836800

	for _, tt := range []struct {
		name   string
		zone   string
		want   string
		offset int
	}{
		{"UCT", carbon.UCT, "UCT", 0},
		{"Hanoi", carbon.Hanoi, "Asia/Ho_Chi_Minh", 7 * 3600},
		{"Bangalore", carbon.Bangalore, "Asia/Kolkata", 5*3600 + 1800},
		{"Mumbai", carbon.Mumbai, "Asia/Kolkata", 5*3600 + 1800},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.zone != tt.want {
				t.Fatalf("carbon.%s = %q, want %q", tt.name, tt.zone, tt.want)
			}
			c := carbon.CreateFromTimestamp(timestamp, tt.zone)
			if c.Error != nil {
				t.Fatal(c.Error)
			}
			if got := c.ZoneOffset(); got != tt.offset {
				t.Fatalf("carbon.%s offset = %d, want %d", tt.name, got, tt.offset)
			}
		})
	}
}
