//go:build !windows

package main

// Windows dışındaki platformlarda tek kopya denetimi ve görev çubuğu
// beklemesi yok.
func claimSingleInstance(name string, show bool, onShow func()) bool {
	return true
}

func waitForTaskbar() {}
