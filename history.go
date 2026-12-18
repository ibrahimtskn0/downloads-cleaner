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

// HistoryBatch: tek bir "Taşı" çalıştırmasında taşınan tüm dosyaların kaydı.
type HistoryBatch struct {
	Time    time.Time      `json:"time"`
	Root    string         `json:"root"`
	Entries []HistoryEntry `json:"entries"`
}

// maxHistoryBatches: dosyanın sonsuza kadar büyümemesi için saklanan en
// fazla çalıştırma (geri alınabilir işlem) sayısı.
const maxHistoryBatches = 20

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

// undoLastBatch: en son taşıma çalıştırmasını geri alır: her dosyayı
// taşındığı yerden (Dest) eski konumuna (Source) döndürür. Geri alınan
// kaydı geçmişten çıkarır. Dosya zaten yoksa veya kaynakta aynı isimde
// başka bir dosya oluştuysa o dosyayı atlar ve hata olarak raporlar.
func undoLastBatch() (undone int, failed []string, err error) {
	batches, err := loadHistory()
	if err != nil {
		return 0, nil, err
	}
	if len(batches) == 0 {
		return 0, nil, fmt.Errorf("Geri alınacak bir işlem bulunamadı.")
	}

	last := batches[len(batches)-1]
	for _, e := range last.Entries {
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

	batches = batches[:len(batches)-1]
	if saveErr := saveHistory(batches); saveErr != nil {
		return undone, failed, saveErr
	}
	return undone, failed, nil
}
