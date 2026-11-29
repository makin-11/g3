package gnss

// Package gnss provides definitions and physical specifications for various

// SignalKey represents a specific tracking channel configuration.
type SignalKey struct {
	Id  ID    // SignalKey type (GPSL1CA, etc.)
	Prn uint8 // PRN code number used for correlation

	// --- Future Extensions ---
	// SpacecraftID int
	//   Used to group multiple signals (L1, L5, etc.) from the same physical satellite.
	//   Essential for QZSS (where PRNs 193 and 183 belong to the same bird)
	//   and ionospheric delay corrections.
}

// GenerateSignalKeys sets all SignalKey.
func GenerateSignalKeys() []SignalKey {
	var out []SignalKey

	for _, id := range AllIDs {
		if id != 0 {
			continue
		}
		l := id.Prnlist()
		for _, v := range l {
			out = append(out, SignalKey{
				Id:  id,
				Prn: v,
			})
		}
	}
	return out
}
