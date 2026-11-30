package factory

import (
	"fmt"
	"path/filepath"
	"strings"
)

// historyImportFrom loads items and project setup from <root>/.factory/history/ into s.
func historyImportFrom(s *Store, root string) (imported, skipped int, changed []string) {
	imported, skipped, err := historyImportItems(s, root)
	if err != nil {
		die("history import: %v", err)
	}
	changed, err = historyImportProject(s, root)
	if err != nil {
		die("history import: %v", err)
	}
	return imported, skipped, changed
}

func historyImport(s *Store, root string) {
	imported, skipped, changed := historyImportFrom(s, root)
	fmt.Printf("history: imported %d item(s), skipped %d\n", imported, skipped)
	if len(changed) > 0 {
		fmt.Println("history: project " + strings.Join(changed, " "))
	}
}

// historyExport writes merged items (every item if all) and the project
// setup under <s.root>/.factory/history/ and returns the item count.
func historyExport(s *Store, all bool) int {
	items := s.itemsWithStatus([]string{"merged"})
	if all {
		items = s.items("ORDER BY id")
	}
	for _, it := range items {
		if err := historyWriteItem(s, it, s.root); err != nil {
			die("history export: %v", err)
		}
	}
	if err := historyWriteProject(s, s.root); err != nil {
		die("history export: %v", err)
	}
	return len(items)
}

// initImportHistory runs the import for `factory init` when <root>/.factory/history/ exists.
func initImportHistory(s *Store, root string) {
	if dirExists(filepath.Join(root, ".factory", "history")) {
		historyImport(s, root)
	}
}

func cmdHistory(a Args) { historyCmd(cur(), a) }

func historyCmd(s *Store, a Args) {
	switch a.need(0, "export|import") {
	case "export":
		n := historyExport(s, a.Bools["all"])
		fmt.Printf("history: wrote %d item(s) to .factory/history (commit it)\n", n)
	case "import":
		historyImport(s, s.root)
	default:
		die("usage: factory internal history export [--all] | import")
	}
}
