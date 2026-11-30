package factory

import (
	"os"
	"strings"
	"testing"
)

func TestReadmeDocumentsHistory(t *testing.T) {
	b, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{".factory/history", "history export", "## History in git"} {
		if !strings.Contains(s, want) {
			t.Errorf("README.md missing %q", want)
		}
	}
}
