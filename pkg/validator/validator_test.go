package validator

import (
	"testing"

	"github.com/bibashjaprel/receipt-generator/internal/models"
)

func TestValidateReceiptRequest(t *testing.T) {
	validReq := models.ReceiptRequest{
		Shop: models.Shop{
			Name:    "Test Shop",
			Address: "123 Main St",
			Phone:   "1234567890",
		},
		Customer: models.Customer{
			Name:    "John Doe",
			Contact: "john@example.com",
		},
		Items: []models.Item{
			{Description: "Item 1", Quantity: 1, UnitPrice: 100.0},
		},
		Discount:      0,
		PaymentMethod: "Cash",
	}

	tests := []struct {
		name    string
		req     models.ReceiptRequest
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid request",
			req:     validReq,
			wantErr: false,
		},
		{
			name: "missing shop name",
			req: models.ReceiptRequest{
				Shop:          models.Shop{Address: "123 St", Phone: "123"},
				Items:         []models.Item{{Description: "Item", Quantity: 1, UnitPrice: 10}},
				PaymentMethod: "Cash",
			},
			wantErr: true,
			errMsg:  "shop name is required",
		},
		{
			name: "missing shop address",
			req: models.ReceiptRequest{
				Shop:          models.Shop{Name: "Shop", Phone: "123"},
				Items:         []models.Item{{Description: "Item", Quantity: 1, UnitPrice: 10}},
				PaymentMethod: "Cash",
			},
			wantErr: true,
			errMsg:  "shop address is required",
		},
		{
			name: "no items",
			req: models.ReceiptRequest{
				Shop:          models.Shop{Name: "Shop", Address: "Addr", Phone: "123"},
				Items:         []models.Item{},
				PaymentMethod: "Cash",
			},
			wantErr: true,
			errMsg:  "at least one item is required",
		},
		{
			name: "item with zero quantity",
			req: models.ReceiptRequest{
				Shop:          models.Shop{Name: "Shop", Address: "Addr", Phone: "123"},
				Items:         []models.Item{{Description: "Item", Quantity: 0, UnitPrice: 10}},
				PaymentMethod: "Cash",
			},
			wantErr: true,
			errMsg:  "item 1: quantity must be positive",
		},
		{
			name: "item with negative price",
			req: models.ReceiptRequest{
				Shop:          models.Shop{Name: "Shop", Address: "Addr", Phone: "123"},
				Items:         []models.Item{{Description: "Item", Quantity: 1, UnitPrice: -10}},
				PaymentMethod: "Cash",
			},
			wantErr: true,
			errMsg:  "item 1: unit price cannot be negative",
		},
		{
			name: "negative discount",
			req: models.ReceiptRequest{
				Shop:          models.Shop{Name: "Shop", Address: "Addr", Phone: "123"},
				Items:         []models.Item{{Description: "Item", Quantity: 1, UnitPrice: 10}},
				Discount:      -5,
				PaymentMethod: "Cash",
			},
			wantErr: true,
			errMsg:  "discount cannot be negative",
		},
		{
			name: "missing payment method",
			req: models.ReceiptRequest{
				Shop:  models.Shop{Name: "Shop", Address: "Addr", Phone: "123"},
				Items: []models.Item{{Description: "Item", Quantity: 1, UnitPrice: 10}},
			},
			wantErr: true,
			errMsg:  "payment method is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateReceiptRequest(tt.req)
			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error but got nil")
				} else if err.Error() != tt.errMsg {
					t.Errorf("Error message = %q, want %q", err.Error(), tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
			}
		})
	}
}
