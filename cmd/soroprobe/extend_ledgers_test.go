package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soroworks/soroprobe/internal/stellar/stellartest"
)

func TestCheckRejectsExtendLedgersWithoutRentPayer(t *testing.T) {
	out, err := runWithFake(t, stellartest.NewFake(t), "check", "--extend-ledgers", "1000", stellartest.WasmContract)
	require.Error(t, err, out)
	assert.Contains(t, err.Error(), "--extend-ledgers requires --rent-payer")
}
