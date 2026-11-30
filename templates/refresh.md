When other features merge, the code a packet points at can move or change.
```sh
factory stale                  # lists stale refs for todo tasks; pure line shifts are auto-fixed
factory brief refresh 4 T2     # the packet plus the relevant diff hunks for each broken ref
factory write task 4 T2 <<'EOF'
...                            # rewritten packet: same scope and intent, updated refs
EOF
```
Keep the task's scope identical; only update refs, line ranges, and instructions that the code change invalidated. During full plan, run `factory stale` first if the feature builds on recently merged work.
