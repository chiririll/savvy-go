package archtest

import (
	"fmt"
	"go/parser"
	"go/token"
	"slices"
	"strings"
	"testing"
)

func TestParamHardLimit(t *testing.T) {
	const src = `package sample
func AtLimit(a, b, c, d, e, f, g, h int) {}
func OverLimit(a, b, c, d, e, f, g, h, i int) {}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "sample.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	var hard []string
	for _, f := range analyzeFile(fset, file, "sample.go", []byte(src)) {
		if f.rule == ruleParams && f.hard() {
			hard = append(hard, f.name)
		}
	}
	if !slices.Equal(hard, []string{"OverLimit"}) {
		t.Errorf("hard parameter findings = %v, want [OverLimit]", hard)
	}
}

func TestWideTypes(t *testing.T) {
	const src = `package sample

type Wide struct {
	a, b, c, d, e, f, g, h, i, j, k, l int
	Embedded
}

type Contract interface {
	Other
	A(); B(); C(); D(); E(); F(); G(); H()
}

type Narrow struct {
	Nested struct { a, b, c, d, e, f, g, h, i, j, k, l, m int }
}

//archtest:ignore structFields fixed external shape
type Wire struct { a, b, c, d, e, f, g, h, i, j, k, l, m int }
`
	got := scanTypeWidths(t, src)
	want := []finding{
		{"structFields", "sample.go", 3, "Wide", 13},
		{"interfaceMembers", "sample.go", 8, "Contract", 9},
	}
	if !slices.Equal(got, want) {
		t.Errorf("type findings = %+v, want %+v", got, want)
	}
	for _, f := range got {
		if f.hard() {
			t.Errorf("type below the hard limit must not fail: %+v", f)
		}
	}
}

func TestTypeWidthHardLimits(t *testing.T) {
	for _, tc := range []struct {
		rule, kind, member string
		limit              int
	}{
		{ruleStructFields, "struct", "Field%d int", 18},
		{ruleInterfaceMembers, "interface", "Method%d()", 18},
	} {
		t.Run(tc.rule, func(t *testing.T) {
			var src strings.Builder
			src.WriteString("package sample\n")
			writeType := func(name string, size int) {
				fmt.Fprintf(&src, "type %s %s {\n", name, tc.kind)
				for i := range size {
					fmt.Fprintf(&src, tc.member+"\n", i)
				}
				src.WriteString("}\n")
			}
			writeType("AtLimit", tc.limit)
			writeType("OverLimit", tc.limit+1)
			fmt.Fprintf(&src, "//archtest:ignore %s fixed external shape\n", tc.rule)
			writeType("Ignored", tc.limit+1)

			var hard []string
			for _, f := range scanTypeWidths(t, src.String()) {
				if f.hard() {
					hard = append(hard, f.name)
				}
			}
			if !slices.Equal(hard, []string{"OverLimit"}) {
				t.Errorf("hard findings = %v, want [OverLimit]", hard)
			}
		})
	}
}

func scanTypeWidths(t *testing.T, src string) []finding {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "sample.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	var got []finding
	for _, f := range analyzeFile(fset, file, "sample.go", []byte(src)) {
		if f.rule == ruleStructFields || f.rule == ruleInterfaceMembers {
			got = append(got, f)
		}
	}
	return got
}
