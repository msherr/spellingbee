// Package rules decides which words solve a Spelling Bee puzzle.
//
// The annotations in comments are contracts checked by Gobra. Keep this
// package free of imports: Gobra cannot check code that uses them.
package rules

// IsPuzzle reports whether puzzle is usable: one or more letters a-z.
//
// @ requires len(puzzle) <= 9223372036854775807
// @ ensures res == (len(puzzle) > 0 && lowerN(puzzle, len(puzzle)))
// @ decreases
func IsPuzzle(puzzle string) (res bool) {
	//@ invariant 0 <= i && i <= len(puzzle)
	//@ invariant lowerN(puzzle, i)
	//@ decreases len(puzzle) - i
	for i := 0; i < len(puzzle); i++ {
		//@ assert last(puzzle, i+1) == puzzle[i]
		if puzzle[i] < 97 || puzzle[i] > 122 { // outside 'a'..'z'
			//@ assert !lastLower(puzzle, i+1)
			//@ ghost lowerMono(puzzle, i+1, len(puzzle))
			return false
		}
	}
	return len(puzzle) > 0
}

// contains reports whether c occurs in s.
//
// @ requires len(s) <= 9223372036854775807
// @ ensures res == has(s, c)
// @ decreases
func contains(s string, c byte) (res bool) {
	//@ invariant 0 <= i && i <= len(s)
	//@ invariant !hasN(s, c, i)
	//@ decreases len(s) - i
	for i := 0; i < len(s); i++ {
		//@ assert last(s, i+1) == s[i]
		if s[i] == c {
			//@ ghost hasMono(s, c, i+1, len(s))
			return true
		}
	}
	return false
}

// allIn reports whether every byte of s occurs in letters.
//
// @ requires len(s) <= 9223372036854775807 && len(letters) <= 9223372036854775807
// @ ensures res == covers(letters, s)
// @ decreases
func allIn(s string, letters string) (res bool) {
	//@ invariant 0 <= i && i <= len(s)
	//@ invariant coversN(letters, s, i)
	//@ decreases len(s) - i
	for i := 0; i < len(s); i++ {
		//@ assert last(s, i+1) == s[i]
		if !contains(letters, s[i]) {
			//@ ghost coversMono(letters, s, i+1, len(s))
			return false
		}
	}
	return true
}

// IsValid reports whether word has at least 4 letters, contains the center
// letter puzzle[0], and uses only letters of puzzle.
//
// @ requires len(puzzle) > 0
// @ requires len(word) <= 9223372036854775807 && len(puzzle) <= 9223372036854775807
// @ ensures res == (len(word) >= 4 && has(word, puzzle[0]) && covers(puzzle, word))
// @ decreases
func IsValid(puzzle string, word string) (res bool) {
	return len(word) >= 4 && contains(word, puzzle[0]) && allIn(word, puzzle)
}

// UsesAll reports whether word uses every letter of puzzle.
//
// @ requires len(word) <= 9223372036854775807 && len(puzzle) <= 9223372036854775807
// @ ensures res == covers(word, puzzle)
// @ decreases
func UsesAll(puzzle string, word string) (res bool) {
	return allIn(puzzle, word)
}
