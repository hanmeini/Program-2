package main

// CountCharacters menghitung frekuensi kemunculan setiap karakter dalam string
// Input: string - teks yang akan dianalisis
// Output: map[rune]int - map dengan key berupa karakter (rune) dan value berupa frekuensi kemunculan
// Penghitungan bersifat case-sensitive, artinya 'A' dan 'a' dihitung sebagai karakter yang berbeda
func CountCharacters(text string) map[rune]int {
	// Inisialisasi map untuk menyimpan frekuensi karakter
	charCount := make(map[rune]int)
	
	// Iterasi melalui setiap karakter dalam string
	for _, char := range text {
		// Increment counter untuk karakter tersebut
		charCount[char]++
	}
	
	// Kembalikan map yang berisi frekuensi setiap karakter
	return charCount
}
