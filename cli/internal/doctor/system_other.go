//go:build !windows

package doctor

func processPath(pid int) string { return "" }
func openPorts() listeners       { return nil }
func quitBlocked(string) bool    { return false }
