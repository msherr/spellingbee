package main

import (
	"reflect"
	"testing"
)

func TestParseWords(t *testing.T) {
	want := []string{"able", "bale", "abel"}
	if got := parseWords("able\r\nBALE\nbale\r\nabel"); !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSolve(t *testing.T) {
	words := []string{"labeled", "babe", "lab", "bale", "able", "xale", "abbe", "bell", "ababa", "ééa"}
	for i := 0; i < len(words); i++ { // the order of the dictionary must not matter
		words = append(words[1:], words[0])
		winners, pangrams := solve("abel", words)
		if want := []string{"abbe", "babe", "ababa"}; !reflect.DeepEqual(winners, want) {
			t.Errorf("winners %q, want %q", winners, want)
		}
		if want := []string{"able", "bale"}; !reflect.DeepEqual(pangrams, want) {
			t.Errorf("pangrams %q, want %q", pangrams, want)
		}
	}
}
