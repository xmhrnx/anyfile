package ui

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestFileArgs(t *testing.T) {
	for _, c := range []struct {
		args, want []string
	}{
		{[]string{"a.zip", "--flag", "b.pdf"}, []string{"a.zip", "b.pdf"}},
		{[]string{"-Embedding"}, nil},
		{[]string{"/Embedding"}, nil},
		{[]string{"/embedding", "a.zip"}, []string{"a.zip"}},
		{[]string{"--giode-action=inspect", "a.zip", "b.pdf"}, nil},
	} {
		if got := fileArgs(c.args); !reflect.DeepEqual(got, c.want) {
			t.Errorf("fileArgs(%q) = %q, want %q", c.args, got, c.want)
		}
	}
}

func TestSamePathRespectsFilesystemCase(t *testing.T) {
	dir := t.TempDir()
	lower := filepath.Join(dir, "name")
	upper := filepath.Join(dir, "NAME")
	if err := os.WriteFile(lower, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if !samePath(lower, lower) {
		t.Fatal("same path should reuse the tab")
	}
	if _, err := os.Stat(upper); err == nil {
		if !samePath(lower, upper) {
			t.Fatal("case alias should reuse the tab")
		}
		return
	}
	if err := os.WriteFile(upper, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if samePath(lower, upper) {
		t.Fatal("distinct files need separate tabs")
	}
}
