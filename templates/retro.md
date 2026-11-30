Run it when the user asks for a retro, or when `factory board` shows `map stale (N merged since)`.
1. `factory internal retro`: what merged since the map was saved (diff stat, needs-you notes, verify findings, fix rounds, map size).
2. Rewrite only the map sections the digest shows changed; keep what's still true. Save with `factory write map` (120 lines or fewer).
3. Add 1-3 lessons only for friction that recurred (same needs-you reason or finding across items): `factory write lessons --append`.
4. Report what changed in the map and which lessons you added (or that none were needed).
