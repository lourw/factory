Checking the queue for the factory-feature skill: board health, one item's detail, and stale packets.

```sh
factory board          # health header + features by status, each with its next step (--kind fix for bugs)
factory show 4         # one feature: tasks, worktree, recent events, needs-you note
factory stale          # packets whose referenced code changed since they were written
```
Needs-you items sit in backlog with their worktree kept for inspection. Fix the cause (often a refresh: `factory internal template refresh`), then `factory set <id> --status ready`. Change priority with `factory set <id> -p 1`.
