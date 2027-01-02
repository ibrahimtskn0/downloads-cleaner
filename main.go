package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"
)

// trayFlag: Windows açılışında uygulamaya verilen parametre (bkz.
// autostart_windows.go).
const trayFlag = "tray"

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
	rulesPath := flag.String("rules", "", "Opsiyonel. Ad/boyut/yaş kurallarının JSON dosyası (README'de örnek var).")
	dupFlag := flag.Bool("duplicates", false, "True ise taşıma yapmaz; içeriği aynı olan dosyaları (kopyaları) listeler.")

	trayOnly := flag.Bool(trayFlag, false, "True ise pencere açılmadan, yalnızca sistem tepsisinde başlar.")

	flag.Parse()

	if !*cli {
		startWails(*trayOnly)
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

	rules, rulesErr := readRulesFile(*rulesPath)
	if rulesErr != nil {
		logger.Printf("[ERROR] Kural dosyası okunamadı: %v\n", rulesErr)
		os.Exit(1)
	}

	managed := managedSetWithRules(cats, rules)
	skip := skipOptions{SkipHalfDownloads: true, SkipHidden: true}

	if *dupFlag {
		printDuplicates(logger, root, *includeSubdirs, managed, skip)
		return
	}

	plan, err := buildPlan(root, *includeSubdirs, *preserveStructure, cats, rules, managed, skip)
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

// readRulesFile: -rules ile verilen JSON dosyasındaki kuralları okur.
// Yol boşsa kural yoktur (nil, nil). Dosyadaki kurallar "enabled" yazılmasa
// da açık sayılır; kapatmak için "enabled": false yazılmalı.
func readRulesFile(path string) ([]Rule, error) {
	if path == "" {
		return nil, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var raw []map[string]any
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, err
	}
	var rules []Rule
	if err := json.Unmarshal(b, &rules); err != nil {
		return nil, err
	}
	for i := range rules {
		if _, has := raw[i]["enabled"]; !has {
			rules[i].Enabled = true
		}
	}
	return normalizeRules(rules)
}

// printDuplicates: -duplicates modunda kopya gruplarını log'a yazar.
func printDuplicates(logger *log.Logger, root string, includeSubdirs bool, managed map[string]bool, skip skipOptions) {
	groups, err := findDuplicates(root, includeSubdirs, managed, skip)
	if err != nil {
		logger.Printf("[ERROR] Kopyalar aranamadı: %v\n", err)
		os.Exit(1)
	}
	if len(groups) == 0 {
		logger.Println("[INFO] Kopya dosya bulunamadı.")
		return
	}
	var wasted int64
	for i, g := range groups {
		wasted += g.Wasted
		logger.Printf("[KOPYA %d] %s, %d dosya, boşa giden %s\n", i+1, formatSize(g.Size), len(g.Files), formatSize(g.Wasted))
		for _, f := range g.Files {
			mark := "  fazla"
			if f.Keep {
				mark = "  asıl "
			}
			logger.Printf("%s %s\n", mark, f.RelPath)
		}
	}
	logger.Printf("[INFO] %d grup bulundu, toplam boşa giden alan: %s. Hiçbir dosya taşınmadı.\n", len(groups), formatSize(wasted))
}

// openLogger: hem verilen dosyaya hem de stdout'a yazan bir logger açar.
// Dosya önce gelir: pencereli derlemede stdout geçersizdir ve MultiWriter ilk
// hatada durur.
func openLogger(logFilePath string) (*log.Logger, io.Closer, error) {
	f, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, nil, err
	}
	mw := io.MultiWriter(f, os.Stdout)
	logger := log.New(mw, "", log.LstdFlags)
	return logger, f, nil
}
