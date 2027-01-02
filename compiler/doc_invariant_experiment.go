//go:build nutria_experimental_typed_json && nutria_experimental_record_invariants

package compiler

import "encoding/json"

// The all-builds catalog describes conditional failures. Materialize only
// enabled ones for installed native documentation. Failure discovery still
// uses the static catalog plus the selected target graph for precise witnesses.
func installedInvariantDocContract(path, name string, raw json.RawMessage) json.RawMessage {
	if path != "enc/json" || (name != "Decode" && name != "Encode") {
		return raw
	}
	var c map[string]json.RawMessage
	if json.Unmarshal(raw, &c) != nil {
		return raw
	}
	var f map[string]json.RawMessage
	if json.Unmarshal(c["failures"], &f) != nil {
		return raw
	}
	var conditional []struct {
		Code           string `json:"code"`
		Category       string `json:"category"`
		BuildCondition string `json:"build_condition"`
	}
	var codes, categories []string
	if json.Unmarshal(f["conditional_fatal_codes"], &conditional) != nil || json.Unmarshal(f["fatal_codes"], &codes) != nil || json.Unmarshal(f["fatal_categories"], &categories) != nil {
		return raw
	}
	add := func(items []string, v string) []string {
		for _, x := range items {
			if x == v {
				return items
			}
		}
		return append(items, v)
	}
	for _, item := range conditional {
		if item.BuildCondition == "nutria_experimental_record_invariants" {
			codes = add(codes, item.Code)
			categories = add(categories, item.Category)
		}
	}
	f["fatal_codes"], _ = json.Marshal(codes)
	f["fatal_categories"], _ = json.Marshal(categories)
	c["failures"], _ = json.Marshal(f)
	out, err := json.Marshal(c)
	if err != nil {
		return raw
	}
	return out
}
