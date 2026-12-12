package compiler

import "github.com/nutria-lang/nutriac/token"

func setModule() *module {
	return &module{name: "set", lineArgs: map[string]bool{"Add": true, "Contains": true}, native: map[string]builtin{
		"New": func(m *machine, at token.Pos, args []any) any {
			if len(args) != 0 {
				m.fail(at, "set.New expects no arguments")
			}
			m.step(at)
			return newOrdered(true)
		},
		"Add": func(m *machine, at token.Pos, args []any) any {
			s := m.setReceiver(at, "set.Add", args)
			if s.iterating != 0 {
				m.fail(at, "cannot add to a set during iteration")
			}
			if line, ok := args[1].(*streamBinding); ok {
				m.step(at)
				// Look up the string without boxing it. Only a new member
				// needs a retained string; never retain the reusable binding.
				value := line.line
				if _, exists := s.items[value]; exists {
					return false
				}
				if line.boxed == nil {
					line.boxed = value
				}
				s.insertSetMember(line.boxed)
				return true
			}
			key := m.key(at, args[1])
			m.step(at)
			if _, exists := s.items[key]; exists {
				return false
			}
			s.insertSetMember(key)
			return true
		},
		"Contains": func(m *machine, at token.Pos, args []any) any {
			s := m.setReceiver(at, "set.Contains", args)
			if line, ok := args[1].(*streamBinding); ok {
				m.step(at)
				_, exists := s.items[line.line]
				return exists
			}
			key := m.key(at, args[1])
			m.step(at)
			_, exists := s.items[key]
			return exists
		},
	}}
}

// The caller has already checked for the key and charged the execution budget.
func (s *ordered) insertSetMember(key any) {
	s.keys = append(s.keys, key)
	s.items[key] = nil
}

func (m *machine) setReceiver(at token.Pos, name string, args []any) *ordered {
	if len(args) != 2 {
		m.fail(at, "%s expects a set and one member", name)
	}
	s, ok := args[0].(*ordered)
	if !ok || !s.set {
		m.fail(at, "%s expects a set, got %s", name, typeName(args[0]))
	}
	return s
}
