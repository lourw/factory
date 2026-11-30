When a rebase of factory onto main conflicts and the overseer can't
resolve it, record a "factory conflicts with main: <files>" note in
meta instead of pausing merges. The run keeps merging into factory;
further rebase attempts are skipped until a successful sync clears
the note. The note surfaces in the run summary and board header, and
landFactory refuses to land while it is set and main is still ahead,
clearing the note when it no longer applies.
