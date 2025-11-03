package validator

import (
	"fmt"

	"github.com/bibashjaprel/receipt-generator/internal/models"
)

// ValidateReceiptRequest validates the receipt request data
func ValidateReceiptRequest(req models.ReceiptRequest) error {
	// Validate shop information
	if req.Shop.Name == "" {
		return fmt.Errorf("shop name is required")
	}
	if req.Shop.Address == "" {
		return fmt.Errorf("shop address is required")
	}
	if req.Shop.Phone == "" {
		return fmt.Errorf("shop phone is required")
	}

	// Validate items
	if len(req.Items) == 0 {
		return fmt.Errorf("at least one item is required")
	}

	for i, item := range req.Items {
		if item.Description == "" {
			return fmt.Errorf("item %d: description is required", i+1)
		}
		if item.Quantity <= 0 {
			return fmt.Errorf("item %d: quantity must be positive", i+1)
		}
		if item.UnitPrice < 0 {
			return fmt.Errorf("item %d: unit price cannot be negative", i+1)
		}
	}

	// Validate discount
	if req.Discount < 0 {
		return fmt.Errorf("discount cannot be negative")
	}

	// Validate payment method
	if req.PaymentMethod == "" {
		return fmt.Errorf("payment method is required")
	}

	return nil
}
