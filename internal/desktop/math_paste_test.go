package desktop_test

import (
	"context"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"yohaku/internal/desktop"
	"yohaku/internal/mathnote"
	"yohaku/internal/notebook"
)

func TestMathPaste(t *testing.T) {
	a := desktop.New(notebook.NewBook(), notebook.Store{Dir: t.TempDir()})
	defer a.Close()
	n := a.Book.Current()
	n.SetLanguage("Math")
	tt := ui.NewTester(a.View, 1080, 740)
	const original = "招商银行信用卡\nx1 = 6,605.20\n合计 x1 + x10 # x1\n"
	tt.Type(original)
	body := len(notebook.Header("Math"))
	n.State.Select(body, n.State.Buffer.Len())
	tt.Key(ui.Cmd, ui.KeyC)
	n.State.Select(n.State.Buffer.Len(), n.State.Buffer.Len())
	check := func(want string) {
		t.Helper()
		if got := n.State.Buffer.String(); got != notebook.Header("Math")+want || n.State.Cursor() != len(got) {
			t.Fatalf("got %q, caret %d, want %q", got, n.State.Cursor(), want)
		}
	}
	second := original + "招商银行信用卡\nx2 = 6,605.20\n合计 x2 + x10 # x1\n"
	third := second + "招商银行信用卡\nx3 = 6,605.20\n合计 x3 + x10 # x1\n"
	tt.Key(ui.Cmd, ui.KeyV)
	check(second)
	tt.Key(ui.Cmd, ui.KeyV)
	check(third)
	tt.Key(ui.Cmd, ui.KeyZ)
	check(second)
	n.State.Run(editor.Redo)
	check(third)
	if tt.Clipboard() != original {
		t.Fatal("paste changed the clipboard")
	}
}

func TestMathPasteMixedAssignments(t *testing.T) {
	a := desktop.New(notebook.NewBook(), notebook.Store{Dir: t.TempDir()})
	defer a.Close()
	n := a.Book.Current()
	n.SetLanguage("Math")
	tt := ui.NewTester(a.View, 1080, 740)
	const original = "招商银行信用卡 x1 = 6,605.20\n月供：  x2\t= (x1 + 4.80) ÷ 2\nx3 = 退款 10\n合计 x2 + x3 # x1\n"
	const second = "招商银行信用卡 x4 = 6,605.20\n月供：  x5\t= (x4 + 4.80) ÷ 2\nx6 = 退款 10\n合计 x5 + x6 # x1\n"
	const third = "招商银行信用卡 x7 = 6,605.20\n月供：  x8\t= (x7 + 4.80) ÷ 2\nx9 = 退款 10\n合计 x8 + x9 # x1\n"
	tt.Type(original)
	body := n.Blocks()[0].Body
	n.State.Select(body, n.State.Buffer.Len())
	tt.Key(ui.Cmd, ui.KeyC)
	n.State.Select(n.State.Buffer.Len(), n.State.Buffer.Len())
	check := func(want string) {
		t.Helper()
		if got := n.State.Buffer.Slice(body, n.State.Buffer.Len()); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
	tt.Key(ui.Cmd, ui.KeyV)
	check(original + second)
	tt.Key(ui.Cmd, ui.KeyV)
	check(original + second + third)
	tt.Key(ui.Cmd, ui.KeyZ)
	check(original + second)
	n.State.Run(editor.Redo)
	check(original + second + third)
	tt.Type("另一张卡 ")
	tt.SetClipboard("x1 = x5 + x8 + x3")
	tt.Key(ui.Cmd, ui.KeyV)
	check(original + second + third + "另一张卡 x10 = x5 + x8 + x3")

	engine, err := mathnote.NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	results, err := engine.Evaluate(context.Background(), []mathnote.Block{{Start: body, Text: n.State.Buffer.Slice(body, n.State.Buffer.Len())}})
	if err != nil || len(results) != 13 {
		t.Fatal(results, err)
	}
	for i, r := range results {
		want := []string{"6605.2", "3305", "10", "3315"}[i%4]
		if i == 12 {
			want = "6620"
		}
		if r.Error != "" || r.Copy != want {
			t.Fatalf("line %d: %+v, want %s", i+1, r, want)
		}
	}
}

func TestMathPasteWholeLineAndInline(t *testing.T) {
	a := desktop.New(notebook.NewBook(), notebook.Store{Dir: t.TempDir()})
	defer a.Close()
	n := a.Book.Current()
	n.SetLanguage("Math")
	tt := ui.NewTester(a.View, 1080, 740)
	tt.Type("x9 = 9")
	// Copy without a selection inserts a whole line above the caret.
	tt.Key(ui.Cmd, ui.KeyC)
	tt.Key(ui.Cmd, ui.KeyV)
	if got := n.State.Buffer.String(); got != notebook.Header("Math")+"x10 = 9\nx9 = 9" {
		t.Fatal(got)
	}
	tt.SetClipboard("x9 = 9\r\nx9 = 1")
	tt.Key(ui.Cmd, ui.KeyV)
	if got := n.State.Buffer.String(); got != notebook.Header("Math")+"x10 = 9\nx9 = 9x9 = 9\nx11 = 1" {
		t.Fatal(got)
	}
}

func TestMathPasteScopesAndSelections(t *testing.T) {
	a := desktop.New(notebook.NewBook(), notebook.Store{Dir: t.TempDir()})
	defer a.Close()
	n := a.Book.Current()
	n.SetLanguage("Math")
	tt := ui.NewTester(a.View, 1080, 740)
	tt.Type("\n\nx1 = 42")
	b := n.Blocks()[0]
	n.State.SetSelections(editor.Selection{Anchor: b.Body, Head: b.Body}, editor.Selection{Anchor: b.Body + 1, Head: b.Body + 1})
	tt.SetClipboard("x1 = 1")
	tt.Key(ui.Cmd, ui.KeyV)
	if got := n.State.Buffer.String(); got != notebook.Header("Math")+"x2 = 1\nx3 = 1\nx1 = 42" {
		t.Fatal(got)
	}
	n.State.Select(n.State.Buffer.Len()-len("x1 = 42"), n.State.Buffer.Len())
	tt.Key(ui.Cmd, ui.KeyV)
	if got := n.State.Buffer.String(); got != notebook.Header("Math")+"x2 = 1\nx3 = 1\nx1 = 1" {
		t.Fatal(got)
	}
	for _, language := range []string{"Plain Text", "Math"} {
		n.AddBlock()
		n.SetLanguage(language)
		tt.SetClipboard("x1 = 2\n")
		tt.Key(ui.Cmd, ui.KeyV)
		tt.Key(ui.Cmd, ui.KeyV)
		last := n.Blocks()[len(n.Blocks())-1]
		want := "x1 = 2\nx1 = 2\n"
		if language == "Math" {
			want = "x1 = 2\nx2 = 2\n"
		}
		if got := n.State.Buffer.Slice(last.Body, last.End); got != want {
			t.Fatalf("%s: %q", language, got)
		}
	}
}
