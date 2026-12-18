//go:build windows

package main

import toast "git.sr.ht/~jackmordaunt/go-toast/v2"

// Bu dosya, otomatik taşıma sonrası gerçek bir Windows sistem bildirimi
// gösterir (eskiden Fyne'ın app.SendNotification'ı ile yapılıyordu; Wails'in
// kendi bildirim API'si olmadığından go-toast kullanılıyor — zaten Wails'in
// kendi bağımlılığı olarak modül önbelleğinde mevcuttu).
func showSystemNotification(title, body string) {
	n := toast.Notification{
		AppID: "Downloads Cleaner",
		Title: title,
		Body:  body,
	}
	_ = n.Push()
}
