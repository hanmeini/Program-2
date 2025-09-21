package main

import (
	"reflect"
	"testing"
)

// TestCountCharacters_SimpleString menguji fungsi CountCharacters dengan string sederhana
func TestCountCharacters_SimpleString(t *testing.T) {
	input := "hello world"
	expected := map[rune]int{
		'h': 1,
		'e': 1,
		'l': 3,
		'o': 2,
		' ': 1,
		'w': 1,
		'r': 1,
		'd': 1,
	}
	
	result := CountCharacters(input)
	
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("CountCharacters(%q) = %v, expected %v", input, result, expected)
	}
}

// TestCountCharacters_MixedCaseAndSymbols menguji fungsi CountCharacters dengan string yang mengandung angka, simbol, dan huruf besar
func TestCountCharacters_MixedCaseAndSymbols(t *testing.T) {
	input := "Hello123!@#World"
	expected := map[rune]int{
		'H': 1,
		'e': 1,
		'l': 3,
		'o': 2,
		'1': 1,
		'2': 1,
		'3': 1,
		'!': 1,
		'@': 1,
		'#': 1,
		'W': 1,
		'r': 1,
		'd': 1,
	}
	
	result := CountCharacters(input)
	
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("CountCharacters(%q) = %v, expected %v", input, result, expected)
	}
}

// TestCountCharacters_EmptyString menguji fungsi CountCharacters dengan string kosong
func TestCountCharacters_EmptyString(t *testing.T) {
	input := ""
	expected := map[rune]int{}
	
	result := CountCharacters(input)
	
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("CountCharacters(%q) = %v, expected %v", input, result, expected)
	}
}

// TestCountCharacters_CaseSensitive menguji bahwa fungsi CountCharacters bersifat case-sensitive
func TestCountCharacters_CaseSensitive(t *testing.T) {
	input := "AaBbCc"
	expected := map[rune]int{
		'A': 1,
		'a': 1,
		'B': 1,
		'b': 1,
		'C': 1,
		'c': 1,
	}
	
	result := CountCharacters(input)
	
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("CountCharacters(%q) = %v, expected %v", input, result, expected)
	}
}

// TestCountCharacters_UnicodeCharacters menguji fungsi CountCharacters dengan karakter Unicode
func TestCountCharacters_UnicodeCharacters(t *testing.T) {
	input := "Héllo 世界"
	expected := map[rune]int{
		'H': 1,
		'é': 1,
		'l': 2,
		'o': 1,
		' ': 1,
		'世': 1,
		'界': 1,
	}
	
	result := CountCharacters(input)
	
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("CountCharacters(%q) = %v, expected %v", input, result, expected)
	}
}

// TestCountCharacters_RepeatedCharacters menguji fungsi CountCharacters dengan karakter yang berulang
func TestCountCharacters_RepeatedCharacters(t *testing.T) {
	input := "aaaaa"
	expected := map[rune]int{
		'a': 5,
	}
	
	result := CountCharacters(input)
	
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("CountCharacters(%q) = %v, expected %v", input, result, expected)
	}
}
