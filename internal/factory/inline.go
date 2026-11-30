package factory

import (
	"fmt"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Inlining packet "Read first" code into build briefs, so builders don't spend turns reading.

const symbolBlockMax = 60 // lines for a non-brace (indentation) block

var symIdentRe = regexp.MustCompile(`^[A-Za-z_]\w*$`)

// descIdentRe matches the identifier named first in a ref description: past
// any colon/dash spacing, an optional backtick, then the identifier.
var descIdentRe = regexp.MustCompile("^[-:\\s—–]*`?([A-Za-z_][\\w.]*)")

// headLines returns path's lines at dir's HEAD, or nil.
func headLines(dir, path string) []string {
	out, err := exec.Command("git", "-C", dir, "show", "HEAD:"+path).Output()
	if err != nil {
		return nil
	}
	return strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
}

// resolveRef turns a packet ref into a 1-based line range at dir's HEAD.
// path:A-B as is; path (symbol) → its definition block; bare path → not ok.
func resolveRef(dir string, r packetRef) (start, end int, ok bool) {
	lines := headLines(dir, r.Path)
	if lines == nil {
		return 0, 0, false
	}
	if r.Start > 0 {
		end = min(max(r.End, r.Start), len(lines))
		return r.Start, end, r.Start <= end
	}
	if r.Symbol == "" {
		return 0, 0, false
	}
	sym := r.Symbol[strings.LastIndexAny(r.Symbol, ".:")+1:]
	if !symIdentRe.MatchString(sym) {
		return 0, 0, false
	}
	pat := fmt.Sprintf(`(func|type|def|class|function) %[1]s|func \([^)]*\) %[1]s|%[1]s =`, sym)
	out, good := gitRun(dir, "grep", "-n", "-w", "-E", pat, "HEAD", "--", r.Path)
	if !good || out == "" {
		return 0, 0, false
	}
	// HEAD:path:N:text
	f := strings.SplitN(strings.SplitN(out, "\n", 2)[0], ":", 4)
	if len(f) < 4 {
		return 0, 0, false
	}
	start, err := strconv.Atoi(f[2])
	if err != nil || start < 1 || start > len(lines) {
		return 0, 0, false
	}
	return start, blockEnd(lines, start), true
}

// blockEnd finds the last line of the block defined at 1-based line start.
func blockEnd(lines []string, start int) int {
	def := strings.TrimRight(lines[start-1], " \t")
	if strings.HasSuffix(def, "{") || strings.HasSuffix(def, "(") {
		for i := start; i < len(lines); i++ {
			if strings.HasPrefix(lines[i], "}") || strings.HasPrefix(lines[i], ")") {
				return i + 1
			}
		}
		return min(start+symbolBlockMax-1, len(lines))
	}
	ind := indentOf(def)
	end := start
	for i := start; i < len(lines) && i < start+symbolBlockMax-1; i++ {
		if strings.TrimSpace(lines[i]) == "" {
			continue
		}
		if indentOf(lines[i]) <= ind {
			break
		}
		end = i + 1
	}
	return end
}

func indentOf(s string) int { return len(s) - len(strings.TrimLeft(s, " \t")) }

// remapRef moves a line-ranged ref written at base to dir's HEAD.
// overlap is true when an edit since base touched the range (r is then unchanged).
func remapRef(dir, base string, r packetRef) (packetRef, bool) {
	if r.Start == 0 || base == "" || blobAt(dir, base, r.Path) == "" {
		return r, false
	}
	diff, _ := gitRun(dir, "diff", "-U0", base, "HEAD", "--", r.Path)
	ns, ne, overlap := remapRange(r.Start, r.End, parseHunks(diff))
	if overlap {
		return r, true
	}
	r.Start, r.End = ns, ne
	return r, false
}

// descIdent returns the identifier named first in the description of raw (the
// text after raw on its packet line), e.g. "`run.go:260-292`: launch (...)"
// names "launch". "" when the description doesn't start with an identifier.
func descIdent(packet, raw string) string {
	for _, line := range strings.Split(packet, "\n") {
		i := strings.Index(line, raw)
		if i < 0 {
			continue
		}
		m := descIdentRe.FindStringSubmatch(line[i+len(raw):])
		if m == nil {
			return ""
		}
		return m[1]
	}
	return ""
}

// windowHas reports whether lines[s-1:e] contains name's last segment as a word.
func windowHas(lines []string, s, e int, name string) bool {
	if s < 1 || s > len(lines) {
		return false
	}
	name = name[strings.LastIndexAny(name, ".:")+1:]
	re, err := regexp.Compile(`\b` + regexp.QuoteMeta(name) + `\b`)
	if err != nil {
		return false
	}
	return re.MatchString(strings.Join(lines[s-1:min(e, len(lines))], "\n"))
}

// codeSection inlines the packet's resolvable Read-first refs, up to budget lines total.
// bases maps a ref's Raw to the commit its packet was written against; line-ranged
// refs are remapped through base..HEAD before inlining (nil means no remap).
// A ref whose range was edited, or whose window lacks the identifier named first
// in its description, inlines that identifier's definition instead; if that can't
// be found and the range was edited, the ref is listed as "(not inlined: moved)".
// Refs that don't fit are listed as "(not inlined)". "" when nothing resolves.
func codeSection(dir, packet string, bases map[string]string, budget int) string {
	if !dirExists(dir) {
		return ""
	}
	// Collect resolved ranges per path (first-seen path order), merging
	// overlapping or adjacent ranges so each line is inlined at most once.
	var paths []string
	ranges := map[string][][2]int{}
	var moved []string
	for _, r := range parseRefs(packet) {
		r, overlap := remapRef(dir, bases[r.Raw], r)
		s, e, ok := resolveRef(dir, r)
		// Re-anchor edited or description-mismatched line refs to the
		// identifier their description names first.
		ident := descIdent(packet, r.Raw)
		has := ok && ident != "" && windowHas(headLines(dir, r.Path), s, e, ident)
		if r.Start > 0 && (overlap || (ident != "" && !has)) {
			ns, ne, ok2 := 0, 0, false
			if ident != "" {
				ns, ne, ok2 = resolveRef(dir, packetRef{Path: r.Path, Symbol: ident})
			}
			if ok2 {
				s, e, ok = ns, ne, true
			} else if overlap {
				moved = append(moved, "- "+r.Raw+" (not inlined: moved)")
				continue
			}
		}
		if !ok {
			continue
		}
		if _, seen := ranges[r.Path]; !seen {
			paths = append(paths, r.Path)
		}
		ranges[r.Path] = append(ranges[r.Path], [2]int{s, e})
	}
	var out, skipped []string
	left := budget
	for _, p := range paths {
		rs := ranges[p]
		sort.Slice(rs, func(i, j int) bool { return rs[i][0] < rs[j][0] })
		merged := rs[:1]
		for _, r := range rs[1:] {
			if last := &merged[len(merged)-1]; r[0] <= last[1]+1 {
				last[1] = max(last[1], r[1])
			} else {
				merged = append(merged, r)
			}
		}
		for _, r := range merged {
			s, e := r[0], r[1]
			ref := fmt.Sprintf("%s:%d-%d", p, s, e)
			if n := e - s + 1; n <= left {
				left -= n
				body := strings.Join(headLines(dir, p)[s-1:e], "\n")
				out = append(out, fmt.Sprintf("`%s`\n```\n%s\n```", ref, body))
			} else {
				skipped = append(skipped, "- "+ref+" (not inlined)")
			}
		}
	}
	if len(moved) > 0 {
		skipped = append(skipped, moved...)
	}
	if len(skipped) > 0 {
		out = append(out, strings.Join(skipped, "\n"))
	}
	return strings.Join(out, "\n\n")
}

// collapseHunks drops hunks whose +/- lines already appeared in an earlier file:
// the first occurrence stays, followed by a "# same change in: <paths>" line.
// The result has one entry per input chunk ("" when a file collapses entirely)
// so callers keep chunks aligned with their numstat rows.
func collapseHunks(chunks []string) []string {
	type ref = [2]int
	parsed := make([]struct {
		head  string
		hunks []string
	}, len(chunks))
	paths := make([]string, len(chunks))
	first := map[string]ref{}
	also := map[ref][]string{}
	for ci, c := range chunks {
		head, rest, withHunks := strings.Cut(c, "\n@@ ")
		if !withHunks {
			continue // binary or rename chunk: no hunks to key on
		}
		label := strings.Fields(strings.SplitN(head, "\n", 2)[0])
		paths[ci] = strings.TrimPrefix(label[len(label)-1], "b/")
		for _, h := range strings.Split(rest, "\n@@ ") {
			parsed[ci].hunks = append(parsed[ci].hunks, "@@ "+h) // split ate the prefix
		}
		parsed[ci].head = head
		for hi, h := range parsed[ci].hunks {
			var key []string
			for _, line := range strings.Split(h, "\n")[1:] {
				if strings.HasPrefix(line, "+") || strings.HasPrefix(line, "-") {
					key = append(key, line)
				}
			}
			k := strings.Join(key, "\n")
			if k == "" {
				continue
			}
			if r, seen := first[k]; seen && r[0] != ci {
				also[r] = append(also[r], paths[ci])
				parsed[ci].hunks[hi] = "" // dropped; the first copy carries the note
				continue
			}
			first[k] = ref{ci, hi}
		}
	}
	out := make([]string, len(chunks))
	for ci, c := range chunks {
		if parsed[ci].head == "" {
			out[ci] = c
			continue
		}
		var kept []string
		for hi, h := range parsed[ci].hunks {
			if h == "" {
				continue
			}
			if more := also[ref{ci, hi}]; len(more) > 0 {
				h += "\n# same change in: " + strings.Join(more, ", ")
			}
			kept = append(kept, h)
		}
		if len(kept) == 0 {
			continue // whole file collapsed: diffSection skips "" chunks
		}
		out[ci] = parsed[ci].head + "\n" + strings.Join(kept, "\n")
	}
	return out
}

// diffSection inlines the commit's patch, whole files in diff order, up to budget lines;
// files that don't fit are listed with their numstat counts.
func diffSection(dir, sha string, budget int) string {
	if !dirExists(dir) {
		return ""
	}
	patch, err := gitOut(dir, "show", "--format=", "--patch", sha)
	if err != nil || patch == "" {
		return ""
	}
	stat, _ := gitOut(dir, "show", "--format=", "--numstat", sha)
	stats := strings.Split(stat, "\n")
	var chunks []string
	for _, part := range strings.Split("\n"+patch, "\ndiff --git ")[1:] {
		chunks = append(chunks, "diff --git "+strings.TrimRight(part, "\n"))
	}
	chunks = collapseHunks(chunks)
	var in, skipped []string
	left := budget
	for i, c := range chunks {
		if c == "" {
			continue // collapsed into an earlier file's hunk
		}
		if n := strings.Count(c, "\n") + 1; n <= left {
			left -= n
			in = append(in, c)
			continue
		}
		label := strings.Fields(strings.SplitN(c, "\n", 2)[0])
		path := strings.TrimPrefix(label[len(label)-1], "b/")
		counts := "?/?"
		if i < len(stats) {
			if f := strings.SplitN(stats[i], "\t", 3); len(f) == 3 {
				path, counts = f[2], f[0]+"/-"+f[1]
			}
		}
		skipped = append(skipped, fmt.Sprintf("- %s (+%s, not inlined)", path, counts))
	}
	var out []string
	if len(in) > 0 {
		out = append(out, "```diff\n"+strings.Join(in, "\n")+"\n```")
	}
	if len(skipped) > 0 {
		out = append(out, strings.Join(skipped, "\n"))
	}
	return strings.Join(out, "\n\n")
}
