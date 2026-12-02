Teach `factory test` an optional `--run <name>` flag backed by a new
`{run}` placeholder in test_focused, so a single named test runs without
hand-rolling the focused command. `{run}` expands to the shell-quoted
name, or '' when --run is omitted, keeping whole-file behaviour intact;
passing --run without a placeholder dies with a config hint instead of
silently ignoring the name. The verify brief's Verification section and
templates/init.md advertise the placeholder.
