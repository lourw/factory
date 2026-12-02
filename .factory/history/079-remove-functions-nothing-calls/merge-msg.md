Delete 10 unreachable functions left behind by earlier refactors:
cmdGC, the removeAgentSession and writeRegistry must-wrappers,
itemLine, the gitPathExists delegate, the factory-store copies of
scanItem/scanner/itemCols/inClause (superseded by internal/store),
and Store.Root. Pure deletions across 6 files; no callers existed
and the gate passes.
