package desktop

import (
	"context"
	"fmt"
	"reflect"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"yohaku"
	"yohaku/internal/updates"
)

type updateResult struct {
	release    updates.Release
	file       string
	err        error
	canInstall bool
}

type updatePhase int

const (
	updateIdle updatePhase = iota
	downloading
	savingUpdate
	installing
	updateReady
	updateFailed
)

type updateState struct {
	checker    updates.Checker
	pending    chan updateResult
	result     *updateResult
	openFailed bool
	phase      updatePhase
	percent    int
	cancel     context.CancelFunc
}

func (a *App) updateSettings(c *ui.Context) {
	u := &a.updates
	select {
	case result := <-u.pending:
		u.result, u.pending = &result, nil
	default:
	}
	channel := a.T("Stable")
	if yohaku.Preview {
		channel = a.T("Preview")
	}
	a.settingRow(c, "Yohaku · 余白", "v"+yohaku.Version+" · "+channel, func() {
		label := "Check for updates"
		if u.pending != nil {
			label = "Checking…"
		}
		if ui.Button(c, a.T(label)).Disabled(u.pending != nil || u.phase != updateIdle && u.phase != updateFailed).Clicked() {
			done, window := make(chan updateResult, 1), a.Window
			u.pending, u.result, u.openFailed = done, nil, false
			u.phase = updateIdle
			go func() {
				r, err := u.checker.Check()
				done <- updateResult{r, r.Package(), err, r.CanInstall()}
				if window != nil {
					window.Update(func() {})
				}
			}()
			c.After(0)
		}
	})
	url := updates.Releases
	if result := u.result; result != nil {
		status := a.T("You're up to date.")
		switch {
		case result.err == updates.ErrLimited:
			status = a.T("GitHub request limit reached. Try again later.")
		case result.err != nil:
			status = a.T("Couldn't check for updates. Try again later.")
		case result.release.Tag != "":
			url += "/tag/" + result.release.Tag
			status = a.T("Update available") + " · " + result.release.Tag
			if u.phase == updateReady {
				status = a.T("Update ready") + " · " + result.release.Tag
			}
			if result.release.Preview {
				status += " · " + a.T("Preview")
			}
		}
		ui.Text(c, status).FillWidth().FontSize(13).Margin(18, 0, 0, 0)
		if result.file != "" && (!result.canInstall || u.phase == updateFailed) {
			ui.Text(c, a.T("Recommended download")+": "+result.file).FillWidth().FontSize(12).Margin(8, 0, 0, 0)
		}
	}
	if u.result != nil && u.result.canInstall {
		a.installControls(c)
	} else {
		hint := "Yohaku never downloads or installs updates automatically."
		if u.result != nil && u.result.release.Tag != "" {
			hint = "Download and install manually. Quit Yohaku before replacing it."
			if runtime.GOOS == "darwin" {
				hint = "Quit with ⌘Q, then drag Yohaku to Applications."
			}
		}
		ui.Text(c, a.T(hint)).FillWidth().FontSize(11).TextColor(a.colors.UI.TextMuted).Margin(16, 0, 10, 0)
	}
	if ui.Button(c, a.T("Open release page")).Clicked() {
		u.openFailed = mygo.Shell.OpenExternal(url) != nil
		c.After(0)
	}
	if u.openFailed {
		ui.Text(c, a.T("Couldn't open the browser.")+" "+url).FillWidth().FontSize(11).TextColor(a.colors.UI.Danger)
	}
}

func (a *App) installControls(c *ui.Context) {
	u := &a.updates
	ui.Column(c).FillWidth().Margin(12, 0).Gap(8).Children(func() {
		switch u.phase {
		case downloading:
			ui.Text(c, fmt.Sprintf("%s %d%%", a.T("Downloading…"), u.percent)).FontSize(12)
			ui.Progress(c, float64(u.percent)/100).FillWidth()
			if ui.Button(c, a.T("Cancel download")).Clicked() {
				u.cancel()
			}
		case savingUpdate, installing:
			ui.Text(c, a.T("Saving notes and verifying the update…")).FontSize(12)
		case updateReady:
			ui.Text(c, a.T("Ready on next launch. Restarting clears undo history.")).FontSize(12).FillWidth()
			changed := !reflect.DeepEqual(a.prefs, a.themes.draft)
			if changed {
				ui.Text(c, a.T("Save or cancel your settings before restarting.")).FontSize(12)
			}
			ui.Row(c).Gap(8).Children(func() {
				if ui.Button(c, a.T("Restart now")).Disabled(changed).Clicked() {
					restart := func() { mygo.App.Relaunch() }
					if a.PrepareClose(restart) {
						restart()
					}
				}
				if !changed && ui.Button(c, a.T("Later")).Clicked() {
					a.themes.open = false
					c.After(0)
				}
			})
		default:
			if u.phase == updateFailed {
				ui.Text(c, a.T("Update failed. Retry or download manually.")).TextColor(a.colors.UI.Danger).FontSize(12).FillWidth()
			} else {
				ui.Text(c, a.T("Yohaku will save your notes before installing. You choose when to restart.")).FontSize(11).TextColor(a.colors.UI.TextMuted).FillWidth()
			}
			if ui.Button(c, a.T("Download and install")).Clicked() {
				a.downloadUpdate()
				c.After(0)
			}
		}
	})
}

func (a *App) downloadUpdate() {
	u, window := &a.updates, a.Window
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	u.phase, u.percent, u.cancel = downloading, 0, cancel
	release := u.result.release
	go func() {
		up, err := release.Download(ctx, func(n int) { window.Update(func() { u.percent = n }) })
		window.Update(func() {
			defer cancel()
			u.cancel = nil
			if ctx.Err() == context.Canceled {
				u.phase = updateIdle
				return
			}
			if err != nil || ctx.Err() != nil || a.save.after != nil {
				u.phase = updateFailed
				return
			}
			a.SaveThen(func() {
				u.phase = installing
				go func() {
					err := up.Install(context.Background(), nil)
					window.Update(func() {
						if err != nil {
							u.phase = updateFailed
							return
						}
						u.phase = updateReady
					})
				}()
			})
			u.phase = savingUpdate
		})
	}()
}
