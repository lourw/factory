Show why a ready item with unmet requirements has not started. nextFor now
returns "waits on 004, 006 (starts automatically once they merge)", or
"blocked: requires parked 004" when a requirement is parked or dropped;
`factory show` prints a "requires: 004 merged, 006 ready" line, and the run
summary lists waiting items before the remaining: counts. The queue's
dependency state is then visible without digging through the board.
