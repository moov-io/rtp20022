package rtp_test

import (
	"encoding/xml"
	"math"
	"testing"

	"github.com/moov-io/rtp20022/pkg/rtp"

	"github.com/stretchr/testify/require"
)

func TestAmountFormat(t *testing.T) {
	var amt = rtp.Amount(634)
	var amtTag = "<Amount>634.00</Amount>"

	out, err := amt.MarshalText()
	require.NoError(t, err)
	require.Equal(t, "634.00", string(out))

	out, err = xml.Marshal(amt)
	require.NoError(t, err)
	require.Equal(t, amtTag, string(out))

	var read rtp.Amount
	err = xml.Unmarshal([]byte(amtTag), &read)
	require.NoError(t, err)
	require.Equal(t, amt, read)

	t.Run("large", func(t *testing.T) {
		amt = rtp.Amount(1_252_363.25)
		bs, err := xml.Marshal(amt)
		require.NoError(t, err)
		require.Equal(t, "<Amount>1252363.25</Amount>", string(bs))
	})
}

func TestAmountValidate(t *testing.T) {
	var amt = rtp.Amount(634)
	require.NoError(t, amt.Validate())

	require.NoError(t, rtp.Amount(0.01).Validate())
	require.NoError(t, rtp.Amount(9_999_999_999_999_998).Validate())

	for _, invalid := range []rtp.Amount{0, -634, 0.009, 1e16, rtp.Amount(math.NaN()), rtp.Amount(math.Inf(1))} {
		require.ErrorContains(t, invalid.Validate(), "fails validation as it is not >= minInclusive 0.01 with at most 18 totalDigits")
	}
}
