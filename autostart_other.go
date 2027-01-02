//go:build !windows

package main

// setStartWithWindows: Windows dışındaki platformlarda bu özellik yok;
// sessizce hiçbir şey yapmaz.
func setStartWithWindows(enabled bool) error {
	return nil
}

func upgradeStartWithWindows() error {
	return nil
}

func isStartWithWindowsEnabled() bool {
	return false
}
