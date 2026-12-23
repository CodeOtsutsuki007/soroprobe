package probe_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soroworks/soroprobe/internal/probe"
)

func TestBalanceResultJSONRoundTrip(t *testing.T) {
	original := probe.BalanceResult{
		Token:    "CTOKEN",
		Symbol:   "USDC",
		Decimals: 7,
		Balances: []probe.HolderBalance{
			{Address: "GHOLDER1", Raw: "12345678901234567890", Balance: "1234567890.123456789"},
			{Address: "GHOLDER2", Error: "account not found"},
		},
	}

	data, err := json.Marshal(original)
	require.NoError(t, err)

	var decoded probe.BalanceResult
	require.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, original, decoded)
}
