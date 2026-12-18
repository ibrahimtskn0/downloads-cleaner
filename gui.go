package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

// startGUI: uygulamanın masaüstü arayüzünü oluşturur ve çalıştırır.
func startGUI() {
	a := app.NewWithID("com.feas.downloads-cleaner")
	w := a.NewWindow("Downloads Cleaner")
	w.Resize(fyne.NewSize(900, 560))

	cats, catErr := readCategories(defaultCategoriesPath())

	dirEntry := widget.NewEntry()
	dirEntry.SetPlaceHolder(`Örn: C:\Users\user\Downloads`)
	btnPick := widget.NewButton("Klasör Seç", func() {
		d := dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil || uri == nil {
				return
			}
			dirEntry.SetText(uri.Path())
		}, w)

		if home, err := os.UserHomeDir(); err == nil {
			if l, err := storage.ListerForURI(storage.NewFileURI(home)); err == nil {
				d.SetLocation(l)
			}
		}
		d.Show()
	})

	chkSub := widget.NewCheck("Alt klasörleri tarasın", nil)
	chkPreserve := widget.NewCheck("Alt klasör yapısını koru", nil)

	list := widget.NewList(
		func() int { return 0 },
		func() fyne.CanvasObject { return widget.NewLabel("...") },
		func(i widget.ListItemID, o fyne.CanvasObject) {},
	)
	var previewRows []string
	// Taşı butonunun, önizlemede gösterilenle birebir aynı dosyaları
	// taşıması için önizleme sırasında çıkarılan plan burada saklanır.
	var currentRoot string
	var currentPlan []PlanItem
	list.Length = func() int { return len(previewRows) }
	list.UpdateItem = func(i widget.ListItemID, o fyne.CanvasObject) {
		o.(*widget.Label).SetText(previewRows[i])
	}

	logLabel := widget.NewLabel("")
	logLabel.Wrapping = fyne.TextWrapWord
	logScroll := container.NewVScroll(logLabel)
	logScroll.SetMinSize(fyne.NewSize(0, 200))

	status := widget.NewLabel("")
	btnPreview := widget.NewButton("Önizleme", nil)
	btnRun := widget.NewButton("Taşı", nil)
	btnRun.Disable()
	btnUndo := widget.NewButton("Son İşlemi Geri Al", nil)
	btnUndo.Disable()

	var logBuf []string
	appendLog := func(line string) {
		ts := time.Now().Format("15:04:05")
		logBuf = append(logBuf, "["+ts+"]"+line)
		text := strings.Join(logBuf, "\n")
		onUI(func() { logLabel.SetText(text) })
	}

	if catErr != nil && defaultCategoriesPath() != "" {
		appendLog("[UYARI] Kategori dosyası okunamadı, varsayılanlar kullanılıyor: " + catErr.Error())
	}

	topRow := container.NewBorder(nil, nil, widget.NewLabel("Klasör:"), btnPick, dirEntry)
	optsRow := container.NewHBox(chkSub, chkPreserve)

	left := container.NewVBox(topRow, optsRow, container.NewHBox(btnPreview, btnRun, btnUndo), status)
	right := container.NewVSplit(list, logScroll)
	right.SetOffset(0.6)
	split := container.NewHSplit(left, right)
	split.Offset = 0.45

	w.SetContent(split)

	btnPreview.OnTapped = func() {
		resolved, err := resolveDownloadsDir(dirEntry.Text)
		if err != nil {
			dialog.ShowError(err, w)
			return
		}
		managed := makeManagedSet(cats)

		status.SetText("Önizleme hazırlanıyor...")
		btnRun.Disable()
		previewRows = nil
		list.Refresh()

		go func() {
			plan, perr := buildPlan(resolved, chkSub.Checked, chkPreserve.Checked, cats, managed, nil)
			if perr != nil {
				onUI(func() { status.SetText("Hata: " + perr.Error()) })
				return
			}
			rows := make([]string, len(plan))
			for i, item := range plan {
				rows[i] = item.RelPath + " -> " + item.DestPath
			}
			onUI(func() {
				currentRoot = resolved
				currentPlan = plan
				previewRows = rows
				list.Refresh()
				status.SetText(fmt.Sprintf("Toplam %d dosya bulunuyor.", len(rows)))
				appendLog(fmt.Sprintf("[INFO] Toplam %d dosya bulundu.", len(rows)))
				if len(rows) > 0 {
					btnRun.Enable()
				}
			})
		}()
	}

	btnRun.OnTapped = func() {
		if currentRoot == "" || len(currentPlan) == 0 {
			return
		}
		root := currentRoot
		plan := currentPlan

		status.SetText("Dosyalar taşınıyor...")
		btnRun.Disable()
		btnPreview.Disable()

		go func() {
			batch := HistoryBatch{Time: time.Now(), Root: root}
			moved, errs := 0, 0

			for _, item := range plan {
				srcPath := filepath.Join(root, item.RelPath)
				finalPath, merr := moveFile(root, item)
				if merr != nil {
					errs++
					rel := item.RelPath
					onUI(func() { appendLog("[ERROR] " + rel + " taşınamadı: " + merr.Error()) })
					continue
				}
				moved++
				batch.Entries = append(batch.Entries, HistoryEntry{Source: srcPath, Dest: finalPath})
				rel := item.RelPath
				onUI(func() { appendLog("[MOVED] " + rel + " -> " + finalPath) })
			}

			if len(batch.Entries) > 0 {
				if herr := appendHistoryBatch(batch); herr != nil {
					onUI(func() { appendLog("[UYARI] Geçmiş kaydedilemedi: " + herr.Error()) })
				}
			}

			onUI(func() {
				status.SetText(fmt.Sprintf("İşlem tamamlandı. %d taşındı, %d hata.", moved, errs))
				btnPreview.Enable()
				currentPlan = nil
				previewRows = nil
				list.Refresh()
				if moved > 0 {
					btnUndo.Enable()
				}
			})
		}()
	}

	btnUndo.OnTapped = func() {
		undone, failed, err := undoLastBatch()
		if err != nil {
			dialog.ShowError(err, w)
			return
		}
		appendLog(fmt.Sprintf("[GERİ ALINDI] %d dosya eski konumuna döndürüldü.", undone))
		for _, f := range failed {
			appendLog("[GERİ ALMA HATASI] " + f)
		}
		btnUndo.Disable()
		status.SetText(fmt.Sprintf("%d dosya geri alındı, %d dosya geri alınamadı.", undone, len(failed)))
	}

	w.ShowAndRun()
}

// defaultCategoriesPath: çalışma klasöründe categories.json varsa onun
// yolunu, yoksa boş dize (yalnızca kod içi varsayılanlar) döner.
func defaultCategoriesPath() string {
	if _, err := os.Stat("categories.json"); err == nil {
		return "categories.json"
	}
	return ""
}

// onUI: verilen fonksiyonu Fyne'ın ana (UI) iş parçacığında çalıştırır.
func onUI(f func()) {
	if a := fyne.CurrentApp(); a != nil {
		if dr := a.Driver(); dr != nil {
			type eventThread interface{ IsEventThread() bool }
			if et, ok := dr.(eventThread); ok && et.IsEventThread() {
				f()
				return
			}
			dr.DoFromGoroutine(f, true)
			return
		}
	}
	f()
}
