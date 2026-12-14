package main

import (
	"github.com/egoist/mygo"
	"yohaku/internal/updates"
)

func init() {
	mygo.App.WhenReady(updates.RefreshSetupVersion)
}
