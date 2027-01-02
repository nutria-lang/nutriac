// Generate the compiler's compact documentation and a source catalog.
// Run from compiler with go generate. No runtime JSON decoder is introduced.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/nutria-lang/nutriac/internal/docsyntax"
)

type kindCode struct {
	Code string `json:"code"`
	Name string `json:"name"`
}
type source struct {
	KindCodes []kindCode `json:"kind_codes"`
	Packages  []pkg      `json:"packages"`
}
type pkg struct {
	Path    string   `json:"path"`
	Summary string   `json:"summary"`
	Exports []export `json:"exports"`
}
type export struct {
	Name           string        `json:"name"`
	Declaration    string        `json:"declaration"`
	Summary        string        `json:"summary"`
	Example        string        `json:"example,omitempty"`
	Arguments      *argumentRule `json:"arguments,omitempty"`
	BuildCondition string        `json:"build_condition,omitempty"`
	Contract       *contract     `json:"contract,omitempty"`
}
type argumentRule struct {
	MinArgs         *int         `json:"min_args"`
	MaxArgs         *int         `json:"max_args"`
	Alternatives    [][][]string `json:"alternatives"`
	CountDiagnostic *string      `json:"count_diagnostic"`
	KindDiagnostic  *string      `json:"kind_diagnostic"`
}
type contract struct {
	Returns      []shape      `json:"returns"`
	TypeShape    *shape       `json:"type_shape,omitempty"`
	Failures     failures     `json:"failures"`
	Capabilities capabilities `json:"capabilities"`
	Availability availability `json:"availability"`
}
type shape struct {
	Kind         string             `json:"kind"`
	Element      *shape             `json:"element,omitempty"`
	Success      *shape             `json:"success,omitempty"`
	Reason       string             `json:"reason,omitempty"`
	RefinedKind  string             `json:"refined_kind,omitempty"`
	Relationship *shapeRelationship `json:"relationship,omitempty"`
	Options      []shape            `json:"options,omitempty"`
	Fields       []shapeField       `json:"fields,omitempty"`
	Items        []shape            `json:"items,omitempty"`
}
type shapeRelationship struct {
	Kind          string `json:"kind"`
	ArgumentIndex *int   `json:"argument_index"`
}
type shapeField struct {
	Name           string `json:"name"`
	Shape          shape  `json:"shape"`
	Optional       bool   `json:"optional,omitempty"`
	BuildCondition string `json:"build_condition,omitempty"`
}
type conditionalFatalCode struct {
	Code           string `json:"code"`
	Category       string `json:"category"`
	BuildCondition string `json:"build_condition"`
}
type failures struct {
	RecoverableCodes             []string               `json:"recoverable_codes"`
	RecoverableCodeArgumentIndex *int                   `json:"recoverable_code_argument_index,omitempty"`
	RecoverableComplete          *bool                  `json:"recoverable_complete"`
	FatalCategories              []string               `json:"fatal_categories"`
	FatalCodes                   []string               `json:"fatal_codes"`
	ConditionalFatalCodes        []conditionalFatalCode `json:"conditional_fatal_codes,omitempty"`
}
type capability struct {
	Category      string `json:"category"`
	ArgumentIndex *int   `json:"argument_index,omitempty"`
	Resource      string `json:"resource"`
	Conditional   *bool  `json:"conditional"`
}
type capabilities struct {
	Requirements []capability `json:"requirements"`
	Complete     *bool        `json:"complete"`
}
type availability struct {
	Platforms           []string           `json:"platforms"`
	RuntimeRequirements map[string]*string `json:"runtime_requirements,omitempty"`
	BuildCondition      string             `json:"build_condition,omitempty"`
	Installed           *bool              `json:"installed,omitempty"`
}

const typedJSONTag = "nutria_experimental_typed_json"
const invariantTag = "nutria_experimental_record_invariants"
const jsonPathTag = "nutria_experimental_jsonpath"
const mapCondition = "!nutria_experimental_typed_loop || nutria_experimental_parallel"

func fail(format string, args ...any) { fmt.Fprintf(os.Stderr, format+"\n", args...); os.Exit(1) }

// Require every referenced argument to be present and compatible in all
// alternatives. An empty expected kind means no value-kind restriction.
func relationshipArgument(r *argumentRule, index *int, expected string) bool {
	if r == nil || index == nil || *index < 0 || *index >= *r.MinArgs {
		return false
	}
	if expected == "" {
		return true
	}
	for _, form := range r.Alternatives {
		if *index >= len(form) || len(form[*index]) != 1 || form[*index][0] != expected {
			return false
		}
	}
	return len(r.Alternatives) > 0
}

// Type operands are syntax, not arbitrary wildcard value arguments. Keep the
// validation keyed to the typed JSON special forms and their build tag.
func typeOperandIndex(key, condition string) int {
	if condition == typedJSONTag {
		switch key {
		case "enc/json.Decode", "enc/json.TryDecode", "enc/json.Encode", "enc/json.TryEncode":
			return 1
		case "enc/json.Contract":
			return 0
		}
	}
	return -1
}

func checkShape(s shape, r *argumentRule, typeOperand, depth int) bool {
	if depth > 16 || s.Kind != "Tuple" && len(s.Items) != 0 {
		return false
	}
	// A refinement extends a legacy unknown shape without redefining its kind.
	if s.RefinedKind != "" && (s.Kind != "unknown" || s.RefinedKind != "json_value" || s.Relationship != nil) {
		return false
	}
	plain := s.Element == nil && s.Success == nil && s.Reason == "" && s.Relationship == nil && len(s.Options) == 0 && len(s.Fields) == 0
	switch s.Kind {
	case "Int", "Float", "String", "Bool", "null", "never", "JSON Document", "json_value", "compiled JSONPath", "datetime.Timestamp", "duration", "compiled glob", "compiled regex", "text replacer", "random generator":
		return plain
	case "text line stream", "text result stream":
		if s.Element == nil || s.Kind == "text line stream" && s.Element.Kind != "String" ||
			s.Kind == "text result stream" && (s.Element.Kind != "Result" || s.Element.Success == nil || s.Element.Success.Kind != "String") {
			return false
		}
		fallthrough
	case "List", "Set", "JSON item stream":
		return s.Element != nil && checkShape(*s.Element, r, typeOperand, depth+1) && s.Success == nil && s.Reason == "" && s.Relationship == nil && len(s.Options) == 0 && len(s.Fields) == 0
	case "Tuple":
		if !plain || len(s.Items) < 2 {
			return false
		}
		for _, item := range s.Items {
			if !checkShape(item, r, typeOperand, depth+1) {
				return false
			}
		}
		return true
	case "Dict":
		if s.Success != nil || s.Reason != "" || s.Relationship != nil || len(s.Options) != 0 {
			return false
		}
		if s.Element != nil {
			return len(s.Fields) == 0 && checkShape(*s.Element, r, typeOperand, depth+1)
		}
		seen := map[string]bool{}
		for _, field := range s.Fields {
			if field.Name == "" || seen[field.Name] || (field.BuildCondition != "" && (!field.Optional || field.BuildCondition != invariantTag)) || !checkShape(field.Shape, r, typeOperand, depth+1) {
				return false
			}
			seen[field.Name] = true
		}
		return len(s.Fields) > 0
	case "Result":
		return s.Success != nil && checkShape(*s.Success, r, typeOperand, depth+1) && s.Element == nil && s.Reason == "" && s.Relationship == nil && len(s.Options) == 0 && len(s.Fields) == 0
	case "union":
		if s.Element != nil || s.Success != nil || s.Reason != "" || s.Relationship != nil || len(s.Fields) != 0 || len(s.Options) < 2 {
			return false
		}
		for _, option := range s.Options {
			if !checkShape(option, r, typeOperand, depth+1) {
				return false
			}
		}
		return true
	case "unknown":
		if s.Reason == "" || s.Element != nil || s.Success != nil || len(s.Options) != 0 || len(s.Fields) != 0 {
			return false
		}
		if s.Relationship == nil {
			return true
		}
		var expected string
		// Only a type_operand relationship can refer to a syntax-only operand.
		if typeOperand >= 0 && s.Relationship.ArgumentIndex != nil && *s.Relationship.ArgumentIndex == typeOperand && s.Relationship.Kind != "type_operand" {
			return false
		}
		switch s.Relationship.Kind {
		case "argument":
		case "type_operand":
			if typeOperand < 0 || s.Relationship.ArgumentIndex == nil || *s.Relationship.ArgumentIndex != typeOperand {
				return false
			}
		case "argument_element":
			expected = "List"
		case "callback_return":
			expected = "Function"
		case "result_success":
			expected = "Result"
		default:
			return false
		}
		return relationshipArgument(r, s.Relationship.ArgumentIndex, expected)
	}
	return false
}

// Dynamic codes describe a directly returned Result, not an arbitrary
// successful value or an opaque handle. All return alternatives must qualify.
func returnsResult(returns []shape) bool {
	for _, s := range returns {
		if s.Kind != "Result" && (s.Kind != "union" || !returnsResult(s.Options)) {
			return false
		}
	}
	return len(returns) != 0
}

// Static codes may be returned directly or emitted by explicit Result
// streams. A Result nested inside an ordinary List/Dict is merely data.
func canReportCode(s shape, allowStream bool) bool {
	switch s.Kind {
	case "Result":
		return true
	case "JSON item stream", "text result stream":
		return allowStream && s.Element != nil && canReportCode(*s.Element, false)
	case "union":
		for _, option := range s.Options {
			if canReportCode(option, allowStream) {
				return true
			}
		}
	}
	return false
}

func hasRecoverableReturn(returns []shape) bool {
	for _, s := range returns {
		if canReportCode(s, true) {
			return true
		}
	}
	return false
}

// Independent all-build export inventory. A native API addition/removal must
// update this list deliberately as well as its registration and descriptor.
// Runtime registry/documentation parity tests cover the build profiles; this
// guard rejects omissions even in standalone generation before publication.
var requiredNativeExports = []string{
	"builtin.Len",
	"builtin.Print",
	"builtin.Println",
	"collections/dict.Get",
	"collections/list.Append",
	"collections/list.Filter",
	"collections/list.Map",
	"collections/list.ParallelFilter",
	"collections/list.ParallelMap",
	"collections/list.Pop",
	"collections/list.Reverse",
	"collections/list.Slice",
	"collections/list.Sorted",
	"collections/list.TryPop",
	"collections/set.Add",
	"collections/set.Contains",
	"collections/set.FromList",
	"collections/set.New",
	"core/result.Code",
	"core/result.Details",
	"core/result.Error",
	"core/result.Failure",
	"core/result.Ok",
	"core/result.Success",
	"core/result.Value",
	"core/test.Equal",
	"core/test.EqualAll",
	"core/test.ExpectError",
	"datetime.Between",
	"datetime.Compare",
	"datetime.DurationParts",
	"datetime.Format",
	"datetime.FormatUTC",
	"datetime.Now",
	"datetime.Parse",
	"datetime.Timestamp",
	"datetime.TryParse",
	"enc/json.CompilePath",
	"enc/json.Decode",
	"enc/json.Dumps",
	"enc/json.Encode",
	"enc/json.Load",
	"enc/json.Loads",
	"enc/json.Parse",
	"enc/json.Query",
	"enc/json.QueryPaths",
	"enc/json.Contract",
	"enc/json.TryCompilePath",
	"enc/json.TryDecode",
	"enc/json.TryEncode",
	"enc/json.TryLoad",
	"enc/json.TryParse",
	"enc/json.TryQuery",
	"enc/json.TryQueryPaths",
	"enc/json.TryStdinItems",
	"glob.Compile",
	"glob.Match",
	"glob.TryCompile",
	"io/text.ByteLen",
	"io/text.CodePoint",
	"io/text.Contains",
	"io/text.Format",
	"io/text.FromCodePoint",
	"io/text.HasAnySuffix",
	"io/text.HasPrefix",
	"io/text.HasSuffix",
	"io/text.IsBlank",
	"io/text.Join",
	"io/text.Lines",
	"io/text.Load",
	"io/text.Lower",
	"io/text.NewReplacer",
	"io/text.ReadLine",
	"io/text.Repeat",
	"io/text.Replace",
	"io/text.Split",
	"io/text.StdinLines",
	"io/text.TrimSpace",
	"io/text.TryCodePoint",
	"io/text.TryCreate",
	"io/text.TryFromCodePoint",
	"io/text.TryLines",
	"io/text.TryLoad",
	"io/text.TryNewReplacer",
	"io/text.WordCounts",
	"io/text.Words",
	"math.Abs",
	"math.CeilToInt",
	"math.FloorToInt",
	"math.Max",
	"math.Min",
	"math.Sqrt",
	"math.ToFloat",
	"math.ToInt",
	"math.TruncToInt",
	"math.TryAbs",
	"math.TryCeilToInt",
	"math.TryFloorToInt",
	"math.TryTruncToInt",
	"net/http.TryGetJSON",
	"os/cli.Args",
	"os/cli.Fail",
	"os/env.Lookup",
	"random.IntN",
	"random.New",
	"random.SystemSeed",
	"regex.Compile",
	"regex.FindFirst",
	"regex.Match",
	"regex.TryCompile",
	"strconv.FormatInt",
	"strconv.ParseFloat",
	"strconv.ParseInt",
	"strconv.TryParseFloat",
	"strconv.TryParseInt",
}

func distinct(values []string) bool {
	if values == nil {
		return false
	}
	seen := map[string]bool{}
	for _, v := range values {
		if v == "" || seen[v] {
			return false
		}
		seen[v] = true
	}
	return true
}
func main() {
	check := flag.Bool("check", false, "check generated files without writing")
	flag.Parse()
	generate(*check)
}

func generate(check bool) {
	raw, err := os.ReadFile("native_docs.json")
	if err != nil {
		fail("%v", err)
	}
	if err := rejectDuplicateKeys(raw); err != nil {
		fail("%v", err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var src source
	if err = dec.Decode(&src); err != nil {
		fail("%v", err)
	}
	if err = dec.Decode(new(any)); err != io.EOF {
		fail("unexpected trailing source data")
	}
	var standard, jp, typedJSON, typedResult, examples strings.Builder
	tags := map[string]string{}
	var keys, labels, offsets strings.Builder
	offsets.WriteByte(0)
	for _, k := range src.KindCodes {
		if len(k.Code) != 1 || !((k.Code[0] >= 'A' && k.Code[0] <= 'Z') || (k.Code[0] >= 'a' && k.Code[0] <= 'z')) || k.Name == "" || tags[k.Name] != "" || strings.Contains(keys.String(), k.Code) || len(k.Name)+labels.Len() > 255 {
			fail("invalid kind code")
		}
		tags[k.Name] = k.Code
		keys.WriteString(k.Code)
		labels.WriteString(k.Name)
		offsets.WriteByte(byte(labels.Len()))
	}
	if len(tags) == 0 {
		fail("missing kind codes")
	}
	seen := map[string]bool{}
	expected := map[string]bool{}
	for _, key := range requiredNativeExports {
		expected[key] = true
	}
	standard.WriteByte('\n')
	jp.WriteByte('\n')
	typedJSON.WriteByte('\n')
	typedResult.WriteByte('\n')
	for _, p := range src.Packages {
		if p.Path == "" || p.Summary == "" || seen[p.Path] || !validPackageHeader(p) {
			fail("invalid package %q", p.Path)
		}
		seen[p.Path] = true
		fmt.Fprintf(&standard, "%s // %s\n", p.Path, p.Summary)
		for i := range p.Exports {
			e := &p.Exports[i]
			key := p.Path + "." + e.Name
			if seen[key] || e.Summary == "" || !cleanLine(e.Summary) || strings.Contains(e.Summary, " | ") {
				fail("invalid export %q", key)
			}
			if err := validateDeclaration(*e, tags); err != nil {
				fail("invalid declaration %s: %v", key, err)
			}
			seen[key] = true
			switch e.BuildCondition {
			case "", jsonPathTag, mapCondition, typedJSONTag:
			default:
				fail("unknown build condition for %s", key)
			}
			// Map-family entries remain in the historical packed rows for rule
			// parity. Document projects only names actually registered in this
			// build, never the raw rows; the isolated typed-loop profile cannot
			// expose them. JSONPath rows are separately link-time gated.
			out := &standard
			if e.BuildCondition == jsonPathTag {
				if p.Path != "enc/json" {
					fail("unexpected JSONPath package")
				}
				out = &jp
			} else if e.BuildCondition == typedJSONTag {
				switch p.Path {
				case "enc/json":
					out = &typedJSON
				case "core/result":
					out = &typedResult
				default:
					fail("unexpected typed JSON package")
				}
			}
			if e.Example != "" {
				if e.Arguments == nil || !cleanLine(e.Example) || len(e.Example) > 256 || strings.ContainsAny(e.Example, "\r\n\t`") {
					fail("invalid example: %s", key)
				}
				fmt.Fprintf(&examples, "\n%s.%s\t%s", p.Path, e.Name, e.Example)
			}
			fmt.Fprintf(out, "\t%s // %s", e.Declaration, e.Summary)
			if e.Arguments != nil {
				fmt.Fprintf(out, " | %s", encodeArgumentRule(key, e.Arguments, tags))
			}
			if e.Contract == nil {
				fail("missing native contract: %s", key)
			}
			if c := e.Contract; c != nil {
				if !expected[key] {
					fail("unlisted native export: %s", key)
				}
				delete(expected, key)
				if e.Arguments == nil {
					if c.TypeShape == nil || c.Returns == nil || len(c.Returns) != 0 || c.TypeShape.Kind != key || !checkShape(*c.TypeShape, nil, -1, 0) || len(c.Capabilities.Requirements) != 0 || len(c.Failures.FatalCodes) != 0 || len(c.Failures.FatalCategories) != 0 || len(c.Failures.RecoverableCodes) != 0 {
						fail("invalid type contract: %s", key)
					}
					// Keep the empty argument-rule field for the common row parser.
					fmt.Fprint(out, " | ")
				} else {
					if c.TypeShape != nil || len(c.Returns) == 0 || len(c.Returns) != 1 && len(c.Returns) != len(e.Arguments.Alternatives) {
						fail("return alternatives do not match arguments: %s", key)
					}
					for i, s := range c.Returns {
						r := *e.Arguments
						if len(c.Returns) > 1 {
							r.Alternatives = r.Alternatives[i : i+1]
						}
						if !checkShape(s, &r, typeOperandIndex(key, e.BuildCondition), 0) {
							fail("invalid return shape: %s", key)
						}
					}
				}
				if c.Failures.RecoverableCodeArgumentIndex != nil && (!returnsResult(c.Returns) || !relationshipArgument(e.Arguments, c.Failures.RecoverableCodeArgumentIndex, "String") || c.Failures.RecoverableComplete == nil || *c.Failures.RecoverableComplete) {
					fail("invalid dynamic recoverable code: %s", key)
				}
				if c.Failures.RecoverableComplete == nil || c.Capabilities.Complete == nil || !distinct(c.Failures.RecoverableCodes) || !distinct(c.Failures.FatalCategories) || !distinct(c.Failures.FatalCodes) || c.Capabilities.Requirements == nil || !distinct(c.Availability.Platforms) || len(c.Availability.Platforms) == 0 || c.Availability.Installed != nil || c.Availability.BuildCondition != "" {
					fail("incomplete contract: %s", key)
				}
				for _, platform := range c.Availability.Platforms {
					switch platform {
					case "native", "js/wasm", "wasip1/wasm":
					default:
						fail("invalid contract platform: %s", key)
					}
				}
				for _, code := range c.Failures.FatalCodes {
					if len(code) != 5 || code[0] != 'N' || strings.Trim(code[1:], "0123456789") != "" {
						fail("invalid fatal diagnostic: %s", key)
					}
				}
				conditional := map[string]bool{}
				for _, f := range c.Failures.ConditionalFatalCodes {
					if e.BuildCondition != typedJSONTag || f.BuildCondition != invariantTag || f.Category != "contract" ||
						len(f.Code) != 5 || f.Code[0] != 'N' || strings.Trim(f.Code[1:], "0123456789") != "" || conditional[f.Code] {
						fail("invalid conditional fatal diagnostic: %s", key)
					}
					for _, code := range c.Failures.FatalCodes {
						if code == f.Code {
							fail("duplicate conditional fatal diagnostic: %s", key)
						}
					}
					conditional[f.Code] = true
				}
				if len(c.Failures.RecoverableCodes) != 0 && !hasRecoverableReturn(c.Returns) {
					fail("recoverable codes require a Result or Result item stream: %s", key)
				}
				for _, code := range c.Failures.RecoverableCodes {
					if strings.Trim(code, "abcdefghijklmnopqrstuvwxyz0123456789_") != "" || code[0] < 'a' || code[0] > 'z' {
						fail("invalid recoverable code: %s", key)
					}
				}
				for key, value := range c.Availability.RuntimeRequirements {
					if key == "" || !cleanLine(key) || value == nil || *value == "" || !cleanLine(*value) {
						fail("invalid runtime requirement: %s.%s", p.Path, e.Name)
					}
				}
				for _, cap := range c.Capabilities.Requirements {
					if cap.Conditional == nil {
						fail("missing or null conditional flag: %s", key)
					}
					if cap.Category == "" || cap.Resource == "" || cap.ArgumentIndex != nil && !relationshipArgument(e.Arguments, cap.ArgumentIndex, "") {
						fail("invalid capability selector: %s", key)
					}
				}
				c.Availability.BuildCondition = e.BuildCondition
				installed := true
				c.Availability.Installed = &installed
				b, err := json.Marshal(c)
				if err != nil {
					fail("%v", err)
				}
				if strings.ContainsRune(string(b), '`') {
					fail("backtick in contract")
				}
				fmt.Fprintf(out, " | %s", b)
				c.Availability.Installed = nil
			}
			out.WriteByte('\n')
		}
	}
	for _, key := range requiredNativeExports {
		if expected[key] {
			fail("missing native export: %s", key)
		}
	}
	var outputs []generatedOutput
	gen := func(path, tag, name, doc string) {
		header := "// Code generated by gennativedocs; DO NOT EDIT.\n\n"
		if tag != "" {
			header = "//go:build " + tag + "\n\n" + header
		}
		contents := header + "package compiler\n\nconst " + name + " = `" + doc + "`\n"
		if tag == "" {
			contents += "\nconst nativeExamples = " + strconv.Quote(examples.String()) + "\n"
			contents += "\nconst nativeKindKeys = " + strconv.Quote(keys.String()) + "\nconst nativeKindText = " + strconv.Quote(labels.String()) + "\nconst nativeKindOffsets = " + strconv.Quote(offsets.String()) + "\n"
		}
		b, err := format.Source([]byte(contents))
		if err != nil {
			fail("%v", err)
		}
		outputs = append(outputs, generatedOutput{path, b})
	}
	gen("doc_native_generated.go", "", "standardDocs", standard.String())
	gen("doc_jsonpath_generated.go", jsonPathTag, "jpDocs", jp.String())
	gen("doc_typed_json_generated.go", typedJSONTag, "typedJSONDocs", typedJSON.String())
	gen("doc_typed_result_generated.go", typedJSONTag, "typedResultDocs", typedResult.String())
	// Every source export has an audited contract. Build conditions are not
	// claims about this binary; explicit unknowns remain possible.
	catalog := struct {
		SchemaVersion    int    `json:"schema_version"`
		Scope            string `json:"scope"`
		EnrichedComplete bool   `json:"enriched_complete"`
		Packages         []pkg  `json:"packages"`
	}{1, "all_builds", true, src.Packages}
	out, err := json.MarshalIndent(catalog, "", "  ")
	if err != nil {
		fail("%v", err)
	}
	outputs = append(outputs, generatedOutput{filepath.Join("..", "docs", "generated", "native-api-catalog.json"), append(out, '\n')})
	if err := publishOutputs(outputs, check, os.Rename); err != nil {
		fail("%v", err)
	}
}

func encodeArgumentRule(key string, r *argumentRule, tags map[string]string) string {

	suffix := func(s *string) string {
		if s == nil {
			return "0"
		}
		if len(*s) != 5 || (*s)[0] != 'N' {
			fail("invalid diagnostic code: %s", key)
		}
		for _, c := range (*s)[1:] {
			if !unicode.IsDigit(c) || c > '9' {
				fail("invalid diagnostic code: %s", key)
			}
		}
		return (*s)[1:]
	}
	if r.MinArgs == nil || r.MaxArgs == nil {
		fail("missing min_args or max_args: %s", key)
	}
	min, maxArgs := *r.MinArgs, *r.MaxArgs
	if min < 0 || min > 9 || maxArgs != -1 && (maxArgs < min || maxArgs > 9) || len(r.Alternatives) == 0 {
		fail("invalid argument rule: %s", key)
	}
	max := strconv.Itoa(maxArgs)
	if maxArgs == -1 {
		max = "*"
	}
	forms := make([]string, 0, len(r.Alternatives))
	for _, form := range r.Alternatives {
		if form == nil || maxArgs >= 0 && len(form) != maxArgs || maxArgs == -1 && (len(form) < min || len(form) == 0) {
			fail("invalid argument alternative: %s", key)
		}
		positions := make([]string, 0, len(form))
		for _, kinds := range form {
			if kinds == nil {
				positions = append(positions, "?")
				continue
			}
			if !distinct(kinds) || len(kinds) == 0 {
				fail("invalid kind set: %s", key)
			}
			var mask strings.Builder
			for _, kind := range kinds {
				tag, ok := tags[kind]
				if !ok {
					fail("unknown argument kind %s: %s", kind, key)
				}
				mask.WriteString(tag)
			}
			positions = append(positions, mask.String())
		}
		forms = append(forms, strings.Join(positions, ","))
	}
	return strconv.Itoa(min) + max + "/" + suffix(r.CountDiagnostic) + "/" + suffix(r.KindDiagnostic) + "/" + strings.Join(forms, ";")
}

// These are the documented native signature forms, including the optional
// and variadic notation already supported by doc, not arbitrary source code.
const identifierPattern = "[A-Za-z_][A-Za-z0-9_]*"
const qualifiedPattern = identifierPattern + "(?:\\." + identifierPattern + ")*"

var packagePath = regexp.MustCompile("^[a-z][a-z0-9_]*(?:/[a-z][a-z0-9_]*)*$")
var identifier = regexp.MustCompile("^" + identifierPattern + "$")
var functionDeclaration = regexp.MustCompile("^(" + identifierPattern + ")\\((.*)\\)(?: (" + qualifiedPattern + "))?$")
var parameterDeclaration = regexp.MustCompile("^" + identifierPattern + "(?:: (" + qualifiedPattern + "))?(?:(\\.\\.\\.)| = (\"(?:[^\"\\\\]|\\\\.)*\"))?$")

func cleanLine(s string) bool {
	return strings.TrimSpace(s) == s && !strings.ContainsRune(s, '`') && strings.IndexFunc(s, unicode.IsControl) < 0
}

func validPackageHeader(p pkg) bool {
	return packagePath.MatchString(p.Path) && cleanLine(p.Summary)
}

func validateDeclaration(e export, tags map[string]string) error {
	if !identifier.MatchString(e.Name) || !cleanLine(e.Declaration) || strings.Contains(e.Declaration, " // ") {
		return fmt.Errorf("malformed name or declaration")
	}
	if e.Arguments == nil {
		if e.Declaration != e.Name {
			return fmt.Errorf("function requires an argument rule")
		}
		return nil
	}
	r := e.Arguments
	if r.MinArgs == nil || r.MaxArgs == nil {
		return fmt.Errorf("min_args and max_args must be present and non-null")
	}
	parts := functionDeclaration.FindStringSubmatch(e.Declaration)
	if parts == nil || parts[1] != e.Name {
		return fmt.Errorf("malformed function signature")
	}
	params, err := docsyntax.SplitParameters(parts[2])
	if err != nil {
		return err
	}
	min, max := len(params), len(params)
	if kind := parts[3]; kind != "" && tags[kind] == "" {
		return fmt.Errorf("unknown declared return kind %q", kind)
	}
	for i, param := range params {
		p := parameterDeclaration.FindStringSubmatch(param)
		if p == nil {
			return fmt.Errorf("malformed parameter %q", param)
		}
		if kind := p[1]; kind != "" {
			if tags[kind] == "" {
				return fmt.Errorf("unknown declared parameter kind %q", kind)
			}
			for _, form := range r.Alternatives {
				// The last mask repeats for variadic calls. Every explicit
				// tail mask must honor the advertised element kind as well.
				end := i + 1
				if p[2] != "" && len(form) > end {
					end = len(form)
				}
				for j := i; j < end; j++ {
					if j >= len(form) || len(form[j]) != 1 || form[j][0] != kind {
						return fmt.Errorf("argument rule contradicts declared parameter kind %s at position %d", kind, j+1)
					}
				}
			}
		}
		if p[2] != "" || p[3] != "" {
			if i != len(params)-1 {
				return fmt.Errorf("optional or variadic parameter must be last")
			}
			min = i
			if p[2] != "" {
				max = -1
			}
			if p[3] != "" {
				if p[1] != "" && p[1] != "String" {
					return fmt.Errorf("quoted optional argument requires String")
				}
				if _, err := strconv.Unquote(p[3]); err != nil {
					return fmt.Errorf("invalid optional argument literal")
				}
			}
		}
	}
	// When a native display signature promises an outer return kind, an
	// enriched shape must retain it. Untyped returns may be correlated or
	// unknown without adding a language-level type inference rule.
	if e.Contract != nil && parts[3] != "" {
		for _, shape := range e.Contract.Returns {
			if shape.Kind != parts[3] {
				return fmt.Errorf("return shape contradicts declared return kind %s", parts[3])
			}
		}
	}
	if *r.MinArgs != min || *r.MaxArgs != max {
		return fmt.Errorf("argument rule arity differs from declaration: got %d/%d; want %d/%d", *r.MinArgs, *r.MaxArgs, min, max)
	}
	return nil
}
