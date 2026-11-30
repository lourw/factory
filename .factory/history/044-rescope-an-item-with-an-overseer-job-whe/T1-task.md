## Goal
A self-contained brief for a new overseer job that turns a stuck item into a fresh, smaller plan.

## Read first (only these; use the line ranges)
- `internal/factory/cmd_doc.go:465-493`: `briefPlan` (structure, task lines, commands block to copy)
- `internal/factory/cmd_doc.go:505-539`: `briefJudge` (diffstat against factory via `gitRun(s.root, "diff", "--stat=120", integrationBranch+"..."+branchName(it))`)
- `internal/factory/cmd_doc.go:613-645`: `cmdBrief` switch (add a `rescope` case; update both kind lists in the `need` hint and the `default` die message)
- `internal/factory/brief_test.go:78-88`: `TestBriefGroom` test pattern
- `agents/factory-overseer.md:33-40`: Jobs list

## Do
1. Add `func briefRescope(s *Store, it Item) string` to cmd_doc.go. Sections via `joinParts`:
   - `# Rescope brief: <fid> <kindScope>: <title>`, `Budget: ` line, `worktreeLine(s, it)`
   - `acBlock(s, it, "")`
   - `Tasks`: one line per task: `- T<n> <title> | covers | deps | <status> | fix rounds: <fixes> | <note>`
   - for each task with status `blocked`: `optSection("T<n> packet", getDoc task)` and `optSection("T<n> last findings", getDoc verify)`
   - `optSection("Diffstat vs factory", stat)` (truncate like briefJudge)
   - `optSection("Code map", ...)`, `optSection("Project lessons", ...)` as briefPlan does
   - `## Your job`: the blocked task(s) failed repeatedly. Read the findings and the code they touch, decide why, then replace the remaining work with tasks small enough to pass: split the task into smaller ones, or add a preparatory refactor task the original depends on, or rewrite its packet if it was just wrong. Every AC must stay covered. Keep verified tasks as they are.
   - `## Commands`: `factory task-add <id> "<title>" --covers ACn [--deps Tn] --body <<'EOF'` (packet on stdin), `factory write task <id> T<n>`, `factory internal task-set <id> T<n> --status dropped` (task replaced), `factory internal task-set <id> T<n> --status todo --note ''` (task kept with a new packet), `factory cat plan <id>`. Rule: when you're done, no task may still be `blocked`.
   - `## Return (end your reply with exactly)\nDECISION: rescoped | needs-human\nREASON: <one line>`, plus: "needs-human only when the spec itself is wrong or ambiguous."
2. `cmdBrief`: `case "rescope": fmt.Println(briefRescope(s, it))`; add `rescope` to the kind lists.
3. `agents/factory-overseer.md`: add `rescope` to the brief list in the "Jobs" intro line and one bullet: `- **rescope**: a task kept failing; replan the remaining work into smaller tasks (or a refactor first) so it can pass. Follow the brief.` Don't change the other bullets.

## Verify
- Add `TestBriefRescope` in `internal/factory/brief_test.go`: item with spec `**AC1**: x`, T1 verified, T2 blocked with fixes=2 and a verify doc `- [blocking] boom`, packet for T2. Assert the output contains `Rescope brief`, `**AC1**: x`, `fix rounds: 2`, `boom`, `--status dropped`, `DECISION: rescoped | needs-human`. Don't depend on git (stat can be empty: `optSection` drops it).
- `factory gate`.

## Constraints
- ~70 lines. Don't touch run.go.
