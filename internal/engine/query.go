package engine

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type Segment struct {
	Key   string
	Index int
}

func ParsePath(path string) ([]Segment, error) {
	if path == "" {
		return nil, nil
	}

	var segments []Segment
	for _, part := range splitOnDots(path) {
		segs, err := parsePart(part)
		if err != nil {
			return nil, err
		}
		segments = append(segments, segs...)
	}
	return segments, nil
}

func splitOnDots(path string) []string {
	var parts []string
	var buf strings.Builder
	depth := 0

	for i := 0; i < len(path); i++ {
		switch path[i] {
		case '[':
			depth++
			buf.WriteByte(path[i])
		case ']':
			depth--
			buf.WriteByte(path[i])
		case '.':
			if depth == 0 && buf.Len() > 0 {
				parts = append(parts, buf.String())
				buf.Reset()
			} else if depth > 0 {
				buf.WriteByte(path[i])
			}
		default:
			buf.WriteByte(path[i])
		}
	}
	if buf.Len() > 0 {
		parts = append(parts, buf.String())
	}
	return parts
}

func parsePart(part string) ([]Segment, error) {
	bracketIdx := strings.Index(part, "[")
	if bracketIdx == -1 {
		return []Segment{{Key: part, Index: -1}}, nil
	}

	var segments []Segment
	if key := part[:bracketIdx]; key != "" {
		segments = append(segments, Segment{Key: key, Index: -1})
	}

	rest := part[bracketIdx:]
	for rest != "" {
		if rest[0] != '[' {
			return nil, fmt.Errorf("unexpected character in path: %s", rest)
		}
		end := strings.Index(rest, "]")
		if end == -1 {
			return nil, fmt.Errorf("unclosed bracket in path")
		}
		idx, err := strconv.Atoi(rest[1:end])
		if err != nil {
			return nil, fmt.Errorf("invalid array index: %s", rest[1:end])
		}
		segments = append(segments, Segment{Index: idx})
		rest = rest[end+1:]
	}
	return segments, nil
}

func ResolvePath(data interface{}, path string) (interface{}, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return data, nil
	}

	segments, err := ParsePath(path)
	if err != nil {
		return nil, err
	}

	return walkSegments(data, segments)
}

func walkSegments(data interface{}, segments []Segment) (interface{}, error) {
	current := data
	trail := ""

	for _, seg := range segments {
		if seg.Key != "" {
			obj, ok := current.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("'%s' is not an object, cannot access '%s'", trail, seg.Key)
			}
			val, exists := obj[seg.Key]
			if !exists {
				return nil, fmt.Errorf("field '%s' not found at '%s'", seg.Key, trail)
			}
			current = val
			trail = appendTrail(trail, seg.Key)
		}

		if seg.Index >= 0 {
			arr, ok := current.([]interface{})
			if !ok {
				return nil, fmt.Errorf("'%s' is not an array, cannot index [%d]", trail, seg.Index)
			}
			if seg.Index >= len(arr) {
				return nil, fmt.Errorf("index %d out of bounds (length %d) at '%s'", seg.Index, len(arr), trail)
			}
			current = arr[seg.Index]
			trail += fmt.Sprintf("[%d]", seg.Index)
		}
	}

	return current, nil
}

func appendTrail(trail, key string) string {
	if trail == "" {
		return key
	}
	return trail + "." + key
}

func PrettyFormat(value interface{}) string {
	b, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Sprintf("%v", value)
	}
	return string(b)
}
