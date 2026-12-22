package probe

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"reflect"
)


func TestBalanceResultMarshalsAndUnmarshals(t *testing.T) {
	params := struct {
		Name string
	}{}
	_, _ = json.Marshal(params)

	// #nosec G101 -- test contract address, not a credential
	tokenAddr := "CCLV77FYLRJMBGTILTKVIM76SI6JY56H7KTT47HE26UF4F265UYRDSR4"
	original := BalanceResult{
		Token:    tokenAddr,
		Symbol:   "USDC",
		Decimals: 7,
		Balances: []HolderBalance{
			{
				Address: "GA5ZSEJYB37JRC5AVCIA5MOP4RHTM335X2KGX3IHOJAPP5RE34K4KZVN",
				Raw:     "125000000",
				Balance: "12.5",
			},
			{
				Address: "invalid-address",
				Error:   "invalid address \"invalid-address\"",
			},
		},
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded BalanceResult
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if !reflect.DeepEqual(decoded, original) {
		t.Fatalf("round trip mismatch:\noriginal: %#v\ndecoded:  %#v", original, decoded)
	}
}
func TestBalanceResultJSONRoundTrip(t *testing.T) {
	// #nosec G101 -- test token address, not a credential
	original := BalanceResult{
		Token:    "CDLZFC3SYJYDZT7K67VZ75HPJVIEUVNIXF47ZG2FB2RMQQVU2HHGCYSC",
		Symbol:   "TEST",
		Decimals: 7,
		Balances: []HolderBalance{
			{
				Address: "GAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAWHF",
				Raw:     "10000000",
				Balance: "1",
			},
		},
	}

	data, err := json.Marshal(original)
	require.NoError(t, err)

	var decoded BalanceResult
	require.NoError(t, json.Unmarshal(data, &decoded))

	assert.Equal(t, original, decoded)
}
