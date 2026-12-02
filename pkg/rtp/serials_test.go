package rtp

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPaddedSerial(t *testing.T) {
	output := PaddedSerial("abcd")(8)
	require.Equal(t, "0000abcd", output)
}

func TestRandomSerial(t *testing.T) {
	for _, length := range []int{1, 10, 11, 35, 1000} {
		serial := RandomSerial(length)
		require.Len(t, serial, length)
		for _, c := range serial {
			require.True(t, strings.ContainsRune(serialCharset, c), "unexpected character %q", c)
		}
	}

	t.Run("zero or negative length", func(t *testing.T) {
		require.Equal(t, "", RandomSerial(0))
		require.Equal(t, "", RandomSerial(-1))
	})

	t.Run("unique", func(t *testing.T) {
		seen := make(map[string]bool)
		for range 1000 {
			serial := RandomSerial(11)
			require.False(t, seen[serial], "duplicate serial %s", serial)
			seen[serial] = true
		}
	})

	t.Run("every character is used", func(t *testing.T) {
		serial := RandomSerial(10000)
		for _, c := range serialCharset {
			require.True(t, strings.ContainsRune(serial, c), "character %q never generated", c)
		}
	})
}
