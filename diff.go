package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"unicode"

	"github.com/MichaelHolley/gistsync/internal/gh"
	"github.com/MichaelHolley/gistsync/internal/state"
)

const diffContext = 3

// maxTableCells keeps the comparison table to a few MB.
const maxTableCells = 1 << 20

func runDiff(args []string) error {
	fs := newFlagSet("diff")
	if err := parseFlags(fs, args, "Usage: gistsync diff <name>"); err != nil {
		return err
	}
	name, err := nameArg("diff", fs.Args())
	if err != nil {
		return err
	}

	entry, err := trackedFile("diff", name)
	if err != nil {
		return err
	}

	st, err := state.Load()
	if err != nil {
		return fmt.Errorf("diff: %w", err)
	}
	record, _ := st.Find(name)
	if record.GistID == "" {
		return noGistError("diff", name)
	}

	local, err := os.ReadFile(entry.Path)
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("diff: %s does not exist — run 'gistsync pull %s' to fetch it", entry.Path, name)
	}
	if err != nil {
		return fmt.Errorf("diff: %w", err)
	}
	if err := checkContent(entry.Path, local); err != nil {
		return fmt.Errorf("diff: %w", err)
	}

	if err := gh.Preflight(context.Background()); err != nil {
		return fmt.Errorf("diff: %w", err)
	}

	var gist gh.Gist
	err = spin("Fetching gist…", func(ctx context.Context) (err error) {
		gist, err = gh.GetGist(ctx, record.GistID)
		return err
	})
	if err != nil {
		return fmt.Errorf("diff: %w", err)
	}
	remote, err := gist.Content(name)
	if err != nil {
		return fmt.Errorf("diff: %w", err)
	}
	if err := checkContent(gistURL(gist.ID), remote); err != nil {
		return fmt.Errorf("diff: %w", err)
	}

	body := compareContent(string(local), string(remote), useColor)
	if body == "" {
		fmt.Printf("%s and %s are identical\n", entry.Path, gistURL(gist.ID))
		return nil
	}
	fmt.Printf("--- local: %s\n+++ gist:  %s\n%s", entry.Path, gistURL(gist.ID), body)
	return nil
}

// textLine keeps the terminator apart from the text, so a CRLF/LF mismatch is
// reported once instead of marking every line as changed.
type textLine struct{ text, eol string }

func splitLines(content string) []textLine {
	var lines []textLine
	for raw := range strings.Lines(content) {
		text, eol := raw, ""
		if t, ok := strings.CutSuffix(raw, "\r\n"); ok {
			text, eol = t, "\r\n"
		} else if t, ok := strings.CutSuffix(raw, "\n"); ok {
			text, eol = t, "\n"
		}
		lines = append(lines, textLine{text, eol})
	}
	return lines
}

// compareContent returns the changed lines ("-" local, "+" gist) followed by
// notes on line endings, or an empty string when both sides are byte-identical.
func compareContent(local, gist string, color bool) string {
	if local == gist {
		return ""
	}
	a, b := splitLines(local), splitLines(gist)
	pairs := matchLines(a, b)

	var out strings.Builder
	writeHunks(&out, a, b, pairs, color)
	if out.Len() == 0 {
		out.WriteString("The text of every line is the same.\n")
	}

	aStyle, bStyle := eolStyle(a), eolStyle(b)
	switch {
	case aStyle != "" && bStyle != "" && aStyle != bStyle:
		fmt.Fprintf(&out, "Line endings differ: the local file has %s, the gist has %s.\n", aStyle, bStyle)
	case eolMismatch(a, b, pairs):
		fmt.Fprintf(&out, "Line endings differ: both sides have %s, but on different lines.\n", aStyle)
	}

	aEnds, bEnds := strings.HasSuffix(local, "\n"), strings.HasSuffix(gist, "\n")
	switch {
	case aEnds && !bEnds:
		out.WriteString("Trailing newline differs: only the local file ends with one.\n")
	case bEnds && !aEnds:
		out.WriteString("Trailing newline differs: only the gist ends with one.\n")
	}
	return out.String()
}

// eolStyle is empty when no line has a terminator.
func eolStyle(lines []textLine) string {
	var crlf, lf bool
	for _, l := range lines {
		crlf = crlf || l.eol == "\r\n"
		lf = lf || l.eol == "\n"
	}

	switch {
	case crlf && lf:
		return "a mix of CRLF and LF"
	case crlf:
		return "CRLF"
	case lf:
		return "LF"
	default:
		return ""
	}
}

func eolMismatch(a, b []textLine, pairs []linePair) bool {
	for _, p := range pairs {
		if x, y := a[p.a].eol, b[p.b].eol; x != "" && y != "" && x != y {
			return true
		}
	}
	return false
}

// linePair holds the indexes of one line present on both sides.
type linePair struct{ a, b int }

// matchLines is a patience diff: it pairs the common start and end, anchors on
// lines that occur exactly once per side, and repeats between the anchors. That
// stays fast on large files, where a full comparison table would not. Ranges
// without anchors use such a table if it is small enough, or else stay unpaired.
func matchLines(a, b []textLine) []linePair {
	var pairs []linePair

	var match func(a0, a1, b0, b1 int)
	match = func(a0, a1, b0, b1 int) {
		for a0 < a1 && b0 < b1 && a[a0].text == b[b0].text {
			pairs = append(pairs, linePair{a0, b0})
			a0++
			b0++
		}

		suffix := 0
		for a0 < a1 && b0 < b1 && a[a1-1].text == b[b1-1].text {
			a1--
			b1--
			suffix++
		}

		if anchors := uniqueAnchors(a, b, a0, a1, b0, b1); len(anchors) > 0 {
			for _, p := range anchors {
				match(a0, p.a, b0, p.b)
				a0, b0 = p.a, p.b
			}
			match(a0, a1, b0, b1)
		} else if (a1-a0)*(b1-b0) <= maxTableCells {
			for _, p := range longestCommon(a[a0:a1], b[b0:b1]) {
				pairs = append(pairs, linePair{a0 + p.a, b0 + p.b})
			}
		}

		for i := range suffix {
			pairs = append(pairs, linePair{a1 + i, b1 + i})
		}
	}

	match(0, len(a), 0, len(b))
	return pairs
}

// longestCommon pairs as many equal lines as possible, using a table of
// len(a)*len(b) cells.
func longestCommon(a, b []textLine) []linePair {
	if len(a) == 0 || len(b) == 0 {
		return nil
	}

	// The cell at (i, j) is the most pairs possible between a[i:] and b[j:].
	width := len(b) + 1
	table := make([]int32, (len(a)+1)*width)
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i].text == b[j].text {
				table[i*width+j] = table[(i+1)*width+j+1] + 1
			} else {
				table[i*width+j] = max(table[(i+1)*width+j], table[i*width+j+1])
			}
		}
	}

	var pairs []linePair
	for i, j := 0, 0; i < len(a) && j < len(b); {
		switch {
		case a[i].text == b[j].text:
			pairs = append(pairs, linePair{i, j})
			i++
			j++
		case table[(i+1)*width+j] >= table[i*width+j+1]:
			i++
		default:
			j++
		}
	}
	return pairs
}

// uniqueAnchors returns the longest run of pairs, ascending on both sides,
// among lines that occur exactly once in each range.
func uniqueAnchors(a, b []textLine, a0, a1, b0, b1 int) []linePair {
	if a0 == a1 || b0 == b1 {
		return nil
	}

	type occurrence struct{ inA, inB, posB int }
	seen := make(map[string]*occurrence, a1-a0)
	for _, l := range a[a0:a1] {
		if seen[l.text] == nil {
			seen[l.text] = &occurrence{}
		}
		seen[l.text].inA++
	}
	for i := b0; i < b1; i++ {
		if o := seen[b[i].text]; o != nil {
			o.inB++
			o.posB = i
		}
	}

	var candidates []linePair
	for i := a0; i < a1; i++ {
		if o := seen[a[i].text]; o.inA == 1 && o.inB == 1 {
			candidates = append(candidates, linePair{i, o.posB})
		}
	}

	// tails[k] is the candidate ending the best increasing run of length k+1.
	var tails []int
	previous := make([]int, len(candidates))
	for i, c := range candidates {
		k := sort.Search(len(tails), func(k int) bool { return candidates[tails[k]].b > c.b })
		previous[i] = -1
		if k > 0 {
			previous[i] = tails[k-1]
		}
		if k == len(tails) {
			tails = append(tails, i)
		} else {
			tails[k] = i
		}
	}
	if len(tails) == 0 {
		return nil
	}

	anchors := make([]linePair, len(tails))
	for k, i := len(tails)-1, tails[len(tails)-1]; k >= 0; k, i = k-1, previous[i] {
		anchors[k] = candidates[i]
	}
	return anchors
}

// writeHunks prints unified-diff hunks, and nothing when every line is paired.
func writeHunks(out *strings.Builder, a, b []textLine, pairs []linePair, color bool) {
	// a and b count the lines consumed on each side before this one.
	type row struct {
		mark byte
		text string
		a, b int
	}
	var rows []row
	i, j := 0, 0
	for _, p := range append(pairs[:len(pairs):len(pairs)], linePair{len(a), len(b)}) {
		for ; i < p.a; i++ {
			rows = append(rows, row{'-', a[i].text, i, j})
		}
		for ; j < p.b; j++ {
			rows = append(rows, row{'+', b[j].text, i, j})
		}
		if i < len(a) && j < len(b) {
			rows = append(rows, row{' ', a[i].text, i, j})
			i++
			j++
		}
	}

	for next := 0; next < len(rows); {
		if rows[next].mark == ' ' {
			next++
			continue
		}

		// Changes close enough to share context lines join one hunk.
		start, last := max(0, next-diffContext), next
		for k := next; k < len(rows) && k <= last+2*diffContext+1; k++ {
			if rows[k].mark != ' ' {
				last = k
			}
		}
		end := min(len(rows), last+diffContext+1)
		next = end

		aCount, bCount := 0, 0
		for _, r := range rows[start:end] {
			if r.mark != '+' {
				aCount++
			}
			if r.mark != '-' {
				bCount++
			}
		}
		header := fmt.Sprintf("@@ -%s +%s @@", hunkRange(rows[start].a, aCount), hunkRange(rows[start].b, bCount))
		writeDiffLine(out, header, "\x1b[36m", color)

		for _, r := range rows[start:end] {
			code := ""
			switch r.mark {
			case '-':
				code = "\x1b[31m"
			case '+':
				code = "\x1b[32m"
			}
			writeDiffLine(out, string(r.mark)+visible(r.text), code, color)
		}
	}
}

// hunkRange follows the unified format, where an empty range names the line
// before it.
func hunkRange(before, count int) string {
	if count == 0 {
		return fmt.Sprintf("%d,0", before)
	}
	return fmt.Sprintf("%d,%d", before+1, count)
}

func writeDiffLine(out *strings.Builder, line, code string, color bool) {
	if color && code != "" {
		line = code + line + "\x1b[0m"
	}
	out.WriteString(line + "\n")
}

// visible replaces control characters and byte order marks with printable
// symbols: they would act on the terminal or make a changed line look unchanged.
func visible(text string) string {
	mapped := strings.Map(func(r rune) rune {
		switch {
		case r == '\t':
			return r
		case r < 0x20:
			return '␀' + r
		case r == 0x7f:
			return '␡'
		case unicode.IsControl(r):
			return unicode.ReplacementChar
		default:
			return r
		}
	}, text)
	return strings.ReplaceAll(mapped, "\ufeff", "<BOM>")
}
