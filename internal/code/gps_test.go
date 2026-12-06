package code

import "testing"

func TestGenerateL1CA(t *testing.T) {
	tests := []struct {
		name string
		prn  uint8
		want []int8
	}{
		{
			name: "PRN1",
			prn:  1,
			want: []int8{1, 1, 0, 0, 1, 0, 0, 0, 0, 0}, // 1440
		},
		{
			name: "PRN2",
			prn:  2,
			want: []int8{1, 1, 1, 0, 0, 1, 0, 0, 0, 0}, // 1620
		},
		{
			name: "PRN3",
			prn:  3,
			want: []int8{1, 1, 1, 1, 0, 0, 1, 0, 0, 0}, // 1710
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GenerateL1CA(tt.prn, false)[:10]

			for i, w := range tt.want {
				if got[i] != w {
					t.Errorf("chip[%d] = %d, want %d", i, got[i], w)
				}
			}
		})
	}
}
