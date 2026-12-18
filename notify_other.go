//go:build !windows

package main

// showSystemNotification: Windows dışı platformlarda şimdilik hiçbir şey
// yapmaz (bkz. notify_windows.go).
func showSystemNotification(title, body string) {}
