package errfmt

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestApplyEdits(t *testing.T) {
	input := []byte("abcde")
	got, edits, err := applyEdits(input, []edit{{3, 5, "123"}, {0, 1, "A"}, {0, 1, "A"}})
	if err != nil || string(got) != "Abc123" || len(edits) != 2 {
		t.Fatalf("apply edits: %q, %v, %v", got, edits, err)
	}
	for _, edits := range [][]edit{
		{{0, 1, "A"}, {0, 1, "B"}},
		{{0, 2, "A"}, {1, 3, "B"}},
		{{-1, 0, "A"}},
		{{3, 6, "B"}},
	} {
		if _, _, err := applyEdits(input, edits); err == nil {
			t.Errorf("accepted invalid edits: %v", edits)
		}
	}
}

func TestSaveRejectsStalePlanBeforeAnyWrite(t *testing.T) {
	dir := t.TempDir()
	original := []byte("original")
	updated := []byte("updated")
	plans := []filePlan{
		{path: filepath.Join(dir, "first.go"), original: original, updated: updated},
		{path: filepath.Join(dir, "second.go"), original: original, updated: updated},
	}

	for i, contents := range [][]byte{original, []byte("externally changed")} {
		if err := os.WriteFile(plans[i].path, contents, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	err := save(plans)
	if err == nil || !strings.Contains(err.Error(), "changed since it was loaded") || !strings.Contains(err.Error(), "second.go") {
		t.Fatalf("save error = %v", err)
	}
	got, err := os.ReadFile(plans[0].path)
	if err != nil || !bytes.Equal(got, original) {
		t.Fatalf("first file changed: %q, %v", got, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 2 {
		t.Fatalf("temporary files left behind: %v, %v", entries, err)
	}
}
