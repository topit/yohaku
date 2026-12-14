//go:build !windows && !darwin

package updates

func packageSuffix() string { return "" }
