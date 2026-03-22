package engine

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type KeyIndex struct {
	Children map[string][]string
	Arrays   map[string]int
}

func NewKeyIndex() *KeyIndex {
	return &KeyIndex{
		Children: make(map[string][]string),
		Arrays:   make(map[string]int),
	}
}

func LoadJSON(path string) (interface{}, *KeyIndex, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot open file: %w", err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, nil, fmt.Errorf("cannot stat file: %w", err)
	}
	if info.Size() == 0 {
		return nil, nil, fmt.Errorf("file is empty")
	}

	var data interface{}
	decoder := json.NewDecoder(f)
	decoder.UseNumber()
	if err := decoder.Decode(&data); err != nil {
		return nil, nil, fmt.Errorf("invalid JSON: %w", err)
	}

	index := NewKeyIndex()
	index.build(data, "")

	return data, index, nil
}

func (idx *KeyIndex) build(data interface{}, prefix string) {
	switch v := data.(type) {
	case map[string]interface{}:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		idx.Children[prefix] = keys
		for k, val := range v {
			child := k
			if prefix != "" {
				child = prefix + "." + k
			}
			idx.build(val, child)
		}
	case []interface{}:
		idx.Arrays[prefix] = len(v)
		for i, val := range v {
			idx.build(val, fmt.Sprintf("%s[%d]", prefix, i))
		}
	}
}

func (idx *KeyIndex) HasChildren(path string) bool {
	_, ok := idx.Children[path]
	return ok
}

func (idx *KeyIndex) ChildKeys(path string) ([]string, bool) {
	keys, ok := idx.Children[path]
	return keys, ok
}

func (idx *KeyIndex) ArrayLen(path string) (int, bool) {
	n, ok := idx.Arrays[path]
	return n, ok
}

func ScanJSONFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
			files = append(files, e.Name())
		}
	}
	return files, nil
}

func CollectionName(path string) string {
	base := filepath.Base(path)
	return strings.TrimSuffix(base, filepath.Ext(base))
}
