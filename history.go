package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// HistoryEntry: taşınan tek bir dosyanın kaydı ("geri al" için gereken
// kaynak ve gerçekleşen hedef yol).
type HistoryEntry struct {
	Source string `json:"source"`
	Dest   string `json:"dest"`
}

// HistoryBatch: tek bir "Taşı" çalıştırmasında (veya bir otomatik taşıma
// grubunda) taşınan tüm dosyaların kaydı.
type HistoryBatch struct {
	Time    time.Time      `json:"time"`
	Root    string         `json:"root"`
	Source  string         `json:"source"` // "manual" (Taşı/Şimdi tara) veya "auto" (otomatik izleme)
	Undone  bool           `json:"undone"` // true ise bu kayıt zaten geri alınmış, Geçmiş sayfasında rozetle gösterilir
	Entries []HistoryEntry `json:"entries"`
}

// Kayıt kaynağı etiketleri.
const (
	historySourceManual = "manual"
	historySourceAuto   = "auto"
)

// maxHistoryBatches: dosyanın sonsuza kadar büyümemesi için saklanan en
// fazla çalıştırma (geri alınabilir işlem) sayısı. Ayarlar sayfasından
// değiştirilebilir (bkz. Settings.MaxHistoryBatches), bu yüzden sabit değil.
var maxHistoryBatches = 20

// historyFilePath: geçmiş kayıtlarının tutulduğu JSON dosyasının yolu.
// Kullanıcının işletim sistemi config klasörü altında tutulur, böylece
// hangi klasör organize edilirse edilsin aynı geçmiş dosyası kullanılır.
func historyFilePath() (string, error) {
	appDir, err := appConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(appDir, "history.json"), nil
}

// loadHistory: kayıtlı tüm çalıştırma geçmişini okur. Dosya yoksa boş
// liste döner (hata değil).
func loadHistory() ([]HistoryBatch, error) {
	path, err := historyFilePath()
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var batches []HistoryBatch
	if err := json.Unmarshal(b, &batches); err != nil {
		return nil, err
	}
	return batches, nil
}

// saveHistory: tüm geçmişi dosyaya yazar.
func saveHistory(batches []HistoryBatch) error {
	path, err := historyFilePath()
	if err != nil {
		return err
	}
	b, err := json.MarshalIndent(batches, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0644)
}

// appendHistoryBatch: yeni bir çalıştırmayı geçmişe ekler ve en eski
// kayıtları maxHistoryBatches sınırını aşarsa siler.
func appendHistoryBatch(batch HistoryBatch) error {
	batches, err := loadHistory()
	if err != nil {
		return err
	}
	batches = append(batches, batch)
	if len(batches) > maxHistoryBatches {
		batches = batches[len(batches)-maxHistoryBatches:]
	}
	return saveHistory(batches)
}

// latestUndoableIndex: batches içinde henüz geri alınmamış en son kaydın
// dizinini döner; yoksa -1.
func latestUndoableIndex(batches []HistoryBatch) int {
	for i := len(batches) - 1; i >= 0; i-- {
		if !batches[i].Undone {
			return i
		}
	}
	return -1
}

// undoBatchAt: batches[idx]'teki kaydı geri alır: her dosyayı taşındığı
// yerden (Dest) eski konumuna (Source) döndürür. Kayıt geçmişten
// silinmez, yalnızca Undone=true olarak işaretlenir (Geçmiş sayfasında
// "Geri alındı" rozetiyle görünmeye devam eder). Dosya zaten yoksa veya
// kaynakta aynı isimde başka bir dosya oluştuysa o dosyayı atlar ve hata
// olarak raporlar.
func undoBatchAt(batches []HistoryBatch, idx int) (undone int, failed []string, err error) {
	if idx < 0 || idx >= len(batches) {
		return 0, nil, fmt.Errorf("geçersiz geçmiş kaydı")
	}
	if batches[idx].Undone {
		return 0, nil, fmt.Errorf("bu işlem zaten geri alınmış")
	}

	for _, e := range batches[idx].Entries {
		if _, statErr := os.Stat(e.Dest); statErr != nil {
			failed = append(failed, e.Dest+": dosya artık orada değil")
			continue
		}
		if _, statErr := os.Stat(e.Source); statErr == nil {
			failed = append(failed, e.Dest+": eski konumda zaten bir dosya var")
			continue
		}
		if mkErr := os.MkdirAll(filepath.Dir(e.Source), 0755); mkErr != nil {
			failed = append(failed, e.Dest+": "+mkErr.Error())
			continue
		}
		if renErr := os.Rename(e.Dest, e.Source); renErr != nil {
			failed = append(failed, e.Dest+": "+renErr.Error())
			continue
		}
		undone++
	}

	batches[idx].Undone = true
	if saveErr := saveHistory(batches); saveErr != nil {
		return undone, failed, saveErr
	}
	return undone, failed, nil
}

// undoLastBatch: geri alınmamış en son taşıma çalıştırmasını geri alır
// (tepsi menüsü ve ana sayfadaki "Son taşımayı geri al" için).
func undoLastBatch() (undone int, failed []string, err error) {
	batches, err := loadHistory()
	if err != nil {
		return 0, nil, err
	}
	idx := latestUndoableIndex(batches)
	if idx == -1 {
		return 0, nil, fmt.Errorf("Geri alınacak bir işlem bulunamadı.")
	}
	return undoBatchAt(batches, idx)
}
