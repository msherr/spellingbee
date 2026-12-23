//go:build pdd_refute_short

package rules

// pdd_refute: false on purpose; Gobra must reject it.
// @ ensures res
func refuted_short() (res bool) {
	return IsValid("abel", "abe")
}
