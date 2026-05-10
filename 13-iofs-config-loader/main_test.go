package main

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

type ConfigLoader struct {
	fsys fs.FS
}

func NewLoader(fsys fs.FS) *ConfigLoader {
	return &ConfigLoader{fsys: fsys}
}
func (l *ConfigLoader) LoadConfigs(root string) (map[string][]byte, error) {
	results := make(map[string][]byte)

	// TODO: Use fs.WalkDir to traverse 'root'
	err := fs.WalkDir(l.fsys, root, func(path string, d fs.DirEntry, err error) error {
		// check if the  error is one of the folloing
		// 1. ErrSkip is returned when fs.WalkDir should skip a directory
		// 2. ErrPermission is returned when fs.WalkDir encounters a permission error
		if err != nil {
			if errors.Is(err, fs.ErrInvalid) || errors.Is(err, fs.ErrPermission) {
				return fs.SkipDir
			}
			return err
		}
		// check if it has the .conf extension
		// this might be worth adding to a worker pool
		if !d.IsDir() && strings.HasSuffix(path, ".conf") {
			// load the file into the results map
			// this might be dangrous here reading the entire file to the map might be super large
			loadedBytes, err := fs.ReadFile(l.fsys, path)
			if err != nil {
				return err
			}
			results[path] = loadedBytes
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return results, nil
}

func TestLoadConfigs(t *testing.T) {
	mockFS := fstest.MapFS{
		"config/db.conf":         {Data: []byte("host=localhost")},
		"config/api.conf":        {Data: []byte("key=secret")},
		"config/README.md":       {Data: []byte("ignore me")},
		"other/nested.conf":      {Data: []byte("nested=true")},
		"config/corrupt.tmp":     {Data: []byte("should be ignored")},
		"../config/corrupt2.tmp": {Data: []byte("should be ignored")},
	}

	loader := NewLoader(mockFS)

	results, err := loader.LoadConfigs("config")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	t.Logf("results: %v", results)

	if len(results) != 2 {
		t.Fatalf("expected 2 config files, got %d", len(results))
	}

	if _, ok := results["config/db.conf"]; !ok {
		t.Error("expected db.conf to be loaded")
	}

	if _, ok := results["config/api.conf"]; !ok {
		t.Error("expected api.conf to be loaded")
	}
	if _, ok := results["config/README.md"]; ok {
		t.Error("README.md should not be loaded")
	}

	if _, ok := results["config/corrupt.tmp"]; ok {
		t.Error("corrupt.tmp should not be loaded")
	}

	if _, ok := results["config/nested.conf"]; ok {
		t.Error("nested.conf outside root should not be loaded")
	}
	if _, ok := results["../config/corrupt2.tmp"]; ok {
		t.Error("corrupt2.tmp outside root should not be loaded")
	}
}
