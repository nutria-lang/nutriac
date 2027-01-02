//go:build nutria_experimental_resources

package compiler

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

type resourceFailureOrderFixture struct {
	name, source string
	truncated    bool
}

func resourceFailureOrderFixtures() []resourceFailureOrderFixture {
	var closures strings.Builder
	closures.WriteString("pkg main\nimport core/result\n")
	for _, name := range []string{"A", "B"} {
		fmt.Fprintf(&closures, "fun %s(){let f = fun(){\n", name)
		for i := 0; i < failureMaxIdentities; i++ {
			fmt.Fprintf(&closures, "let _ = result.Failure(\"%s_%02d\",\"\")\n", strings.ToLower(name), i)
		}
		closures.WriteString("}; f()}\n")
	}
	closures.WriteString("fun Main(){B();A()}\n")
	return []resourceFailureOrderFixture{
		{"diamond", `pkg main
import strconv
fun C(){ let _ = strconv.TryParseInt("bad") }
fun A(){ C() }
fun B(){ C() }
fun Main(){ B(); A() }
`, false},
		{"closure truncation", closures.String(), true},
		{"native callback closures", `pkg main
import (core/result, collections/list)
fun A(){let _=list.Sorted([2,1],fun(x,y){let _=result.Failure("a_callback","");return x<y})}
fun B(){let _=list.Sorted([2,1],fun(x,y){let _=result.Failure("b_callback","");return x<y})}
fun Main(){B();A()}
`, false},
		{"nested closure interleaving", `pkg main
import core/result
fun C(){let _ = result.Failure("domain_failure","")}
fun A(){C();let outer = fun(){let inner = fun(){C()};inner();C()};outer();C()}
fun B(){let f = fun(){C()};f();C()}
fun Main(){B();A()}
`, false},
	}
}

func resourceFailureCheck(t *testing.T, tc resourceFailureOrderFixture, summary *FailureSummary) {
	t.Helper()
	if summary == nil || len(summary.Recoverable.Findings) == 0 {
		t.Fatal("missing failure witness")
	}
	if tc.truncated {
		if !summary.Recoverable.Truncated || len(summary.Recoverable.Findings) != failureMaxIdentities {
			t.Fatal(summary)
		}
		for _, f := range summary.Recoverable.Findings {
			if !strings.HasPrefix(f.Code, "a_") {
				t.Fatal("legacy closure order changed", f)
			}
		}
	}
}

func TestResourceInspectionLegacyFailureOrder(t *testing.T) {
	for _, tc := range resourceFailureOrderFixtures() {
		t.Run(tc.name, func(t *testing.T) {
			file := source(t, t.TempDir(), "main.nutria", tc.source)
			plain, c := InspectEffects(file)
			if len(c.Diagnostics) != 0 {
				t.Fatal(c.Diagnostics)
			}
			resourceFailureCheck(t, tc, plain.Entry.Failures)
			for _, entryOnly := range []bool{false, true} {
				got, c := InspectResourceEffects(file, entryOnly)
				if len(c.Diagnostics) != 0 {
					t.Fatal(c.Diagnostics)
				}
				if got.Entry.Resources == nil {
					t.Fatal("missing resource metadata")
				}
				got.Entry.Resources = nil
				for i := range got.Functions {
					got.Functions[i].Resources = nil
				}
				want := plain
				if entryOnly {
					want, c = InspectEntryEffects(file)
					if len(c.Diagnostics) != 0 {
						t.Fatal(c.Diagnostics)
					}
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("prior report changed (entry-only=%t), recoverable counts %d/%d", entryOnly, resourceRecoverableCount(got.Entry.Failures), resourceRecoverableCount(want.Entry.Failures))
				}
			}
		})
	}
}

func resourceRecoverableCount(s *FailureSummary) int {
	if s == nil {
		return -1
	} // missing summary, distinct from zero findings
	return len(s.Recoverable.Findings)
}
