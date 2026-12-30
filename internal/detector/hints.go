package detector

import (
	"regexp/syntax"
	"strings"
)

// Keep the folded copy local to a scan. Text-only Japanese fields don't need
// it, and all case-insensitive fields can share it when it is needed.
type scanInput struct {
	raw   string
	text  string
	lower string
}

func (in *scanInput) lowercase() string {
	if in.lower == "" {
		in.lower = strings.ToLower(in.text)
	}
	return in.lower
}

// Derive cheap substring checks once from the field patterns. A match must
// contain at least one hint. An empty set disables the filter, so a new
// alternative without a required literal cannot silently lose matches.
type hints struct {
	words []string
	fold  bool
}

func exactHints(pattern string) hints {
	re, err := syntax.Parse(pattern, syntax.Perl)
	if err != nil {
		panic(err)
	}
	return hints{words: requiredLiterals(re)}
}

func foldedHints(pattern string) hints {
	h := exactHints(pattern)
	for i, word := range h.words {
		h.words[i] = strings.ToLower(word)
		if h.words[i] != strings.ToUpper(word) {
			h.fold = true
		}
	}
	return h
}

func requiredLiterals(re *syntax.Regexp) []string {
	switch re.Op {
	case syntax.OpLiteral:
		return []string{string(re.Rune)}
	case syntax.OpConcat:
		// Prefer a shared literal (e.g. 県) to a list of alternatives.
		for _, part := range re.Sub {
			if part.Op == syntax.OpLiteral {
				return requiredLiterals(part)
			}
		}
		for _, part := range re.Sub {
			if words := requiredLiterals(part); len(words) > 0 {
				return words
			}
		}
	case syntax.OpAlternate:
		var words []string
		for _, branch := range re.Sub {
			part := requiredLiterals(branch)
			if len(part) == 0 {
				return nil
			}
			words = append(words, part...)
		}
		return words
	}
	return nil
}

func (h hints) matches(in *scanInput) bool {
	text := in.text
	if h.fold {
		text = in.lowercase()
	}
	return len(h.words) == 0 || containsOne(text, h.words...)
}
