package desktop

import (
	"os"
	"path/filepath"
	"testing"

	"yohaku/internal/notebook"
)

func TestUpdateSaveFailureAndQuit(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "blocked")
	if err := os.WriteFile(dir, nil, 0600); err != nil {
		t.Fatal(err)
	}
	a := New(notebook.NewBook(), notebook.Store{Dir: dir})
	defer a.Close()
	a.SaveThen(func() { t.Fatal("installed after save failure") })
	a.updates.phase = savingUpdate
	a.completeSave(<-a.save.results)
	if a.updates.phase != updateFailed || a.SaveError == "" || a.save.after != nil {
		t.Fatal("failed save must abort the update")
	}
	a.updates.phase = installing
	if a.PrepareClose(func() { t.Fatal("quit during replacement") }) || a.Saving() {
		t.Fatal("quit started during replacement")
	}
}
