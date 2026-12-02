package desktop_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"yohaku/internal/desktop"
	"yohaku/internal/notebook"
)

func TestToggleLineCommentShortcut(t *testing.T) {
	for _, tc := range []struct {
		name, language, before, after string
		start, end                    int // offsets relative to the block body
	}{
		{"single indented line", "Go", "\t变量 := 1\nnext()", "\t// 变量 := 1\nnext()", 7, 7},
		{"reverse selection stops at next line", "Python", "  one()\n\n    two()\nthree()", "  # one()\n\n  #   two()\nthree()", len("  one()\n\n    two()\n"), 4},
		{"mixed selection", "Lua", "-- previous\ncall()", "-- -- previous\n-- call()", 0, len("-- previous\ncall()")},
		{"extra language", "Mermaid", "graph TD", "%% graph TD", 0, 0},
		{"plain text", "Plain Text", "text", "text", 0, 0},
		{"block comments only", "CSS", "a { color: red }", "a { color: red }", 0, 0},
		{"standard JSON", "JSON", `{"id":1}`, `{"id":1}`, 0, 0},
		{"cross block selection", "Go", "go()\n" + notebook.Header("Plain Text") + "text\n" + notebook.Header("Python") + "py()", "// go()\n" + notebook.Header("Plain Text") + "text\n" + notebook.Header("Python") + "# py()", 0, len("go()\n" + notebook.Header("Plain Text") + "text\n" + notebook.Header("Python") + "py()")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			header := notebook.Header(tc.language)
			n, err := notebook.NewNote("Comment test", header+tc.before)
			if err != nil {
				t.Fatal(err)
			}
			a := desktop.New(&notebook.Book{Open: []*notebook.Note{n}}, notebook.Store{Dir: t.TempDir()})
			defer a.Close()
			tt := ui.NewTester(a.View, 800, 600)
			selection := editor.Selection{Anchor: len(header) + tc.start, Head: len(header) + tc.end}
			n.State.SetSelections(selection)
			check := func(want string) {
				t.Helper()
				if got := n.State.Buffer.String(); got != header+want {
					t.Fatalf("got %q, want %q", got, header+want)
				}
			}
			tt.Key(ui.Cmd, ui.KeySlash)
			check(tc.after)
			if tc.before == tc.after {
				if n.State.Buffer.CanUndo() || n.State.Selection() != selection {
					t.Fatal("unsupported language changed history or selection")
				}
				return
			}
			tt.Key(ui.Cmd, ui.KeySlash)
			check(tc.before)
			tt.Command("undo")
			check(tc.after)
			tt.Command("undo")
			check(tc.before)
			if got := n.State.Selection(); got != selection {
				t.Fatalf("undo restored selection %+v, want %+v", got, selection)
			}
			tt.Command("redo")
			check(tc.after)
		})
	}
}

func TestStartLineCommentOnBlankLine(t *testing.T) {
	for _, tc := range []struct {
		language, indent, prefix, next string
		column                         int
	}{
		{"Go", "", "// ", "", 0},
		{"Python", " \t  ", "# ", "\n" + notebook.Header("Go") + "next()", 1},
		{"Plain Text", "  ", "", "", 0},
		{"CSS", "", "", "", 0},
	} {
		t.Run(tc.language, func(t *testing.T) {
			header := notebook.Header(tc.language)
			n, err := notebook.NewNote("Blank line comment", header+tc.indent+tc.next)
			if err != nil {
				t.Fatal(err)
			}
			a := desktop.New(&notebook.Book{Open: []*notebook.Note{n}}, notebook.Store{Dir: t.TempDir()})
			defer a.Close()
			tt := ui.NewTester(a.View, 800, 600)
			at := len(header) + tc.column
			n.State.Select(at, at)
			check := func(line string, cursor int) {
				t.Helper()
				if got, want := n.State.Buffer.String(), header+line+tc.next; got != want {
					t.Fatalf("got %q, want %q", got, want)
				}
				if got := n.State.Selection(); got.Anchor != cursor || got.Head != cursor {
					t.Fatalf("got selection %+v, want caret at %d", got, cursor)
				}
			}
			toggle := func() { tt.Key(ui.Cmd, ui.KeySlash) }
			toggle()
			if tc.prefix == "" {
				check(tc.indent, at)
				if n.State.Buffer.CanUndo() {
					t.Fatal("no-op created an undo step")
				}
				return
			}
			comment := tc.indent + tc.prefix
			end := len(header) + len(comment)
			check(comment, end)
			tt.Type("direct")
			check(comment+"direct", end+len("direct"))
			tt.Command("undo")
			check(comment, end)
			toggle()
			check(tc.indent, len(header)+len(tc.indent))
			tt.Command("undo")
			check(comment, end)
			tt.Command("undo")
			check(tc.indent, at)
		})
	}
}

func TestToggleBlockCommentShortcut(t *testing.T) {
	for _, tc := range []struct {
		language, before, selected, after string
		reverse                           bool
	}{
		{"Go", "prefix(值 + 1) // tail", "值 + 1", "prefix(/* 值 + 1 */) // tail", false},
		{"HTML", "<main>\n  <a>one</a>\n  <b>two</b>\n</main>", "<a>one</a>\n  <b>two</b>", "<main>\n  <!-- <a>one</a>\n  <b>two</b> -->\n</main>", true},
		{"CSS", "color: red", "color: red", "/* color: red */", false},
		{"Python", "value = 1", "value = 1", "value = 1", false},
		{"Plain Text", "words", "words", "words", false},
		{"JSON", `{"id":1}`, `{"id":1}`, `{"id":1}`, false},
		{"Go", "call()", "", "call()", false},
		{"Go", "first()\n" + notebook.Header("Go") + "second()", "first()\n" + notebook.Header("Go") + "second()", "first()\n" + notebook.Header("Go") + "second()", false},
	} {
		t.Run(tc.language+"/"+tc.selected, func(t *testing.T) {
			header := notebook.Header(tc.language)
			n, err := notebook.NewNote("Comment test", header+tc.before)
			if err != nil {
				t.Fatal(err)
			}
			a := desktop.New(&notebook.Book{Open: []*notebook.Note{n}}, notebook.Store{Dir: t.TempDir()})
			defer a.Close()
			tt := ui.NewTester(a.View, 800, 600)
			start := len(header) + strings.Index(tc.before, tc.selected)
			end := start + len(tc.selected)
			if tc.reverse {
				start, end = end, start
			}
			n.State.Select(start, end)
			check := func(want string) {
				t.Helper()
				if got := n.State.Buffer.String(); got != header+want {
					t.Fatalf("got %q, want %q", got, header+want)
				}
			}
			tt.Key(ui.Alt|ui.Shift, ui.KeyA)
			check(tc.after)
			if tc.before == tc.after {
				if n.State.Buffer.CanUndo() {
					t.Fatal("no-op created an undo step")
				}
				return
			}
			tt.Key(ui.Alt|ui.Shift, ui.KeyA)
			check(tc.before)
			tt.Command("undo")
			check(tc.after)
			tt.Command("undo")
			check(tc.before)
			if got := n.State.Selection(); got.Anchor != start || got.Head != end {
				t.Fatalf("undo restored selection %+v, want [%d, %d]", got, start, end)
			}
		})
	}
}

func TestBindingsRecordConflictSaveRestoreAndScope(t *testing.T) {
	dir := t.TempDir()
	b := notebook.NewBook()
	a := desktop.New(b, notebook.Store{Dir: dir})
	defer a.Close()
	tt := ui.NewTester(a.View, 1080, 720)
	tt.Type("original")
	tt.Key(ui.Cmd, ui.KeyComma)
	click(t, tt, "Shortcuts")
	click(t, tt, "Search shortcuts")
	tt.Type("block.add")
	click(t, tt, "Shortcut block.add")
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyN)
	if !tt.HasText("Shortcut conflict: New block note / Add block") || len(b.Open) != 1 {
		t.Fatal("conflict executed a command or was not shown", tt.Texts())
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyB)
	tt.Frame()
	click(t, tt, "Save settings")
	tt.Frame()
	n := b.Current()
	tt.Key(ui.Cmd, ui.KeyEnter)
	if len(n.Blocks()) != 1 {
		t.Fatal("old shortcut still creates blocks")
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyB)
	if len(n.Blocks()) != 2 {
		t.Fatal("remapped shortcut not applied")
	}
	// The block command must not run in a search input.
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Key(ui.Cmd|ui.Shift, ui.KeyB)
	if len(n.Blocks()) != 2 {
		t.Fatal("block shortcut escaped editor scope")
	}
	tt.Key(0, ui.KeyEscape)
	data, _ := os.ReadFile(filepath.Join(dir, "preferences.json"))
	if !strings.Contains(string(data), `"block.add": "Cmd+Shift+B"`) {
		t.Fatal(string(data))
	}
	a2 := desktop.New(notebook.NewBook(), notebook.Store{Dir: dir})
	defer a2.Close()
	tt2 := ui.NewTester(a2.View, 1080, 720)
	tt2.Key(ui.Cmd|ui.Shift, ui.KeyB)
	if len(a2.Book.Current().Blocks()) != 2 {
		t.Fatal("binding lost on restart")
	}
	tt.Key(ui.Cmd, ui.KeyComma)
	click(t, tt, "Shortcuts")
	click(t, tt, "Search shortcuts")
	tt.Type("block.add")
	click(t, tt, "Shortcut block.add")
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyC)
	reserved := "Ctrl+C"
	if runtime.GOOS == "darwin" {
		reserved = "⌘C"
	}
	if !tt.HasText("Reserved editing or system shortcut: " + reserved) {
		t.Fatal("reserved editing accepted", tt.Texts())
	}
	click(t, tt, "Clear block.add")
	click(t, tt, "Cancel")
	tt.Frame()
	tt.Key(ui.Cmd|ui.Shift, ui.KeyB)
	if len(n.Blocks()) != 3 {
		t.Fatal("cancel changed live binding")
	}
}

func TestBindingSaveFailureKeepsDraft(t *testing.T) {
	dir := t.TempDir()
	a := desktop.New(notebook.NewBook(), notebook.Store{Dir: dir})
	defer a.Close()
	tt := ui.NewTester(a.View, 1080, 720)
	tt.Key(ui.Cmd, ui.KeyComma)
	click(t, tt, "Shortcuts")
	click(t, tt, "Search shortcuts")
	tt.Type("note.new")
	click(t, tt, "Shortcut note.new")
	tt.Frame()
	tt.Key(ui.Cmd|ui.Shift, ui.KeyN)
	if err := os.Mkdir(filepath.Join(dir, "preferences.json"), 0700); err != nil {
		t.Fatal(err)
	}
	click(t, tt, "Save settings")
	tt.Frame()
	draft := "Ctrl+Shift+N"
	if runtime.GOOS == "darwin" {
		draft = "⌘⇧N"
	}
	if !tt.HasText(draft) || len(a.Book.Open) != 1 {
		t.Fatal("draft lost on save failure", tt.Texts())
	}
	if err := os.Remove(filepath.Join(dir, "preferences.json")); err != nil {
		t.Fatal(err)
	}
	click(t, tt, "Save settings")
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyN)
	if len(a.Book.Open) != 1 {
		t.Fatal("old binding survives")
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyN)
	if len(a.Book.Open) != 2 {
		t.Fatal("retry did not apply")
	}
}
