package acq_test

import (
	"math"
	"math/cmplx"
	"math/rand"
)

// carrier for doppler shift
func carrier(n int, fd, fs float64) []complex128 {
	x := make([]complex128, n)
	for i := range x {
		x[i] = cmplx.Exp(complex(0, 2*math.Pi*fd*(float64(i)/fs)))
	}
	return x

}

// shifted delays  "code []complex128"  k size.
// be carefull to move idx +/- . shoule be in range slice size.
func shifted(code []complex128, k int) []complex128 {
	n := len(code)
	k = ((k % n) + n) % n // どんな k でも 0〜n-1 に収める
	s := make([]complex128, 0, n)
	s = append(s, code[n-k:]...)
	s = append(s, code[:n-k]...)
	return s
}

// compare best varue.
func argmax(x []float64) int {
	best := 0
	for i, v := range x {
		if v > x[best] {
			best = i
		}
	}
	return best
}

// random code.
// ±1 のランダム符号（PRNの代わり）
func randomCode(n int, seed int64) []complex128 {
	r := rand.New(rand.NewSource(seed))
	c := make([]complex128, n)
	for i := range c {
		if r.Intn(2) == 0 { // returns 0 or 1
			c[i] = 1
		} else {
			c[i] = -1
		}
	}
	return c
}
