package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// withTempConfigDir: userConfigDir'i testin kendi geçici klasörüne
// yönlendirir ve test bitince eski haline döndürür. Böylece testler asla
// kullanıcının gerçek ayar/geçmiş dosyalarına dokunmaz.
func withTempConfigDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	old := userConfigDir
	userConfigDir = func() (string, error) { return dir, nil }
	t.Cleanup(func() { userConfigDir = old })
	return dir
}

func TestAppendAndUndoHistoryBatch(t *testing.T) {
	withTempConfigDir(t)

	root := t.TempDir()
	srcName := filepath.Join(root, "foto.jpg")
	destDir := filepath.Join(root, "Images")
	if err := os.MkdirAll(destDir, 0755); err != nil {
		t.Fatal(err)
	}
	destName := filepath.Join(destDir, "foto.jpg")
	if err := os.WriteFile(destName, []byte("icerik"), 0644); err != nil {
		t.Fatal(err)
	}

	batch := HistoryBatch{
		Time: time.Now(),
		Root: root,
		Entries: []HistoryEntry{
			{Source: srcName, Dest: destName},
		},
	}
	if err := appendHistoryBatch(batch); err != nil {
		t.Fatal(err)
	}

	batches, err := loadHistory()
	if err != nil {
		t.Fatal(err)
	}
	if len(batches) != 1 {
		t.Fatalf("1 batch bekleniyordu, alınan: %d", len(batches))
	}

	undone, failed, err := undoLastBatch()
	if err != nil {
		t.Fatal(err)
	}
	if undone != 1 || len(failed) != 0 {
		t.Fatalf("1 dosya geri alınmalıydı, alınan undone=%d failed=%v", undone, failed)
	}
	if _, err := os.Stat(srcName); err != nil {
		t.Fatalf("dosya eski konumuna dönmedi: %v", err)
	}

	batches, err = loadHistory()
	if err != nil {
		t.Fatal(err)
	}
	if len(batches) != 1 || !batches[0].Undone {
		t.Fatalf("geri alınan kayıt silinmemeli, Undone=true olarak kalmalıydı: %+v", batches)
	}

	// Her şey zaten geri alınmışken tekrar "son işlemi geri al" artık bu
	// kaydı bulamamalı (Geçmiş sayfasında "Geri alındı" rozetiyle kalır).
	if _, _, err := undoLastBatch(); err == nil {
		t.Fatal("tüm kayıtlar geri alınmışken hata bekleniyordu")
	}
}

func TestUndoBatchAtTwiceFails(t *testing.T) {
	withTempConfigDir(t)
	root := t.TempDir()

	srcName := filepath.Join(root, "foto.jpg")
	destDir := filepath.Join(root, "Images")
	if err := os.MkdirAll(destDir, 0755); err != nil {
		t.Fatal(err)
	}
	destName := filepath.Join(destDir, "foto.jpg")
	if err := os.WriteFile(destName, []byte("icerik"), 0644); err != nil {
		t.Fatal(err)
	}

	batch := HistoryBatch{
		Time:   time.Now(),
		Root:   root,
		Source: historySourceManual,
		Entries: []HistoryEntry{
			{Source: srcName, Dest: destName},
		},
	}
	if err := appendHistoryBatch(batch); err != nil {
		t.Fatal(err)
	}

	if _, _, err := undoLastBatch(); err != nil {
		t.Fatal(err)
	}
	// Aynı kaydı ikinci kez geri almaya çalışmak hata vermeli.
	if _, _, err := undoLastBatch(); err == nil {
		t.Fatal("zaten geri alınmış kayıt için hata bekleniyordu")
	}
}

func TestUndoLastBatchWithoutHistory(t *testing.T) {
	withTempConfigDir(t)

	if _, _, err := undoLastBatch(); err == nil {
		t.Fatal("geçmiş boşken hata bekleniyordu")
	}
}
