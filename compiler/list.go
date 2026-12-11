package compiler

import (
	"sort"

	"github.com/nutria-lang/nutriac/token"
)

func listModule() *module {
	return &module{name: "list", native: map[string]builtin{
		"Append": func(m *machine, at token.Pos, args []any) any {
			if len(args) != 2 {
				m.fail(at, "list.Append expects a list and one item")
			}
			xs := m.requireList(at, "list.Append", args[0])
			if xs.iterating != 0 {
				m.fail(at, "cannot append to a list during iteration")
			}
			if xs.sorting != 0 {
				m.fail(at, "cannot append to the input list during sorting")
			}
			m.step(at)
			m.requireStorable(at, args[1])
			xs.items = append(xs.items, args[1])
			return nil
		},
		"Pop":    popList("list.Pop", false),
		"TryPop": popList("list.TryPop", true),
		"Reverse": func(m *machine, at token.Pos, args []any) any {
			if len(args) != 1 {
				m.fail(at, "list.Reverse expects one list")
			}
			xs := m.requireList(at, "list.Reverse", args[0])
			length := len(xs.items)
			m.charge(at, length)
			items := make([]any, length)
			for i, item := range xs.items {
				items[length-1-i] = item
			}
			return &list{items: items}
		},
		"Sorted": func(m *machine, at token.Pos, args []any) any {
			if len(args) != 2 {
				m.fail(at, "list.Sorted expects a list and a comparator")
			}
			xs := m.requireList(at, "list.Sorted", args[0])
			compare, ok := args[1].(*function)
			if !ok || len(compare.decl.Params) != 2 {
				m.fail(at, "list.Sorted comparator must be a Nutria function with two parameters")
			}
			m.charge(at, len(xs.items))
			items := append([]any(nil), xs.items...)
			xs.sorting++
			defer func() { xs.sorting-- }()
			sort.SliceStable(items, func(i, j int) bool {
				m.step(at)
				value := m.call(compare, at, []any{items[i], items[j]})
				before, ok := value.(bool)
				if !ok {
					m.fail(at, "list.Sorted comparator %s must return a boolean, got %s", compare.decl.Name.Text, typeName(value))
				}
				return before
			})
			return &list{items: items}
		},
		"Slice": func(m *machine, at token.Pos, args []any) any {
			if len(args) != 3 {
				m.fail(at, "list.Slice expects a list, start, and end")
			}
			xs := m.requireList(at, "list.Slice", args[0])
			start, startOK := args[1].(int64)
			end, endOK := args[2].(int64)
			if !startOK || !endOK {
				m.fail(at, "list.Slice bounds must be integers")
			}
			if start < 0 || end < start || end > int64(len(xs.items)) {
				m.fail(at, "list.Slice bounds [%d, %d) out of range for length %d", start, end, len(xs.items))
			}
			m.charge(at, int(end-start))
			items := append([]any(nil), xs.items[int(start):int(end)]...)
			return &list{items: items}
		},
	}}
}

func popList(name string, recoverEmpty bool) builtin {
	return func(m *machine, at token.Pos, args []any) any {
		if len(args) != 1 {
			m.fail(at, "%s expects one list", name)
		}
		xs := m.requireList(at, name, args[0])
		if xs.iterating != 0 {
			m.fail(at, "cannot pop from a list during iteration")
		}
		if xs.sorting != 0 {
			m.fail(at, "cannot pop from the input list during sorting")
		}
		m.step(at)
		last := len(xs.items) - 1
		if last < 0 {
			const message = "cannot pop from an empty list"
			if recoverEmpty {
				return inputResult{failure: &inputFailure{code: "empty_list", message: message}}
			}
			m.fail(at, "%s: %s", name, message)
		}
		item := xs.items[last]
		// The list retains its backing array; release the removed reference.
		xs.items[last] = nil
		xs.items = xs.items[:last]
		if recoverEmpty {
			return inputResult{value: item}
		}
		return item
	}
}

func (m *machine) requireList(at token.Pos, name string, value any) *list {
	xs, ok := value.(*list)
	if !ok {
		m.fail(at, "%s expects a list, got %s", name, typeName(value))
	}
	return xs
}
