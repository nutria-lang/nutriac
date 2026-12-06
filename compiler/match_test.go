package compiler

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMatchValueOnceAndArmBindings(t *testing.T) {
	root := t.TempDir()
	source(t, root, "null.json", "null")
	entry := source(t, root, "main.nutria", `pkg main
import enc/json
fun Main() {
  let count = {"calls": 0}
  match Fetch(count, "null.json") {
    err(payload, message) { Println("unexpected", payload, message) }
    ok(payload) {
      Println("success", payload)
      payload = 1
      Println(payload)
    }
  }
  match Fetch(count, "missing.json") {
    ok(_) {}
    err(code, _) { Println(code) }
  }
  Println(count["calls"])
}
fun Fetch(counter, path) {
  counter["calls"] = counter["calls"] + 1
  ret json.TryLoad(path)
}
`)
	var out bytes.Buffer
	if err := Run(entry, &out); err != nil || out.String() != "success null\n1\nnot_found\n2\n" {
		t.Fatalf("got %q, %v", out.String(), err)
	}
}

func TestMatchPropagatesLoopAndReturnControl(t *testing.T) {
	root := t.TempDir()
	source(t, root, "number.json", "7")
	entry := source(t, root, "main.nutria", `pkg main
import enc/json
fun Main() {
  for iteration := 1..2 {
    for path := ["missing.json", "number.json", "unreachable.json"] {
      match json.TryLoad(path) {
        err(_, _) { Println("skip", path); continue }
        ok(n) { Println("stop", n); break }
      }
      Println("unreachable")
    }
    Println("outer", iteration)
  }
  Println(Read("number.json"), Read("missing.json"))
}
fun Read(path) {
  match json.TryLoad(path) {
    ok(n) { ret n }
    err(code, _) { ret code }
  }
  ret "unreachable"
}
`)
	var out bytes.Buffer
	want := "skip missing.json\nstop 7\nouter 1\nskip missing.json\nstop 7\nouter 2\n7 not_found\n"
	if err := Run(entry, &out); err != nil || out.String() != want {
		t.Fatalf("got %q, %v; want %q", out.String(), err, want)
	}
}

func TestMatchDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		name, body, want string
		early            bool
	}{
		{"missing failure", `match json.TryLoad("a") { ok(_) {} }`, "requires both ok(value) and err(code, message)", true},
		{"missing success", `match json.TryLoad("a") { err(_, _) {} }`, "requires both ok(value) and err(code, message)", true},
		{"duplicate arm", `match json.TryLoad("a") { ok(_) {} err(_, _) {} err(_, _) {} }`, "duplicate err arm", true},
		{"unknown arm", `match json.TryLoad("a") { other(_) {} }`, "arms must be ok(value) or err(code, message)", true},
		{"wrong arity", `match json.TryLoad("a") { ok(_) {} err(code) {} }`, "expected ,", true},
		{"match not expression", `let a = match json.TryLoad("a") { ok(_) {} err(_, _) {} }`, "expected an expression, found match", true},
		{"arm binding not visible afterward", `match json.TryLoad("a") { ok(value) {} err(_, _) {} }; Println(value)`, "undefined name value", true},
		{"check unselected arm", `match json.TryLoad("a") { ok(value) { Println(code) } err(code, _) {} }`, "undefined name code", true},
		{"duplicate binding", `match json.TryLoad("a") { ok(_) {} err(e, e) {} }`, "would shadow a visible local", true},
		{"no shadowing", `let e = 1; match json.TryLoad("a") { ok(_) {} err(e, _) {} }`, "would shadow a visible local", true},
		{"cannot break outside a loop", `match json.TryLoad("a") { ok(_) {} err(_, _) { break } }`, "break must be inside a loop", true},
		{"non-result", `match null { ok(_) { Println("success") } err(_, _) { Println("failure") } }`, "match expects a result, got null", false},
		{"fatal unsafe path", `match json.TryLoad("../outside") { ok(_) { Println("success") } err(_, _) { Println("failure") } }`, "must not contain", false},
		{"fatal file size", `match json.TryLoad("large.json") { ok(_) { Println("success") } err(_, _) { Println("failure") } }`, "file exceeds", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if tc.name == "fatal file size" {
				source(t, root, "large.json", strings.Repeat(" ", sourceLimit+1))
			}
			body := tc.body
			if tc.early {
				body = "Println(\"not reached\"); " + body
			}
			entry := source(t, root, "main.nutria", "pkg main\nimport enc/json\nfun Main() { "+body+" }")
			var out bytes.Buffer
			err := Run(entry, &out)
			if err == nil || !strings.Contains(err.Error(), tc.want) || out.Len() != 0 {
				t.Fatalf("got %q, %v; want %q and no output", out.String(), err, tc.want)
			}
		})
	}
}

func TestMatchSalesReportSettingsPolicy(t *testing.T) {
	original := filepath.Join("..", "examples", "sales_report")
	for _, tc := range []struct {
		name, settings, want     string
		haveSettings, haveOrders bool
		fatal                    string
	}{
		{"missing settings", "", "{\"orders\":3,\"total_cents\":1999}\n", false, true, ""},
		{"valid settings", "{\"adjustment_cents\":-100}", "{\"orders\":3,\"total_cents\":1899}\n", true, true, ""},
		{"malformed settings", "{bad json", "settings.json invalid_json ", true, true, ""},
		{"missing required orders", "", "", false, false, "file not found: \"orders.json\""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for _, name := range []string{"main.nutria", "summary.nutria", "report/total.nutria", "orders.json"} {
				if name == "orders.json" && !tc.haveOrders {
					continue
				}
				content, err := os.ReadFile(filepath.Join(original, name))
				if err != nil {
					t.Fatal(err)
				}
				source(t, root, name, string(content))
			}
			if tc.haveSettings {
				source(t, root, "settings.json", tc.settings)
			}
			var out bytes.Buffer
			err := Run(filepath.Join(root, "main.nutria"), &out)
			if tc.fatal != "" {
				if err == nil || !strings.Contains(err.Error(), tc.fatal) || out.Len() != 0 {
					t.Fatalf("got %q, %v; want fatal %q", out.String(), err, tc.fatal)
				}
				return
			}
			if tc.name == "malformed settings" {
				if err != nil || !strings.HasPrefix(out.String(), tc.want) || strings.Contains(out.String(), "total_cents") {
					t.Fatalf("got %q, %v; expected a settings diagnostic without a total", out.String(), err)
				}
				return
			}
			if err != nil || out.String() != tc.want {
				t.Fatalf("got %q, %v; want %q", out.String(), err, tc.want)
			}
		})
	}
}
