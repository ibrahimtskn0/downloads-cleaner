package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"
)

func main() {
	// Kullanım örneği:
	// go run . -cli -dir "C:\Users\Feas\Downloads" -dryrun -subdirs -config ".\categories.json" -log ".\organizer.log"

	dirFlag := flag.String("dir", "", "Düzenlenecek klasör yolu (Zorunlu!)")
	dryRunFlag := flag.Bool("dryrun", false, "True ise dosyalar taşınmaz, sadece ne yapılacağını gösterir.")
	configPath := flag.String("config", "", "Opsiyonel. Özelleştirilmiş kategori yapılandırma dosyasının yolu.")
	includeSubdirs := flag.Bool("subdirs", false, "True ise alt klasörler de taranır.")
	preserveStructure := flag.Bool("preserve-structure", false, "True ise alt klasör yapısı, kategori klasörü altında korunur.")
	logPath := flag.String("log", "organizer.log", "Log dosyası yolu (stdout ile beraber yazılır.).")
	cli := flag.Bool("cli", false, "Komut satırı arayüzünü başlatır.")

	flag.Parse()

	if !*cli {
		startWails()
		return
	}

	if *dirFlag == "" {
		fmt.Println("Hata: -dir parametresi zorunludur. Örnek kullanım:")
		fmt.Println(`  downloads-cleaner.exe -cli -dir "C:\Users\User\Downloads" -dryrun`)
		os.Exit(1)
	}

	logger, closer, err := openLogger(*logPath)
	if err != nil {
		fmt.Println("Hata: Log dosyası açılamadı: ", err)
		os.Exit(1)
	}
	defer closer.Close()

	logger.Println("[INFO] Başladı")
	logger.Printf("[INFO] Klasör: %s, Dry Run: %v, Alt Klasörler: %v, Yapı Korunsun: %v, Konfigürasyon: %s\n",
		*dirFlag, *dryRunFlag, *includeSubdirs, *preserveStructure, *configPath)

	root, err := resolveDownloadsDir(*dirFlag)
	if err != nil {
		logger.Printf("[ERROR] %v\n", err)
		os.Exit(1)
	}

	cats, catErr := readCategories(*configPath)
	if catErr != nil && *configPath != "" {
		logger.Printf("[WARN] Kategori dosyası okunamadı, varsayılan kategoriler kullanılacak: %v\n", catErr)
	}

	managed := makeManagedSet(cats)

	plan, err := buildPlan(root, *includeSubdirs, *preserveStructure, cats, managed, skipOptions{SkipHalfDownloads: true, SkipHidden: true})
	if err != nil {
		logger.Printf("[ERROR] Dosyalar toplanamadı: %v\n", err)
		os.Exit(1)
	}

	if len(plan) == 0 {
		logger.Println("[INFO] Düzenlenecek dosya bulunamadı.")
		return
	}

	logger.Printf("[INFO] Toplam %d dosya bulundu.\n", len(plan))

	if *dryRunFlag {
		for _, item := range plan {
			logger.Printf("[DRY RUN] %s -> %s\n", item.RelPath, item.DestPath)
		}
		logger.Println("[INFO] İşlem tamamlandı (dry run, hiçbir dosya taşınmadı).")
		return
	}

	batch := HistoryBatch{Time: time.Now(), Root: root, Source: historySourceManual}
	moved, errs := 0, 0
	for _, item := range plan {
		srcPath := filepath.Join(root, item.RelPath)
		finalPath, err := moveFile(root, item)
		if err != nil {
			errs++
			logger.Printf("[ERROR] %s taşınamadı: %v\n", item.RelPath, err)
			continue
		}
		moved++
		batch.Entries = append(batch.Entries, HistoryEntry{Source: srcPath, Dest: finalPath})
		logger.Printf("[MOVED] %s -> %s\n", item.RelPath, finalPath)
	}

	if len(batch.Entries) > 0 {
		if herr := appendHistoryBatch(batch); herr != nil {
			logger.Printf("[WARN] Geçmiş kaydedilemedi: %v\n", herr)
		}
	}

	logger.Printf("[INFO] İşlem tamamlandı. %d taşındı, %d hata.\n", moved, errs)
}

// openLogger: hem stdout'a hem de verilen dosyaya yazan bir logger açar.
func openLogger(logFilePath string) (*log.Logger, io.Closer, error) {
	f, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, nil, err
	}
	mw := io.MultiWriter(os.Stdout, f)
	logger := log.New(mw, "", log.LstdFlags)
	return logger, f, nil
}
