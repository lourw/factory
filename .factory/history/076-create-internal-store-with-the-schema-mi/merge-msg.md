Extract the SQLite layer from internal/factory into a new internal/store
package: Open with migrations, Item/Task types, and exported Item/Items/
ItemsWithStatus/Task/Tasks/SetStatus/Event/GetDoc/PutDoc/Meta/SetMeta/Exec.

factory.Store now embeds *store.Store with Item/Task aliases and one-line
delegating Err methods, keeping all existing factory tests untouched. A new
layering test keeps internal/store free of gitx, tui, os/exec and os.Exit so
the storage layer stays dependency-light for future frontends.
