package engine

import (
	"fmt"
	"sort"
	"strings"
)

func BuildTree(data interface{}, rootName string) string {
	var b strings.Builder
	b.WriteString(rootName)
	b.WriteString("\n")
	buildTreeLines(&b, data, "")
	return b.String()
}

func buildTreeLines(b *strings.Builder, data interface{}, indent string) {
	switch v := data.(type) {
	case map[string]interface{}:
		keys := sortedKeys(v)
		for i, k := range keys {
			isLast := i == len(keys)-1
			connector := "├── "
			childIndent := indent + "│   "
			if isLast {
				connector = "└── "
				childIndent = indent + "    "
			}

			child := v[k]
			label := formatNodeLabel(k, child)
			fmt.Fprintf(b, "%s%s%s\n", indent, connector, label)

			if isExpandable(child) {
				buildTreeLines(b, child, childIndent)
			}
		}
	case []interface{}:
		for i, item := range v {
			isLast := i == len(v)-1
			connector := "├── "
			childIndent := indent + "│   "
			if isLast {
				connector = "└── "
				childIndent = indent + "    "
			}

			label := fmt.Sprintf("[%d]", i)
			if isExpandable(item) {
				label += " {}"
				if _, ok := item.([]interface{}); ok {
					label = fmt.Sprintf("[%d] []", i)
				}
			} else {
				label = fmt.Sprintf("[%d]: %s", i, formatValue(item))
			}

			fmt.Fprintf(b, "%s%s%s\n", indent, connector, label)
			if isExpandable(item) {
				buildTreeLines(b, item, childIndent)
			}
		}
	}
}

func formatNodeLabel(key string, value interface{}) string {
	switch value.(type) {
	case map[string]interface{}:
		return key + " {}"
	case []interface{}:
		return key + " []"
	default:
		return key + ": " + formatValue(value)
	}
}

func formatValue(v interface{}) string {
	if v == nil {
		return "null"
	}
	switch val := v.(type) {
	case string:
		return fmt.Sprintf("%q", val)
	default:
		return fmt.Sprintf("%v", val)
	}
}

func isExpandable(v interface{}) bool {
	switch v.(type) {
	case map[string]interface{}, []interface{}:
		return true
	}
	return false
}

func sortedKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
