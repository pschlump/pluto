// Package selection_int provides concrete int wrappers for go2lean.
package selection_int

import "github.com/pschlump/pluto/selection"

func SelectInt(xs []int, k int) int {
	out := append([]int(nil), xs...)
	value, err := selection.Select(out, k)
	if err != nil {
		return 0
	}
	return value
}

// go2lean:spec SelectInt
func SpecSelectInt(xs []int, k int, got int) bool {
	if k < 0 || k >= len(xs) {
		return true
	}
	less, equal := 0, 0
	for _, value := range xs {
		if value < got {
			less++
		}
		if value == got {
			equal++
		}
	}
	return less <= k && k < less+equal
}

func BFPRTInt(xs []int, k int) int {
	out := append([]int(nil), xs...)
	value, err := selection.SelectBFPRT(out, k)
	if err != nil {
		return 0
	}
	return value
}

// go2lean:spec BFPRTInt
func SpecBFPRTInt(xs []int, k int, got int) bool {
	return SpecSelectInt(xs, k, got)
}

func IntroInt(xs []int, k int) int {
	out := append([]int(nil), xs...)
	value, err := selection.SelectIntro(out, k)
	if err != nil {
		return 0
	}
	return value
}

// go2lean:spec IntroInt
func SpecIntroInt(xs []int, k int, got int) bool {
	return SpecSelectInt(xs, k, got)
}
