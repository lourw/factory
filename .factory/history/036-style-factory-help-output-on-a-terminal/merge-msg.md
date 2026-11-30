Style the help output when stdout is a terminal: usage headings bold,
command names bold cyan, each command's synopsis (text up to the first
": ") gray, description in the default color, and the more: line gray.

Adds helpLine() in main.go; when styled is false it reproduces the old
"  %-10s %s" format exactly, so plain output stays byte-identical.
TestUsageStyledStripsToPlain asserts tui.Strip(styled) == plain and
that bold cyan appears in the styled render.
