// Package engine provides a high-performance fuzzy search engine for Appman catalog entries.
package engine

import (
	"strings"
)

// FilterEngine evaluates filter expressions against the search index.
type FilterEngine struct {
	index *SearchIndex
}

// NewFilterEngine creates a new filter engine.
func NewFilterEngine(index *SearchIndex) *FilterEngine {
	return &FilterEngine{index: index}
}

// Parse parses a filter string into a FilterNode.
// Syntax: "category:utility category:network" (AND)
//         "category:utility | category:network" (OR)
//         "!category:utility" (NOT)
//         "name:fire" (field contains)
//         "name=fire" (field equals)
//         "name^fire" (field prefix)
func (f *FilterEngine) Parse(filterSpec string) (FilterNode, error) {
	if strings.TrimSpace(filterSpec) == "" {
		return nil, nil
	}
	
	// Split by whitespace, respecting quoted strings
	tokens := tokenizeFilter(filterSpec)
	if len(tokens) == 0 {
		return nil, nil
	}
	
	// Parse tokens into AST
	// Simple approach: implicit AND between tokens, | for OR, ! for NOT
	nodes := make([]FilterNode, 0, len(tokens))
	
	for i := 0; i < len(tokens); i++ {
		token := tokens[i]
		
		// Handle OR operator
		if token == "|" {
			if len(nodes) < 2 {
				continue // malformed, skip
			}
			right := nodes[len(nodes)-1]
			left := nodes[len(nodes)-2]
			nodes = nodes[:len(nodes)-2]
			nodes = append(nodes, &OrFilter{Left: left, Right: right})
			continue
		}
		
		// Handle NOT operator
		if strings.HasPrefix(token, "!") {
			inner, err := f.parseToken(token[1:])
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, &NotFilter{Child: inner})
			continue
		}
		
		// Regular token
		node, err := f.parseToken(token)
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, node)
	}
	
	// Combine with AND
	if len(nodes) == 0 {
		return nil, nil
	}
	if len(nodes) == 1 {
		return nodes[0], nil
	}
	
	result := nodes[0]
	for i := 1; i < len(nodes); i++ {
		result = &AndFilter{Left: result, Right: nodes[i]}
	}
	return result, nil
}

// parseToken parses a single filter token like "category:utility" or "name:fire"
func (f *FilterEngine) parseToken(token string) (FilterNode, error) {
	// Check for operators: = (equals), : (contains), ^ (prefix), ~ (regex)
	for i := 0; i < len(token); i++ {
		switch token[i] {
		case '=', ':', '^', '~':
			field := strings.ToLower(token[:i])
			value := token[i+1:]
			// category / cat → dedicated bitset filter
			if field == "category" || field == "cat" {
				vals := splitComma(value)
				cf := &CategoryFilter{Values: vals, IncludeChildren: true}
				return cf, nil
			}
			op := FilterOpContains
			switch token[i] {
			case '=':
				op = FilterOpEquals
			case '^':
				op = FilterOpPrefix
			case '~':
				op = FilterOpRegex
			}
			return &FieldFilter{Field: field, Op: op, Value: value}, nil
		}
	}
	// Default: treat as category filter for backward compatibility
	cf := &CategoryFilter{Values: splitComma(token), IncludeChildren: true}
	return cf, nil
}

func splitComma(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return []string{s}
	}
	return out
}

// tokenizeFilter splits a filter string into tokens, respecting quotes.
func tokenizeFilter(s string) []string {
	var tokens []string
	var current strings.Builder
	inQuotes := false
	quoteChar := rune(0)
	
	for _, r := range s {
		switch {
		case !inQuotes && (r == '"' || r == '\''):
			inQuotes = true
			quoteChar = r
		case inQuotes && r == quoteChar:
			inQuotes = false
			quoteChar = 0
		case !inQuotes && (r == ' ' || r == '\t'):
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(r)
		}
	}
	
	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}
	
	return tokens
}

// Evaluate evaluates a filter node and returns a bitset of matching entry indices.
func (f *FilterEngine) Evaluate(node FilterNode) *BitSet {
	if node == nil {
		// Empty filter matches everything
		bs := NewBitSet(uint(f.index.entryCount))
		bs.SetRange(0, uint(f.index.entryCount)-1)
		return bs
	}
	return node.Evaluate(f.index)
}

// ApplyCandidates filters a candidate slice using a filter node.
func (f *FilterEngine) ApplyCandidates(candidates []int, node FilterNode) []int {
	if node == nil || len(candidates) == 0 {
		return candidates
	}
	
	bs := f.Evaluate(node)
	if bs == nil {
		return nil
	}
	
	result := make([]int, 0, len(candidates))
	for _, idx := range candidates {
		if bs.Test(uint(idx)) {
			result = append(result, idx)
		}
	}
	return result
}

// FilterNode implementations

// AndFilter represents a logical AND.
type AndFilter struct {
	Left, Right FilterNode
}

func (f *AndFilter) Evaluate(idx *SearchIndex) *BitSet {
	left := f.Left.Evaluate(idx)
	right := f.Right.Evaluate(idx)
	return left.Intersection(right)
}

// OrFilter represents a logical OR.
type OrFilter struct {
	Left, Right FilterNode
}

func (f *OrFilter) Evaluate(idx *SearchIndex) *BitSet {
	left := f.Left.Evaluate(idx)
	right := f.Right.Evaluate(idx)
	return left.Union(right)
}

// NotFilter represents a logical NOT.
type NotFilter struct {
	Child FilterNode
}

func (f *NotFilter) Evaluate(idx *SearchIndex) *BitSet {
	all := NewBitSet(uint(idx.entryCount))
	all.SetRange(0, uint(idx.entryCount)-1)
	child := f.Child.Evaluate(idx)
	return all.Difference(child)
}

// CategoryFilter matches entries by category name.
type CategoryFilter struct {
	Values       []string
	IncludeChildren bool // Whether to include child categories
}

// SetIncludeChildren enables hierarchical category matching.
func (f *CategoryFilter) SetIncludeChildren(include bool) {
	f.IncludeChildren = include
}

func (f *CategoryFilter) Evaluate(idx *SearchIndex) *BitSet {
	if len(f.Values) == 0 {
		return NewBitSet(uint(idx.entryCount))
	}

	var result *BitSet
	for _, val := range f.Values {
		val = strings.ToLower(strings.TrimSpace(val))
		if bs, ok := idx.categoryBitsets[val]; ok {
			if result == nil {
				result = bs.Clone()
			} else {
				result = result.Union(bs)
			}
		}

		// Include child categories if hierarchy is available
		if f.IncludeChildren && idx.categoryTree != nil {
			children := idx.categoryTree[val]
			for _, child := range children {
				if bs, ok := idx.categoryBitsets[child]; ok {
					if result == nil {
						result = bs.Clone()
					} else {
						result = result.Union(bs)
					}
				}
			}
		}
	}

	if result == nil {
		return NewBitSet(uint(idx.entryCount)) // empty
	}
	return result
}

// FieldFilter matches entries by field content.
type FieldFilter struct {
	Field string
	Op    FilterOp
	Value string
}

func (f *FieldFilter) Evaluate(idx *SearchIndex) *BitSet {
	value := strings.ToLower(strings.TrimSpace(f.Value))
	if value == "" {
		return NewBitSet(uint(idx.entryCount))
	}
	
	result := NewBitSet(uint(idx.entryCount))
	
	var fieldData []string
	switch f.Field {
	case "name":
		fieldData = idx.names
	case "id":
		fieldData = idx.ids
	case "summary":
		fieldData = idx.summaries
	case "maintainer":
		fieldData = idx.maintainers
	default:
		return result // empty
	}
	
	for i, text := range fieldData {
		match := false
		switch f.Op {
		case FilterOpEquals:
			match = text == value
		case FilterOpPrefix:
			match = strings.HasPrefix(text, value)
		case FilterOpContains:
			match = strings.Contains(text, value)
		case FilterOpRegex:
			// Regex not implemented for bitset - would need linear scan
			// For now, treat as contains
			match = strings.Contains(text, value)
		}
		if match {
			result.Set(uint(i))
		}
	}
	
	return result
}