package notebook

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui/editor"
	"yohaku/internal/mathnote"
)

// MathLineVariable returns an existing assignment or the next unused xN in
// this block. Lines outside Math and blank/comment lines cannot be bound.
func (n *Note) MathLineVariable(line int) (name string, assigned bool) {
	name, start, end := n.mathVariableEdit(line)
	return name, end > start
}

func (n *Note) mathVariableEdit(line int) (name string, start, end int) {
	if n.Rich != nil {
		return "", 0, 0
	}
	s := n.State.Buffer.Snapshot()
	if line < 0 || line >= s.LineCount() {
		return "", 0, 0
	}
	at := s.LineStart(line)
	blocks, _ := Blocks(s.String())
	for _, b := range blocks {
		if b.Language != "Math" || at < b.Body || at >= b.End {
			continue
		}
		text := s.Line(line)
		if name, start, end := mathnote.LineVariableSpan(text); name != "" {
			return name, at + start, at + end
		}
		used := map[string]bool{}
		for _, row := range strings.Split(s.Slice(b.Body, b.End), "\n") {
			used[mathnote.LineVariable(row)] = true
		}
		from, ok := mathnote.FormulaStart(text, used)
		if !ok {
			return "", 0, 0
		}
		for i := 1; ; i++ {
			name := fmt.Sprintf("x%d", i)
			if !used[name] {
				return name, at + from, at + from
			}
		}
	}
	return "", 0, 0
}

// ToggleMathLineVariable is an ordinary, undoable text edit. No offset-based
// metadata can drift away from a line on insertion, deletion or restart.
func (n *Note) ToggleMathLineVariable(line int) {
	name, start, end := n.mathVariableEdit(line)
	if name == "" {
		return
	}
	n.State.Select(start, end)
	if end > start {
		n.State.Run(editor.Backspace)
	} else {
		n.State.Insert(name + " = ")
	}
}
