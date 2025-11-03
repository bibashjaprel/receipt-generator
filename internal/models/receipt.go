package models

// Shop represents the business/store information
type Shop struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Phone   string `json:"phone"`
	Logo    string `json:"logo"` // Can be file path or URL (http/https)
}

// Customer represents customer information
type Customer struct {
	Name    string `json:"name"`
	Contact string `json:"contact"` // optional
}

// Item represents a line item in the receipt
type Item struct {
	Description string  `json:"description"`
	Quantity    int     `json:"quantity"`
	UnitPrice   float64 `json:"unit_price"`
}

// ReceiptRequest represents the complete receipt generation request
type ReceiptRequest struct {
	Shop          Shop     `json:"shop"`
	Customer      Customer `json:"customer"`
	Items         []Item   `json:"items"`
	Discount      float64  `json:"discount"`
	PaymentMethod string   `json:"payment_method"`
}

// ReceiptCalculation holds calculated totals
type ReceiptCalculation struct {
	Subtotal   float64
	VAT        float64
	Discount   float64
	GrandTotal float64
}

// Calculate computes subtotal, VAT, and grand total for a receipt
func (r *ReceiptRequest) Calculate() ReceiptCalculation {
	var subtotal float64
	for _, item := range r.Items {
		subtotal += float64(item.Quantity) * item.UnitPrice
	}

	vat := subtotal * 0.13 // 13% VAT
	grandTotal := subtotal + vat - r.Discount

	return ReceiptCalculation{
		Subtotal:   subtotal,
		VAT:        vat,
		Discount:   r.Discount,
		GrandTotal: grandTotal,
	}
}
