package code

const regLen = 10 // register length of G1/G2
const codeLen = 1023

// Genarate prn code chips for the given satellite vehicle (sv).
// bipolar flag converts 1/0 to 1/-1.
func GenerateL1CA(sv uint8, bipolar bool) []int8 {

	// tap table for G2 from GPS ICD
	tptable := [32][2]uint8{{2, 6}, {3, 7}, {4, 8}, {5, 9}, {1, 9}, {2, 10}, {1, 8}, {2, 9}, {3, 10}, {2, 3}, {3, 4}, {5, 6}, {6, 7}, {7, 8}, {8, 9}, {9, 10}, {1, 4}, {2, 5}, {3, 6}, {4, 7}, {5, 8}, {6, 9}, {1, 3}, {4, 6}, {5, 7}, {6, 8}, {7, 9}, {8, 10}, {1, 6}, {2, 7}, {3, 8}, {4, 9}}
	tpnm := tptable[sv-1]

	// Make a shift register of length 10= regLen
	// initilize with all 1's
	G1 := [regLen]int8{1, 1, 1, 1, 1, 1, 1, 1, 1, 1} // G1 shift register
	G2 := [regLen]int8{1, 1, 1, 1, 1, 1, 1, 1, 1, 1} // G2 shift register

	// declare final output = chips
	prn := make([]int8, codeLen)

	for i := 0; i < codeLen; i++ {

		G1out := G1[regLen-1]                  // G1out is final output value of G1
		G2out := G2[tpnm[0]-1] ^ G2[tpnm[1]-1] // G2out is final output value of G2 by selecting phace table.
		chip := G1out ^ G2out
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

		G2fb2 := G2[2-1]
		G2fb3 := G2[3-1]
		G2fb6 := G2[6-1]
		G2fb8 := G2[8-1]
		G2fb9 := G2[9-1]
		G2fb10 := G2[regLen-1]
		G2fb := G2fb2 ^ G2fb3 ^ G2fb6 ^ G2fb8 ^ G2fb9 ^ G2fb10 // feedback of G2 is XOR tap 2,3,6,8,9,10
		for i := regLen - 1; i > 0; i-- {
			G2[i] = G2[i-1]
		}
		G2[0] = G2fb

	}
	return prn
}
