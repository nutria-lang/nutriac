package compiler

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/nutria-lang/nutriac/token"
)

func completionCaret(t *testing.T, marked string) (string, token.Point) {
	t.Helper()
	left, right, ok := strings.Cut(marked, "|")
	if !ok {
		t.Fatal("test source is missing cursor marker")
	}
	col := utf8.RuneCountInString(left[strings.LastIndexByte(left, '\n')+1:]) + 1
	return left + right, token.Point{Line: int32(strings.Count(left, "\n") + 1), Column: int32(col)}
}

func TestCompleteCurrentScope(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	entry := source(t, root, "main.nutria", "pkg main\nfun Main() {}\n")
	dep := source(t, root, "reports/reports.nutria", "pkg reports\nfun Removed() {}\n")
	sibling := source(t, root, "sibling.nutria", "pkg main\nfun Sibling(x: Int) { ret x }\n")
	const header = `pkg main
import reports
fun Main() {}
fun Make(param) {
    let first = 1
`
	const footer = "\n    let future = 1\n}\n"
	const imported = "pkg reports\nfun Empty() {}\nfun Total(amount: Int) {}\nfun private() {}\n"
	for _, tc := range []struct {
		name, expr string
		want       []string
		paren      bool
	}{
		{"bare dot", "    reports.|", []string{"Empty", "Total"}, false},
		{"filter", "    reports.T|", []string{"Total"}, false},
		{"existing paren", "    reports.To|trest  (1)", []string{"Total"}, true},
		{"existing paren bare", "    reports.|  (1)", []string{"Empty", "Total"}, true},
		{"current lexical names", "    Println(|)", []string{"first", "param", "Main", "Make", "Sibling"}, false},
		{"prefix match local", "    Println(fi|ZZ)", []string{"first"}, false},
		{"case-sensitive filtering", "    reports.t|", nil, false},
		{"loop lexical scope", "    for item := [1] { Println(it|) }", []string{"item"}, false},
		{"leaving loop scope", "    for item := [1] {}\n    it|", nil, false},
		{"initializer cannot see its binding", "    let newValue = new|", nil, false},
		{"closed branch", "    if true { let mine = 1 } else { mi| }", nil, false},
		{"shadowed alias", "    let reports = {}\n    reports.|", nil, false},
		{"dynamic member", "    first.|", nil, false},
		{"unresolved alias", "    unknown.|", nil, false},
		{"string", "    Println(\"reports.|\")", nil, false},
		{"comment", "    // reports.|", nil, false},
		{"multiline comment", "    /* comment\n    reports.|\n    */", nil, false},
		{"unrelated broken syntax", "    reports.|\n    let missing =", nil, false},
		{"ambiguous local", "    let first = 2\n    fir|", nil, false},
		{"after unsaved rename", "    reports.Rem|", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src, at := completionCaret(t, header+tc.expr+footer)
			result := Complete(entry, map[string]string{entry: src, dep: imported, sibling: "pkg main\nfun Sibling() {}"}, entry, at)
			var names []string
			for _, item := range result.Items {
				names = append(names, item.Name)
			}
			if !reflect.DeepEqual(names, tc.want) || (len(names) > 0 && result.HasParen != tc.paren) {
				t.Fatalf("got %+v, want %v, paren=%v", result, tc.want, tc.paren)
			}
			if tc.name == "existing paren" && (result.Range[1] != at.Column-2 || result.Range[3] != at.Column+5) {
				t.Fatalf("edit must replace the full token, got %v at %v", result.Range, at)
			}
		})
	}
	if got, err := os.ReadFile(dep); err != nil || strings.Contains(string(got), "fun Total") {
		t.Fatalf("completion wrote on disk: %q %v", got, err)
	}

	// An invalid unsaved dependency must not fall back to the saved exports.
	src, at := completionCaret(t, header+"    reports.|"+footer)
	for _, broken := range []string{
		"pkg reports\nfun Removed(",
		"pkg reports\nfun Removed() {}\nfun Removed() {}\n",
	} {
		res := Complete(entry, map[string]string{entry: src, dep: broken}, entry, at)
		if len(res.Items) != 0 {
			t.Errorf("invalid dependency yielded %+v", res)
		}
	}
}

func TestCompletionLimitAndOrdering(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path := source(t, root, "main.nutria", "pkg main\nfun Main() {}\n")
	s := "pkg main\nfun Main() { Test| }\n"
	for i := completionLimit + 10; i > 0; i-- {
		s += fmt.Sprintf("fun Test%03d() {}\n", i)
	}
	src, at := completionCaret(t, s)
	out := Complete(path, map[string]string{path: src}, path, at)
	if !out.Incomplete || len(out.Items) != completionLimit || out.Items[0].Name != "Test001" || out.Items[completionLimit-1].Name != "Test100" {
		t.Fatalf("unexpected limited completion list: %+v", out)
	}
}
