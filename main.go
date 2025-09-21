package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// FileStats menyimpan statistik karakter untuk satu file
type FileStats struct {
	FileName string
	CharCount map[rune]int
	TotalChars int
}

// GlobalStats menyimpan statistik gabungan dari semua file
type GlobalStats struct {
	TotalFiles int
	TotalChars int
	CharCount map[rune]int
}

func main() {
	// Periksa apakah ada argumen yang diberikan
	if len(os.Args) < 2 {
		fmt.Println("❌ Error: Tidak ada argumen yang diberikan")
		fmt.Println("📖 Penggunaan: go run main.go <file1> [file2] [folder1] ...")
		fmt.Println("📝 Contoh: go run main.go input/ file.txt")
		os.Exit(1)
	}

	// Inisialisasi statistik global
	globalStats := GlobalStats{
		TotalFiles: 0,
		TotalChars: 0,
		CharCount: make(map[rune]int),
	}

	var allFileStats []FileStats

	// Proses setiap argumen
	for i, arg := range os.Args[1:] {
		fmt.Printf("\n🔍 Memproses argumen %d: %s\n", i+1, arg)
		fmt.Println(strings.Repeat("=", 50))

		// Periksa apakah path ada
		if _, err := os.Stat(arg); os.IsNotExist(err) {
			fmt.Printf("❌ Error: Path '%s' tidak ditemukan\n", arg)
			continue
		}

		// Proses file atau folder
		fileStats, err := processPath(arg)
		if err != nil {
			fmt.Printf("❌ Error memproses '%s': %v\n", arg, err)
			continue
		}

		// Tampilkan statistik untuk setiap file
		for _, stats := range fileStats {
			displayFileStats(stats)
			allFileStats = append(allFileStats, stats)
			
			// Update statistik global
			globalStats.TotalFiles++
			globalStats.TotalChars += stats.TotalChars
			for char, count := range stats.CharCount {
				globalStats.CharCount[char] += count
			}
		}
	}

	// Tampilkan statistik gabungan
	if len(allFileStats) > 0 {
		displayGlobalStats(globalStats)
	} else {
		fmt.Println("\n⚠️  Tidak ada file yang berhasil diproses")
	}
}

// processPath memproses path yang diberikan (file atau folder)
func processPath(path string) ([]FileStats, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	if info.IsDir() {
		return processDirectory(path)
	} else {
		// Periksa apakah file memiliki ekstensi .txt
		if !strings.HasSuffix(strings.ToLower(path), ".txt") {
			fmt.Printf("⚠️  File '%s' bukan file .txt, dilewati\n", path)
			return []FileStats{}, nil
		}
		return processFile(path)
	}
}

// processDirectory memproses semua file .txt dalam folder
func processDirectory(dirPath string) ([]FileStats, error) {
	var allStats []FileStats
	
	err := filepath.WalkDir(dirPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		
		// Proses hanya file .txt
		if !d.IsDir() && strings.HasSuffix(strings.ToLower(path), ".txt") {
			fileStats, err := processFile(path)
			if err != nil {
				fmt.Printf("⚠️  Error memproses file '%s': %v\n", path, err)
				return nil // Lanjutkan ke file berikutnya
			}
			allStats = append(allStats, fileStats...)
		}
		
		return nil
	})
	
	return allStats, err
}

// processFile memproses satu file
func processFile(filePath string) ([]FileStats, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("gagal membuka file: %v", err)
	}
	defer file.Close()

	// Baca seluruh isi file
	scanner := bufio.NewScanner(file)
	var content strings.Builder
	
	for scanner.Scan() {
		content.WriteString(scanner.Text())
		content.WriteString("\n") // Tambahkan newline yang hilang
	}
	
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error membaca file: %v", err)
	}

	// Hitung karakter
	charCount := CountCharacters(content.String())
	totalChars := 0
	for _, count := range charCount {
		totalChars += count
	}

	stats := FileStats{
		FileName:  filePath,
		CharCount: charCount,
		TotalChars: totalChars,
	}

	return []FileStats{stats}, nil
}

// displayFileStats menampilkan statistik untuk satu file
func displayFileStats(stats FileStats) {
	fmt.Printf("\n📄 File: %s\n", stats.FileName)
	fmt.Printf("📊 Total karakter: %d\n", stats.TotalChars)
	fmt.Printf("🔢 Jumlah karakter unik: %d\n", len(stats.CharCount))
	
	if len(stats.CharCount) == 0 {
		fmt.Println("📝 File kosong")
		return
	}

	// Konversi map ke slice untuk sorting
	type charFreq struct {
		char  rune
		count int
	}
	
	var charFreqs []charFreq
	for char, count := range stats.CharCount {
		charFreqs = append(charFreqs, charFreq{char, count})
	}
	
	// Sort berdasarkan karakter secara alfabetis (angka dulu, lalu huruf besar, lalu huruf kecil)
	sort.Slice(charFreqs, func(i, j int) bool {
		return getSortOrder(charFreqs[i].char) < getSortOrder(charFreqs[j].char)
	})

	// Tampilkan semua karakter dengan frekuensi
	fmt.Println("\n📈 Frekuensi karakter:")
	for _, cf := range charFreqs {
		charDisplay := formatChar(cf.char)
		fmt.Printf("%s: %d\n", charDisplay, cf.count)
	}
}

// displayGlobalStats menampilkan statistik gabungan dari semua file
func displayGlobalStats(stats GlobalStats) {
	fmt.Printf("\n\n🌍 STATISTIK GLOBAL - SEMUA FILE\n")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("📁 Total file diproses: %d\n", stats.TotalFiles)
	fmt.Printf("📊 Total karakter: %d\n", stats.TotalChars)
	fmt.Printf("🔢 Total karakter unik: %d\n", len(stats.CharCount))
	
	if len(stats.CharCount) == 0 {
		fmt.Println("📝 Tidak ada karakter yang ditemukan")
		return
	}

	// Konversi map ke slice untuk sorting
	type charFreq struct {
		char  rune
		count int
	}
	
	var charFreqs []charFreq
	for char, count := range stats.CharCount {
		charFreqs = append(charFreqs, charFreq{char, count})
	}
	
	// Sort berdasarkan karakter secara alfabetis (angka dulu, lalu huruf besar, lalu huruf kecil)
	sort.Slice(charFreqs, func(i, j int) bool {
		return getSortOrder(charFreqs[i].char) < getSortOrder(charFreqs[j].char)
	})

	// Tampilkan semua karakter dengan frekuensi
	fmt.Println("\n📈 Frekuensi karakter:")
	for _, cf := range charFreqs {
		charDisplay := formatChar(cf.char)
		fmt.Printf("%s: %d\n", charDisplay, cf.count)
	}
}

// getSortOrder mengembalikan nilai untuk sorting karakter secara alfabetis
// Angka (0-9) = 0-9, Huruf besar (A-Z) = 10-35, Huruf kecil (a-z) = 36-61, Lainnya = 100+
func getSortOrder(char rune) int {
	if char >= '0' && char <= '9' {
		return int(char - '0') // 0-9
	} else if char >= 'A' && char <= 'Z' {
		return int(char - 'A') + 10 // 10-35
	} else if char >= 'a' && char <= 'z' {
		return int(char - 'a') + 36 // 36-61
	} else {
		return int(char) + 100 // Karakter lain diurutkan berdasarkan nilai ASCII
	}
}

// formatChar memformat karakter untuk ditampilkan
func formatChar(char rune) string {
	switch char {
	case '\n':
		return "\\n"
	case '\r':
		return "\\r"
	case '\t':
		return "\\t"
	case ' ':
		return "SPACE"
	default:
		if char < 32 || char > 126 {
			return fmt.Sprintf("U+%04X", char)
		}
		return string(char)
	}
}
