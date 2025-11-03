package models

import (
	"math"
	"testing"
)

func TestReceiptCalculation(t *testing.T) {
	tests := []struct {
		name           string
		items          []Item
		discount       float64
		wantSubtotal   float64
		wantVAT        float64
		wantGrandTotal float64
	}{
		{
			name: "single item no discount",
			items: []Item{
				{Description: "Widget", Quantity: 2, UnitPrice: 100.0},
			},
			discount:       0,
			wantSubtotal:   200.0,
			wantVAT:        26.0, // 13% of 200
			wantGrandTotal: 226.0,
		},
		{
			name: "multiple items with discount",
			items: []Item{
				{Description: "Widget", Quantity: 2, UnitPrice: 150.5},
				{Description: "Gadget", Quantity: 1, UnitPrice: 99.50},
			},
			discount:       10.0,
			wantSubtotal:   400.5,  // (2*150.5 + 99.5)
			wantVAT:        52.065, // 13% of 400.5
			wantGrandTotal: 442.565,
		},
		{
			name: "fractional quantities",
			items: []Item{
				{Description: "Item A", Quantity: 3, UnitPrice: 33.33},
			},
			discount:       5.0,
			wantSubtotal:   99.99,
			wantVAT:        12.9987, // 13% of 99.99
			wantGrandTotal: 107.9887,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := ReceiptRequest{
				Items:    tt.items,
				Discount: tt.discount,
			}

			calc := req.Calculate()

			if !floatEquals(calc.Subtotal, tt.wantSubtotal) {
				t.Errorf("Subtotal = %.4f, want %.4f", calc.Subtotal, tt.wantSubtotal)
			}
			if !floatEquals(calc.VAT, tt.wantVAT) {
				t.Errorf("VAT = %.4f, want %.4f", calc.VAT, tt.wantVAT)
			}
			if !floatEquals(calc.GrandTotal, tt.wantGrandTotal) {
				t.Errorf("GrandTotal = %.4f, want %.4f", calc.GrandTotal, tt.wantGrandTotal)
			}
		})
	}
}

// floatEquals compares two floats with a small epsilon for floating point precision
func floatEquals(a, b float64) bool {
	return math.Abs(a-b) < 0.0001
}
