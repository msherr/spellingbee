package rules

// Gobra knows the length of a string literal but not its letters, so the
// literal examples here are about length. checkNoCenter states its letters as
// preconditions instead. rules_test.go runs all three.

// pdd_spot: a three-letter word is refused.
// @ ensures !res
func spotShort() (res bool) {
	return IsValid("abel", "abe")
}

// pdd_spot: an empty puzzle is refused.
// @ ensures !res
func spotEmptyPuzzle() (res bool) {
	return IsPuzzle("")
}

// checkNoCenter: with puzzle "ab", the word "bbbb" lacks the center letter and is refused.
//
// @ requires len(p) == 2 && p[0] == 97 && p[1] == 98 && len(w) == 4
// @ requires w[0] == 98 && w[1] == 98 && w[2] == 98 && w[3] == 98
// @ ensures !res
func checkNoCenter(p string, w string) (res bool) {
	//@ assert last(w, 1) == 98 && last(w, 2) == 98 && last(w, 3) == 98 && last(w, 4) == 98
	//@ assert !lastIs(w, 1, 97) && !lastIs(w, 2, 97) && !lastIs(w, 3, 97) && !lastIs(w, 4, 97)
	//@ assert !hasN(w, 97, 0)
	//@ assert !hasN(w, 97, 1)
	//@ assert !hasN(w, 97, 2)
	//@ assert !hasN(w, 97, 3)
	//@ assert !hasN(w, 97, 4)
	return IsValid(p, w)
}
