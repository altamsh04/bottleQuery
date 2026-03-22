package completer

import (
	"fmt"
	"sort"
	"strings"

	"github.com/altamsh04/bottleQuery/internal/engine"
)

type Completer struct {
	prefix string
	index  *engine.KeyIndex
}

func New(prefix string, index *engine.KeyIndex) *Completer {
	return &Completer{prefix: prefix, index: index}
}

func (c *Completer) Complete(input string) []string {
	input = strings.TrimSpace(input)
	if input == "" {
		return []string{c.prefix}
	}

	if !strings.HasPrefix(input, c.prefix) {
		if strings.HasPrefix(c.prefix, input) {
			return []string{c.prefix}
		}
		return nil
	}

	if input == c.prefix {
		return []string{c.prefix + "."}
	}

	rest := input[len(c.prefix):]

	if strings.HasPrefix(rest, "[") {
		return c.arrayCompletions("", c.prefix, rest)
	}
	if !strings.HasPrefix(rest, ".") {
		return nil
	}

	keyPath := rest[1:]
	prefix, partial := splitAtLastDot(keyPath)

	if bracketIdx := strings.Index(partial, "["); bracketIdx != -1 {
		key := partial[:bracketIdx]
		fullPath := joinPath(prefix, key)
		return c.arrayCompletions(fullPath, c.prefix+"."+fullPath, partial[bracketIdx:])
	}

	children, ok := c.index.ChildKeys(prefix)
	if !ok {
		return nil
	}

	var matches []string
	for _, child := range children {
		if strings.HasPrefix(strings.ToLower(child), strings.ToLower(partial)) {
			fullKey := joinPath(prefix, child)
			matches = append(matches, c.prefix+"."+fullKey)
		}
	}
	sort.Strings(matches)
	return matches
}

func (c *Completer) arrayCompletions(keyPath, displayPrefix, bracketPart string) []string {
	arrLen, ok := c.index.ArrayLen(keyPath)
	if !ok {
		return nil
	}

	limit := min(arrLen, 20)
	var matches []string
	for i := 0; i < limit; i++ {
		token := fmt.Sprintf("[%d]", i)
		if strings.HasPrefix(token, bracketPart) {
			matches = append(matches, displayPrefix+token)
		}
	}
	return matches
}

func splitAtLastDot(s string) (prefix, partial string) {
	lastDot := -1
	depth := 0
	for i, ch := range s {
		switch ch {
		case '[':
			depth++
		case ']':
			depth--
		case '.':
			if depth == 0 {
				lastDot = i
			}
		}
	}
	if lastDot == -1 {
		return "", s
	}
	return s[:lastDot], s[lastDot+1:]
}

func joinPath(prefix, key string) string {
	if prefix == "" {
		return key
	}
	return prefix + "." + key
}
