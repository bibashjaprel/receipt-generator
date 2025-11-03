package handlers

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/bibashjaprel/receipt-generator/internal/models"
	"github.com/bibashjaprel/receipt-generator/internal/pdf"
	"github.com/bibashjaprel/receipt-generator/pkg/validator"
)

// ReceiptHandler handles receipt generation requests
type ReceiptHandler struct {
	PDFGenerator *pdf.Generator
}

// NewReceiptHandler creates a new receipt handler
func NewReceiptHandler(pdfGen *pdf.Generator) *ReceiptHandler {
	return &ReceiptHandler{
		PDFGenerator: pdfGen,
	}
}

// GenerateReceipt handles POST /generate-receipt
func (h *ReceiptHandler) GenerateReceipt(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		log.Printf("⚠️  Method not allowed: %s from %s", r.Method, r.RemoteAddr)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read request body
	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("❌ Failed to read request body: %v", err)
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Parse JSON
	var req models.ReceiptRequest
	if err := json.Unmarshal(body, &req); err != nil {
		log.Printf("❌ Failed to parse JSON: %v", err)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Validate request
	if err := validator.ValidateReceiptRequest(req); err != nil {
		log.Printf("❌ Validation failed: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Generate PDF
	filePath, err := h.PDFGenerator.GenerateReceipt(req)
	if err != nil {
		log.Printf("❌ Failed to generate PDF: %v", err)
		http.Error(w, "Failed to generate PDF: "+err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("✅ Receipt generated: %s for customer: %s", filePath, req.Customer.Name)

	// Serve PDF file
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "inline; filename=receipt.pdf")
	http.ServeFile(w, r, filePath)
}
