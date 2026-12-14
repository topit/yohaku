package yohaku

import (
	_ "embed"
	"strings"
)

//go:embed VERSION
var version string

var Version = strings.TrimSpace(version)

// The release workflow publishes numeric tags as GitHub prereleases.
const Preview = true
