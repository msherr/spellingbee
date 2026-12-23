package rules

import (
	"math/rand"
	"testing"
)

func TestSpots(t *testing.T) {
	if spotShort() {
		t.Error("three-letter word accepted")
	}
	if checkNoCenter("ab", "bbbb") {
		t.Error("word without the center letter accepted")
	}
	if spotEmptyPuzzle() {
		t.Error("empty puzzle accepted")
	}
}

func TestIsPuzzle(t *testing.T) {
	for p, want := range map[string]bool{
		"shueamf": true, "a": true, "az": true, "": false, "a bel": false,
		"aé": false, "ABEL": false, "a1": false, "a`": false, "a{": false,
	} {
		if got := IsPuzzle(p); got != want {
			t.Errorf("IsPuzzle(%q) = %v, want %v", p, got, want)
		}
	}
}

// reference is the original map-based word rule.
func reference(puzzle, word string) (valid, all bool) {
	letters, found := map[rune]bool{}, map[rune]bool{}
	for _, c := range puzzle {
		letters[c] = true
	}
	if len(word) < 4 {
		return false, false
	}
	center := false
	for _, c := range word {
		if !letters[c] {
			return false, false
		}
		center = center || c == rune(puzzle[0])
		found[c] = true
	}
	return center, len(found) == len(letters)
}

func TestMatchesReference(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	valid, pangrams := 0, 0
	for i := 0; i < 300000; i++ {
		p, w := "", ""
		for n := 1 + r.Intn(8); n > 0; n-- { // may repeat letters
			p += string(rune('a' + r.Intn(26)))
		}
		for n := r.Intn(16); n > 0; n-- {
			if r.Intn(40) == 0 {
				w += string(rune(r.Intn(300)))
			} else {
				w += string(p[r.Intn(len(p))])
			}
		}
		v, a := reference(p, w)
		if got := IsValid(p, w); got != v {
			t.Fatalf("IsValid(%q, %q) = %v, want %v", p, w, got, v)
		}
		if v {
			valid++
			if got := UsesAll(p, w); got != a {
				t.Fatalf("UsesAll(%q, %q) = %v, want %v", p, w, got, a)
			}
			if a {
				pangrams++
			}
		}
	}
	if valid == 0 || pangrams == 0 || valid == pangrams {
		t.Fatalf("weak sample: %d valid, %d pangrams", valid, pangrams)
	}
}
