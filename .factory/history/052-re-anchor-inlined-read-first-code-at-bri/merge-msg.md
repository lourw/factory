Re-anchor line-ranged Read-first refs in the brief Code section at brief
time: refs written against a packet's base commit are remapped through
base..HEAD so later insertions no longer inline stale code. Refs whose
range was edited, or whose window lacks the identifier named first in
their description, re-anchor to that identifier's definition, falling
back to "(not inlined: moved)". Claude budget now prescribes ~100-line
windows, whole files only under ~200 lines.
