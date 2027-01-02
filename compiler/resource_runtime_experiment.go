//go:build nutria_experimental_prepared_program && nutria_experimental_resource_runtime

package compiler

import (
	"context"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"sync"

	"github.com/nutria-lang/nutriac/ast"
	"github.com/nutria-lang/nutriac/token"
)

const ExperimentalResourceRuntimeAvailable = true
const MaxResourceCounter uint64 = 1<<53 - 1

// ResourceLimits are copied at the invocation boundary. Nil means measure
// without an additional cap; a pointer to zero prohibits the resource.
type ResourceLimits struct {
	ListElements  *uint64           `json:"list_elements,omitempty"`
	DictEntries   *uint64           `json:"dict_entries,omitempty"`
	SetMembers    *uint64           `json:"set_members,omitempty"`
	ExternalCalls *uint64           `json:"external_calls,omitempty"`
	Operations    map[string]uint64 `json:"operations,omitempty"`
}
type ResourceOperationUsage struct {
	Operation string `json:"operation"`
	Attempts  uint64 `json:"attempts"`
}
type ResourceRejection struct {
	Reason    string `json:"reason"`
	Resource  string `json:"resource,omitempty"`
	Operation string `json:"operation,omitempty"`
	Limit     uint64 `json:"limit"`
	Used      uint64 `json:"used"`
	Requested uint64 `json:"requested"`
}

// ResourceUsage reports admitted logical growth and guest call attempts,
// including on a failed invocation. It does not measure physical memory.
type ResourceUsage struct {
	ListElements  uint64                   `json:"list_elements"`
	DictEntries   uint64                   `json:"dict_entries"`
	SetMembers    uint64                   `json:"set_members"`
	ExternalCalls uint64                   `json:"external_calls"`
	Operations    []ResourceOperationUsage `json:"operations"`
	Rejection     *ResourceRejection       `json:"rejection,omitempty"`
}
type ResourceRunResult struct {
	Result ProgramResult `json:"result"`
	Usage  ResourceUsage `json:"usage"`
}
type resourceRuntimeState struct{ resourceMeter *runtimeResourceMeter }
type runtimeResourceMeter struct {
	caps, used    [4]uint64
	operationCaps map[string]uint64
	operations    map[string]uint64
	wrappers      map[runtimeNativeKey]builtin
	rejection     *ResourceRejection
}

var runtimeResourceNames = [4]string{"list_elements", "dict_entries", "set_members", "external_calls"}

// Separate method; the existing Run and its Go types do not change.
func (p *Program) RunWithResources(ctx context.Context, opts ProgramRunOptions, limits ResourceLimits) (ResourceRunResult, error) {
	result := ResourceRunResult{Usage: ResourceUsage{Operations: []ResourceOperationUsage{}}}
	if p == nil || len(p.entries) == 0 {
		return result, embeddedConfigError("a compiled program is required")
	}
	m, err := newRuntimeResourceMeter(p, limits)
	if err != nil {
		return result, err
	}
	result.Result, err = p.run(ctx, opts, nil, m)
	result.Usage = m.usage()
	return result, err
}
func newRuntimeResourceMeter(p *Program, l ResourceLimits) (*runtimeResourceMeter, error) {
	m := &runtimeResourceMeter{}
	for i, cap := range []*uint64{l.ListElements, l.DictEntries, l.SetMembers, l.ExternalCalls} {
		m.caps[i] = MaxResourceCounter
		if cap != nil {
			if *cap > MaxResourceCounter {
				return nil, embeddedConfigError("resource limit exceeds exact JSON integer range: " + runtimeResourceNames[i])
			}
			m.caps[i] = *cap
		}
	}
	// Registry has at most 128 host exports and a fixed native inventory.
	if len(l.Operations) > 256 {
		return nil, embeddedConfigError("too many resource operation limits")
	}
	if len(l.Operations) > 0 {
		m.operationCaps = make(map[string]uint64, len(l.Operations))
		var invalid string
		found := false
		for k, v := range l.Operations {
			if len(k) > 128 {
				return nil, embeddedConfigError("invalid resource operation key length")
			}
			spec, ok := runtimeNativeRegistry()[k]
			_, host := p.slots[k]
			if v > MaxResourceCounter || !(host || ok && spec.external) {
				if !found || k < invalid {
					invalid, found = k, true
				}
				continue
			}
			m.operationCaps[strings.Clone(k)] = v
		}
		if found {
			return nil, embeddedConfigError("invalid resource operation limit: " + invalid)
		}
	}
	return m, nil
}
func (m *runtimeResourceMeter) usage() ResourceUsage {
	u := ResourceUsage{ListElements: m.used[0], DictEntries: m.used[1], SetMembers: m.used[2], ExternalCalls: m.used[3], Operations: make([]ResourceOperationUsage, 0, len(m.operations))}
	for k, v := range m.operations {
		u.Operations = append(u.Operations, ResourceOperationUsage{k, v})
	}
	sort.Slice(u.Operations, func(i, j int) bool { return u.Operations[i].Operation < u.Operations[j].Operation })
	if m.rejection != nil {
		r := *m.rejection
		u.Rejection = &r
	}
	return u
}
func (m *machine) resourceActive() bool                     { return m.resourceMeter != nil }
func (m *machine) setResourceMeter(r *runtimeResourceMeter) { m.resourceMeter = r }
func (m *runtimeResourceMeter) reject(at token.Pos, resource, op string, cap, used, want uint64) {
	m.rejection = &ResourceRejection{Reason: "limit", Resource: resource, Operation: op, Limit: cap, Used: used, Requested: want}
	panic(&token.Diagnostic{At: at, Code: token.ResourceLimit, Message: fmt.Sprintf("resource limit exceeded: %s (operation %q, used %d, requested %d, limit %d)", resource, op, used, want, cap)})
}
func (m *machine) resourceGrowth(at token.Pos, kind, n int) {
	r := m.resourceMeter
	if r == nil || n == 0 {
		return
	}
	if n < 0 || kind < 0 || kind > runtimeResourceSet {
		panic("invalid internal resource growth")
	}
	want := uint64(n)
	if want > r.caps[kind]-r.used[kind] {
		r.reject(at, runtimeResourceNames[kind], "", r.caps[kind], r.used[kind], want)
	}
	r.used[kind] += want
}
func (m *runtimeResourceMeter) external(at token.Pos, name string) {
	const i = runtimeResourceExternal
	if m.used[i] >= m.caps[i] {
		m.reject(at, runtimeResourceNames[i], name, m.caps[i], m.used[i], 1)
	}
	used := m.operations[name]
	if cap, ok := m.operationCaps[name]; ok && used >= cap {
		m.reject(at, "operation_attempts", name, cap, used, 1)
	}
	// Commit both counters only after both checks pass.
	m.used[i]++
	if m.operations == nil {
		m.operations = make(map[string]uint64)
	}
	m.operations[name] = used + 1
}
func (m *runtimeResourceMeter) unsupported(at token.Pos, name string) {
	m.rejection = &ResourceRejection{Reason: "unsupported_operation", Operation: name}
	panic(&token.Diagnostic{At: at, Code: token.ResourceUnsupported, Message: "operation is not audited for runtime resource accounting: " + name})
}

// This inventory is independent from static bounds and purity. All installed
// exports are classified explicitly as audited zero, audited growth, or
// unsupported. Newly added/unclassified native values are denied at dispatch.
type runtimeNativeSpec struct {
	class    string
	external bool
}

var runtimeNativeGroups = []struct{ class, names string }{
	{"zero", "|core.Print|core.Println|core.Len|list.Pop|list.TryPop|dict.Get|set.New|set.Contains|text.Load|text.TryLoad|text.TryCreate|text.ReadLine|text.Repeat|text.TrimSpace|text.Join|text.Format|text.HasPrefix|text.HasAnySuffix|text.IsBlank|text.HasSuffix|text.Contains|text.NewReplacer|text.TryNewReplacer|text.Replace|text.Lower|text.ByteLen|text.CodePoint|text.FromCodePoint|text.TryCodePoint|text.TryFromCodePoint|json.Dumps|env.Lookup|datetime.Now|datetime.Parse|datetime.TryParse|datetime.Format|datetime.FormatUTC|datetime.Compare|datetime.Between|datetime.DurationParts|random.New|random.SystemSeed|random.IntN|cli.Fail|result.Ok|result.Value|result.Code|result.Error|result.Success|result.Failure|test.Equal|test.EqualAll|test.ExpectError|glob.Compile|glob.TryCompile|glob.Match|regex.Compile|regex.TryCompile|regex.Match|strconv.FormatInt|strconv.ParseInt|strconv.TryParseInt|strconv.ParseFloat|strconv.TryParseFloat|math.Abs|math.TryAbs|math.Sqrt|math.Min|math.Max|math.ToFloat|math.ToInt|math.FloorToInt|math.CeilToInt|math.TruncToInt|math.TryFloorToInt|math.TryCeilToInt|math.TryTruncToInt|json.CompilePath|json.TryCompilePath|json.Parse|json.TryParse|text.Lines|text.TryLines|text.StdinLines|"},
	{"metered", "|list.Append|list.Reverse|list.Slice|list.Sorted|set.Add|set.FromList|text.Split|text.Words|text.WordCounts|cli.Args|json.Loads|json.Load|json.TryLoad|http.TryGetJSON|list.Map|list.Filter|"},
	{"unsupported", "|list.ParallelMap|list.ParallelFilter|json.TryStdinItems|regex.FindFirst|result.Details|json.Query|json.QueryPaths|json.TryQuery|json.TryQueryPaths|json.Decode|json.TryDecode|json.Encode|json.TryEncode|json.Contract|workspace.TryCreate|workspace.TryWrite|workspace.TryRead|workspace.TryMkdir|workspace.TryList|workspace.TryRename|workspace.TryRemove|workspace.ListInputs|"},
}

func runtimeNativeClass(name string) string {
	key := "|" + name + "|"
	for _, g := range runtimeNativeGroups {
		if strings.Contains(g.names, key) {
			return g.class
		}
	}
	return ""
}

var runtimeRegistry struct {
	once  sync.Once
	specs map[string]runtimeNativeSpec
}

func runtimeNativeRegistry() map[string]runtimeNativeSpec {
	runtimeRegistry.once.Do(func() {
		out := make(map[string]runtimeNativeSpec)
		add := func(name string) {
			external, known := resourceExternalNative(name)
			class := runtimeNativeClass(name)
			if !known {
				class = ""
			}
			out[name] = runtimeNativeSpec{class, external}
		}
		for name := range core {
			add("core." + name)
		}
		for _, p := range standardPackages {
			mod := p.build()
			for name := range mod.native {
				add(mod.name + "." + name)
			}
		}
		runtimeRegistry.specs = out
	})
	return runtimeRegistry.specs
}

// Cache by immutable module identity and export token, so a hot native
// call need not allocate a module-qualified string on every lookup.
type runtimeNativeKey struct {
	module *module
	export string
}

func (m *machine) resourceNativeValue(name string, v builtin) builtin {
	return m.resourceWrapNative(runtimeNativeKey{export: name}, name, v)
}
func (m *machine) resourceModuleValue(mod *module, name string, v builtin) builtin {
	if strings.HasPrefix(mod.name, "host/") {
		return v
	}
	key := runtimeNativeKey{module: mod, export: name}
	if wrap := m.resourceMeter.wrappers[key]; wrap != nil {
		return wrap
	}
	return m.resourceWrapNative(key, mod.name+"."+name, v)
}
func (m *machine) resourceWrapNative(key runtimeNativeKey, name string, v builtin) builtin {
	r := m.resourceMeter
	if r == nil {
		return v
	}
	if wrap := r.wrappers[key]; wrap != nil {
		return wrap
	}
	external, known := resourceExternalNative(name)
	class := runtimeNativeClass(name)
	wrap := builtin(func(m *machine, at token.Pos, args []any) any {
		if !known || class == "" || class == "unsupported" {
			m.resourceMeter.unsupported(at, name)
		}
		if external {
			m.resourceMeter.external(at, name)
		}
		return v(m, at, args)
	})
	if r.wrappers == nil {
		r.wrappers = make(map[runtimeNativeKey]builtin)
	}
	r.wrappers[key] = wrap
	return wrap
}
func (m *machine) resourceCoreValue(name string, v any) any {
	// Core lookups happen after locals, parameters, captures and imports.
	// A previously wrapped alias of the same name must not be wrapped twice.
	if raw, ok := v.(builtin); ok {
		if original := core[name]; original != nil && reflect.ValueOf(raw).Pointer() == reflect.ValueOf(original).Pointer() {
			key := runtimeNativeKey{export: name}
			if wrap := m.resourceMeter.wrappers[key]; wrap != nil {
				return wrap
			}
			return m.resourceWrapNative(key, "core."+name, raw)
		}
	}
	return v
}
func (m *machine) resourceKnownCall(f *frame, e *ast.Expr, v any) any {
	if e.Kind != "member" || len(e.Args) != 1 {
		return v
	} // direct cached self-tail call
	mod := f.fn.imports[e.Args[0].Text]
	if mod == nil {
		return v
	}
	// The only cached direct native fast paths today are these two
	// audited zero-external operations, which charge growth internally.
	// Any future cached native uses the registry admission wrapper.
	if mod.name == "list" && e.Text == "Append" || mod.name == "set" && e.Text == "Add" {
		return v
	}
	switch x := v.(type) {
	case builtin:
		return m.resourceModuleValue(mod, e.Text, x)
	case lineBuiltin:
		return lineBuiltin(m.resourceModuleValue(mod, e.Text, builtin(x)))
	case spanBuiltin:
		return spanBuiltin(m.resourceModuleValue(mod, e.Text, builtin(x)))
	}
	return v
}
func (m *machine) resourceHostAttempt(at token.Pos, path, name string) {
	if r := m.resourceMeter; r != nil {
		r.external(at, path+"."+name)
	}
}
