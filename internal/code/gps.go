package code

const regLen = 10 // register length of G1/g3/internal
const codeLen = 1023

// Genarate prn code chips for the given satellite vehicle (sv).
// bipolar flag converts 1/0 to 1/-1.
func GenerateL1CA(sv uint8, bipolar bool) []int8 {

	// tap table for g3/internal from GPS ICD
	tptable := [32][2]uint8{{2, 6}, {3, 7}, {4, 8}, {5, 9}, {1, 9}, {2, 10}, {1, 8}, {2, 9}, {3, 10}, {2, 3}, {3, 4}, {5, 6}, {6, 7}, {7, 8}, {8, 9}, {9, 10}, {1, 4}, {2, 5}, {3, 6}, {4, 7}, {5, 8}, {6, 9}, {1, 3}, {4, 6}, {5, 7}, {6, 8}, {7, 9}, {8, 10}, {1, 6}, {2, 7}, {3, 8}, {4, 9}}
	tpnm := tptable[sv-1]

	// Make a shift register of length 10= regLen
	// initilize with all 1's
	G1 := [regLen]int8{1, 1, 1, 1, 1, 1, 1, 1, 1, 1} // G1 shift register
	g3 := [regLen]int8{1, 1, 1, 1, 1, 1, 1, 1, 1, 1} // g3/internal shift register

	// declare final output = chips
	prn := make([]int8, codeLen)

	for i := 0; i < codeLen; i++ {

		G1out := G1[regLen-1]                  // G1out is final output value of G1
		g3out := g3[tpnm[0]-1] ^ g3[tpnm[1]-1] // g3/internalout is final output value of g3/internal by selecting phace table.
		chip := G1out ^ g3out
		if bipolar {
			chip = 2*chip - 1
		}
		prn[i] = chip

		G1fb3 := G1[3-1]
		G1fb10 := G1[regLen-1]
		G1fb := G1fb3 ^ G1fb10 // feedback of G1 is XOR tap 3 and tap10
		for i := regLen - 1; i > 0; i-- {
			G1[i] = G1[i-1]
		}
		G1[0] = G1fb

		g3fb2 := g3[2-1]
		g3fb3 := g3[3-1]
		g3fb6 := g3[6-1]
		g3fb8 := g3[8-1]
		g3fb9 := g3[9-1]
		g3fb10 := g3[regLen-1]
		g3fb := g3fb2 ^ g3fb3 ^ g3fb6 ^ g3fb8 ^ g3fb9 ^ g3fb10 // feedback of g3/internal is XOR tap 2,3,6,8,9,10
		for i := regLen - 1; i > 0; i-- {
			g3[i] = g3[i-1]
		}
		g3[0] = g3fb

	}
	return prn
}
