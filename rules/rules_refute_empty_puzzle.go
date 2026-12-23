//go:build pdd_refute_empty_puzzle

package rules

// pdd_refute: false on purpose; Gobra must reject it.
// @ ensures res
func refuted_empty_puzzle() (res bool) {
	return IsPuzzle("")
}
