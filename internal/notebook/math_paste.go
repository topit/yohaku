package notebook

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"
	"yohaku/internal/mathnote"
)

func (n *Note) transformPaste(edits []editor.Edit) {
	s := n.State.Buffer.Snapshot()
	for _, b := range n.blocksAt(s) {
		if b.Language != "Math" {
			continue
		}
		var targets []*editor.Edit
		for i := range edits {
			e := &edits[i]
			if e.Start >= b.Body && e.End <= b.End && strings.Contains(e.Text, "=") {
				targets = append(targets, e)
			}
		}
		if len(targets) == 0 {
			continue
		}
		// All carets in this block share names. Exclude replaced selections,
		// keeping the two sides on separate lines until paste joins them.
		used := make(map[string]bool)
		reserve := func(text string) {
			for line := range strings.SplitSeq(text, "\n") {
				if name := mathnote.LineVariable(line); name != "" {
					used[name] = true
				}
			}
		}
		start := b.Body
		for _, e := range targets {
			reserve(s.Slice(start, e.Start))
			start = e.End
		}
		reserve(s.Slice(start, b.End))
		for _, e := range targets {
			prefix := s.Slice(s.LineStart(s.LineOf(e.Start)), e.Start)
			e.Text = mathnote.RenamePaste(e.Text, prefix, used)
		}
	}
}
