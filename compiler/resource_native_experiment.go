//go:build nutria_experimental_resources

package compiler

import (
	"strings"

	"github.com/nutria-lang/nutriac/token"
)

// Explicit inventory independent of purity. Unknown is a deliberate
// classification, and a newly registered export defaults to full unknown.
var resourceNativeGroups = []struct{ kind, names string }{
	{"zero", "|core.Print|core.Println|list.Pop|list.TryPop|dict.Get|set.Contains|text.Load|text.TryLoad|text.TryCreate|text.ReadLine|text.Repeat|text.TrimSpace|text.Join|text.Format|text.HasPrefix|text.HasAnySuffix|text.IsBlank|text.HasSuffix|text.Contains|text.NewReplacer|text.TryNewReplacer|text.Replace|text.Lower|text.ByteLen|text.CodePoint|text.FromCodePoint|text.TryCodePoint|text.TryFromCodePoint|json.Dumps|env.Lookup|datetime.Now|datetime.Parse|datetime.TryParse|datetime.Format|datetime.FormatUTC|datetime.Compare|datetime.Between|datetime.DurationParts|random.New|random.SystemSeed|random.IntN|cli.Fail|result.Ok|result.Value|result.Code|result.Error|result.Success|result.Failure|test.Equal|test.EqualAll|test.ExpectError|glob.Compile|glob.TryCompile|glob.Match|regex.Compile|regex.TryCompile|regex.Match|strconv.FormatInt|strconv.ParseInt|strconv.TryParseInt|strconv.ParseFloat|strconv.TryParseFloat|math.Abs|math.TryAbs|math.Sqrt|math.Min|math.Max|math.ToFloat|math.ToInt|math.FloorToInt|math.CeilToInt|math.TruncToInt|math.TryFloorToInt|math.TryCeilToInt|math.TryTruncToInt|json.CompilePath|json.TryCompilePath|json.Parse|json.TryParse|"},
	{"len", "|core.Len|"},
	{"append", "|list.Append|"},
	{"set_add", "|set.Add|"},
	{"set_new", "|set.New|"},
	{"reverse", "|list.Reverse|"},
	{"slice", "|list.Slice|"},
	{"set_from_list", "|set.FromList|"},
	{"split", "|text.Split|"},
	{"words", "|text.Words|"},
	{"word_counts", "|text.WordCounts|"},
	{"args", "|cli.Args|"},
	{"json", "|json.Loads|json.Load|json.TryLoad|http.TryGetJSON|"},
	{"unknown", "|regex.FindFirst|result.Details|json.Query|json.QueryPaths|json.TryQuery|json.TryQueryPaths|json.Decode|json.TryDecode|json.Encode|json.TryEncode|json.Contract|workspace.TryCreate|workspace.TryWrite|workspace.TryRead|workspace.TryMkdir|workspace.TryList|workspace.TryRename|workspace.TryRemove|workspace.ListInputs|"},
	{"transform", "|list.Map|list.Filter|list.ParallelMap|list.ParallelFilter|"},
	{"sorted", "|list.Sorted|"},
	{"text_stream", "|text.Lines|text.TryLines|text.StdinLines|"},
	{"json_stream", "|json.TryStdinItems|"},
}

func resourceNativeClass(name string) string {
	key := "|" + name + "|"
	for _, g := range resourceNativeGroups {
		if strings.Contains(g.names, key) {
			return g.kind
		}
	}
	return ""
}

// Count an attempted guest-level external operation once per invocation.
// Stream consumption is not another guest-call attempt; WordCounts is
// itself a consuming native operation. Backend-specific syscalls are out of scope.
func resourceExternalNative(name string) (bool, bool) {
	if name == "text.WordCounts" || strings.HasPrefix(name, "workspace.") {
		return true, true
	}
	fx, known := nativeEffect(name)
	const external = effectStdout | effectStdin | effectRead | effectCreate | effectNetwork | effectEnv | effectClock | effectEntropy | effectArgs
	return fx&external != 0, known
}
func (s *resourceScan) native(call resourceCall, args []resourceValue, at token.Pos) (resourceValue, resourceCosts) {
	name := call.callee.native
	v := resourceValue{kind: "nonstream"}
	c := zeroResources()
	r := s.reason(at, "unknown_native_growth", name)
	arith := s.reason(at, "expression_limit", name)
	arg := func(i int) resourceValue {
		if i >= len(args) {
			return resourceValue{}
		}
		return args[i]
	}
	kind := resourceNativeClass(name)
	if kind == "" {
		if _, ok := s.a.effects.programHostArity(name); ok {
			c = operationCost(name)
			for i := resourceList; i <= resourceSet; i++ {
				c.bounds[i] = resUnknown(s.reason(at, "unknown_adapter_result", name))
			}
			return resourceValue{}, c
		}
		return resourceValue{}, unknownResources(s.reason(at, "unclassified_native", name))
	}
	var g resourceCosts
	switch kind {
	case "zero":
		g = zeroResources()
		// Some zero-growth APIs forward an existing value, potentially
		// including opaque streams. Do not infer nonstream for those.
		if name == "result.Value" || name == "dict.Get" || name == "list.Pop" || name == "list.TryPop" {
			v.kind = ""
		}
	case "len":
		g = zeroResources()
		v.kind = "Int"
		v.intLength = arg(0).length
	case "append":
		g = growth(resourceList, resOne, r)
	case "set_add":
		g = growth(resourceSet, resOne, r)
	case "set_new":
		g = zeroResources()
		v.kind = "Set"
		v.length = resZero
	case "reverse", "slice", "set_from_list", "transform", "sorted":
		v.kind = "List"
		v.length = arg(0).length
		// Slice's validated explicit stop/start give a sound upper bound
		// even when the input's length is unknown.
		if kind == "slice" && arg(1).literalInt && arg(2).literalInt && arg(1).integer >= 0 && arg(2).integer >= arg(1).integer {
			v.length = resConst(uint64(arg(2).integer - arg(1).integer))
		}
		k := resourceList
		if kind == "set_from_list" {
			v.kind = "Set"
			k = resourceSet
		}
		g = growth(k, v.length, r)
		if kind == "transform" || kind == "sorted" {
			count := v.length
			if kind == "sorted" {
				count = nil
			}
			callback := s.a.analyze(call.callback.target, s.depth+1, at).substitute(nil, s.reason(at, "unknown_callback_input", name))
			// Sorted comparisons have unspecified multiplicity. Map/filter
			// have at most one logical invocation per element; their
			// speculative worker allocations are not guest-visible slots.
			g = g.combine("add", callback.repeat(count, s.reason(at, "unknown_callback_count", name)), arith)
		}
	case "split", "words":
		v.kind = "List"
		v.length = resConst(uint64(sourceLimit))
		if kind == "split" {
			v.length = resConst(uint64(splitFieldLimit))
		}
		if arg(0).kind == "String" && arg(0).length != nil {
			v.length = arg(0).length
			if kind == "split" {
				v.length = resOp("add", v.length, resOne)
			}
		}
		g = growth(resourceList, v.length, r)
	case "word_counts":
		v.kind = "Dict"
		v.length = resConst(uint64(textWordKeyLimit))
		g = growth(resourceDict, v.length, r)
	case "args":
		v.kind = "List"
		v.length = resConst(uint64(maxScriptArgs))
		g = growth(resourceList, v.length, r)
	case "json":
		// Plain JSON loading creates only List and Dict slots; each
		// materialized element or entry consumes at least one input byte.
		// HTTP response parsing has its own payload shape and must remain
		// unknown unless separately audited.
		v.kind = "nonstream"
		if name == "http.TryGetJSON" {
			g = zeroResources()
			g.bounds[resourceList] = resUnknown(r)
			g.bounds[resourceDict] = resUnknown(r)
		} else {
			bound := resConst(uint64(sourceLimit))
			if name == "json.Loads" && arg(0).kind == "String" && arg(0).length != nil {
				// Each slot requires at least one distinct source code point.
				bound = arg(0).length
			}
			g = growth(resourceList, bound, r).combine("add", growth(resourceDict, bound, r), arith)
		}
	case "text_stream":
		v.kind = "textstream"
		v.length = resConst(uint64(textStreamLimit + 1))
		v.stable = true
		g = zeroResources()
		// A Try variant wraps the stream in Result; do not treat that
		// Result as a proven iterator.
		if name == "text.TryLines" {
			v.kind = ""
			v.length = nil
		}
	case "json_stream":
		v.kind = "jsonstream"
		v.length = resConst(uint64(jsonStreamByteLimit + 1))
		v.stable = true
		g = zeroResources()
	default:
		v.kind = ""
		g = zeroResources()
		for i := resourceList; i <= resourceSet; i++ {
			g.bounds[i] = resUnknown(r)
		}
	}
	c = c.combine("add", g, arith)
	if external, known := resourceExternalNative(name); external {
		c = c.combine("add", operationCost(name), arith)
	} else if !known {
		u := resUnknown(s.reason(at, "unclassified_external", name))
		c.bounds[resourceExternal] = c.bounds[resourceExternal].combine("add", u, arith)
		c.wildcard = u
	}
	return v, c
}
