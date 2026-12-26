package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTaxCalculator_TableDriven(t *testing.T) {
	calc := NewTaxCalculator()

	gainCases := []struct {
		name      string
		costBasis int64
		salePrice int64
		qty       int64
		expected  int64
	}{
		{"profit", 1000, 1500, 10, 5000},
		{"loss", 2000, 1200, 5, -4000},
		{"breakeven", 1000, 1000, 10, 0},
		{"zero quantity", 1000, 2000, 0, 0},
	}

	for _, tc := range gainCases {
		t.Run("gain/"+tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, calc.CalculateCapitalGain(tc.costBasis, tc.salePrice, tc.qty))
		})
	}

	withholdingCases := []struct {
		name     string
		gross    int64
		rateBps  int64
		expected int64
	}{
		{"15 percent", 100000, 1500, 15000},
		{"zero gross", 0, 1500, 0},
		{"negative rate", 100000, -100, 0},
		{"truncates toward zero", 99, 100, 0},
	}

	for _, tc := range withholdingCases {
		t.Run("withholding/"+tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, calc.CalculateWithholding(tc.gross, tc.rateBps))
		})
	}

	assert.Equal(t, int64(2500), calc.NetGainLoss(5000, 2500))
	assert.Equal(t, int64(-1000), calc.NetGainLoss(1000, 2000))
}
