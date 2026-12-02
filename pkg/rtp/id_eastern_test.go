package rtp_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/moov-io/rtp20022/pkg/rtp"
)

func TestIDDatesUseEasternTime(t *testing.T) {
	serial := rtp.PaddedSerial("1")

	// 2026-11-25 02:30 UTC is still 2026-11-24 21:30 in Eastern (EST, UTC-5).
	utc := time.Date(2026, time.November, 25, 2, 30, 0, 0, time.UTC)
	// 2026-07-04 23:30 in Sao Paulo (UTC-3) is 2026-07-04 22:30 in Eastern (EDT, UTC-4).
	saoPaulo := time.Date(2026, time.July, 4, 23, 30, 0, 0, time.FixedZone("BRT", -3*60*60))

	cases := map[string]struct {
		got      string
		expected string
	}{
		"MessageID UTC": {
			got:      rtp.MessageID(utc, "11021200201", "FFF", serial),
			expected: "M2026112411021200201BFFF00000000001",
		},
		"TransactionID UTC": {
			got:      rtp.TransactionID(utc, "11021200201", "FFFF", serial),
			expected: "2026112411021200201BFFFF00000000001",
		},
		"InstructionID UTC": {
			got:      rtp.InstructionID(utc, "11021200201", "D61U", serial),
			expected: "2026112411021200201BD61U00000000001",
		},
		"BusinessID UTC": {
			got:      rtp.BusinessID(utc, "11021200201", "HEA", serial),
			expected: "B2026112411021200201BHEA00000000001",
		},
		"CaseAssignmentID UTC": {
			got:      rtp.CaseAssignmentID(utc, "11021200201", "HEA", serial),
			expected: "M2026112411021200201BHEA00000000001",
		},
		"AdmnMessageID UTC": {
			got:      rtp.AdmnMessageID(utc, "11021200201", serial),
			expected: "20261124213000110212002010000000001",
		},
		"AdmnMessageID fixed offset": {
			got:      rtp.AdmnMessageID(saoPaulo, "11021200201", serial),
			expected: "20260704223000110212002010000000001",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, tc.expected, tc.got)
			require.Len(t, tc.got, 35)
		})
	}

	t.Run("same instant gives the same ID in any location", func(t *testing.T) {
		require.Equal(t,
			rtp.InstructionID(utc.In(rtp.Eastern()), "11021200201", "D61U", serial),
			rtp.InstructionID(utc, "11021200201", "D61U", serial),
		)
	})
}
