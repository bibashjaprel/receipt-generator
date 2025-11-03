package pdf

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bibashjaprel/receipt-generator/internal/models"
	"github.com/jung-kurt/gofpdf"
)

// Generator handles PDF receipt generation
type Generator struct {
	OutputDir string
	FontPath  string
}

// NewGenerator creates a new PDF generator
func NewGenerator(outputDir, fontPath string) *Generator {
	return &Generator{
		OutputDir: outputDir,
		FontPath:  fontPath,
	}
}

// GenerateReceipt creates a PDF receipt and returns the file path
func (g *Generator) GenerateReceipt(req models.ReceiptRequest) (string, error) {
	// Create output directory if not exists
	if err := os.MkdirAll(g.OutputDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create output directory: %w", err)
	}

	// Verify font file exists
	if _, err := os.Stat(g.FontPath); err != nil {
		return "", fmt.Errorf("font file not found at %s: %w", g.FontPath, err)
	}

	// Generate unique receipt number
	receiptNo := fmt.Sprintf("RCPT-%d", time.Now().Unix())

	// Initialize PDF
	pdf := gofpdf.New("P", "mm", "A4", "")

	// Register UTF-8 fonts
	pdf.AddUTF8Font("NotoSans", "", g.FontPath)
	pdf.AddUTF8Font("NotoSans", "B", g.FontPath) // Same font file for bold

	pdf.AddPage()
	pdf.SetFont("NotoSans", "", 12)

	// Page settings
	pageWidth := 190.0
	leftMargin := 10.0

	// Handle logo (file path or URL)
	if req.Shop.Logo != "" {
		logoPath, err := g.handleLogo(req.Shop.Logo)
		if err != nil {
			log.Printf("⚠️  Logo error: %v (continuing without logo)", err)
		} else if logoPath != "" {
			// Determine image type from file extension
			ext := strings.ToLower(filepath.Ext(logoPath))
			imageType := "PNG"
			if ext == ".jpg" || ext == ".jpeg" {
				imageType = "JPEG"
			}

			pdf.ImageOptions(logoPath, leftMargin, 10, 25, 0, false,
				gofpdf.ImageOptions{ImageType: imageType}, 0, "")
			pdf.Ln(5)
		}
	}

	// Shop info - centered and bold
	pdf.SetFont("NotoSans", "B", 16)
	pdf.CellFormat(0, 10, req.Shop.Name, "", 1, "C", false, 0, "")

	pdf.SetFont("NotoSans", "", 10)
	pdf.CellFormat(0, 5, req.Shop.Address, "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, "Phone: "+req.Shop.Phone, "", 1, "C", false, 0, "")

	// Horizontal line separator
	pdf.Ln(3)
	pdf.SetLineWidth(0.5)
	pdf.Line(leftMargin, pdf.GetY(), leftMargin+pageWidth, pdf.GetY())
	pdf.Ln(5)

	// Receipt info
	pdf.SetFont("NotoSans", "", 10)
	pdf.CellFormat(0, 5, fmt.Sprintf("Receipt No: %s", receiptNo), "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 5, fmt.Sprintf("Date: %s", time.Now().Format("02-Jan-2006 15:04")), "", 1, "L", false, 0, "")

	if req.Customer.Name != "" {
		pdf.CellFormat(0, 5, fmt.Sprintf("Customer: %s", req.Customer.Name), "", 1, "L", false, 0, "")
	}
	if req.Customer.Contact != "" {
		pdf.CellFormat(0, 5, fmt.Sprintf("Contact: %s", req.Customer.Contact), "", 1, "L", false, 0, "")
	}
	pdf.Ln(5)

	// Table header
	pdf.SetFont("NotoSans", "B", 11)
	pdf.SetFillColor(230, 230, 230)

	colDesc := 90.0
	colQty := 25.0
	colPrice := 37.5
	colTotal := 37.5

	pdf.CellFormat(colDesc, 8, "Description", "1", 0, "C", true, 0, "")
	pdf.CellFormat(colQty, 8, "Qty", "1", 0, "C", true, 0, "")
	pdf.CellFormat(colPrice, 8, "Unit Price (Rs)", "1", 0, "C", true, 0, "")
	pdf.CellFormat(colTotal, 8, "Total (Rs)", "1", 1, "C", true, 0, "")

	// Table body with alternating colors
	pdf.SetFont("NotoSans", "", 10)

	for i, item := range req.Items {
		total := float64(item.Quantity) * item.UnitPrice

		// Alternating row background
		if i%2 == 0 {
			pdf.SetFillColor(250, 250, 250)
		} else {
			pdf.SetFillColor(255, 255, 255)
		}

		x := pdf.GetX()
		y := pdf.GetY()

		// Description with wrapping
		pdf.MultiCell(colDesc, 8, item.Description, "1", "L", true)
		heightUsed := pdf.GetY() - y

		// Other cells
		pdf.SetXY(x+colDesc, y)
		pdf.CellFormat(colQty, heightUsed, fmt.Sprintf("%d", item.Quantity), "1", 0, "C", true, 0, "")
		pdf.CellFormat(colPrice, heightUsed, fmt.Sprintf("%.2f", item.UnitPrice), "1", 0, "R", true, 0, "")
		pdf.CellFormat(colTotal, heightUsed, fmt.Sprintf("%.2f", total), "1", 1, "R", true, 0, "")
	}

	// Totals section
	calc := req.Calculate()

	pdf.Ln(3)
	pdf.SetFont("NotoSans", "", 10)

	summaryLabelWidth := 152.5
	summaryValueWidth := 37.5

	// Subtotal
	pdf.CellFormat(summaryLabelWidth, 7, "Subtotal", "1", 0, "R", false, 0, "")
	pdf.CellFormat(summaryValueWidth, 7, fmt.Sprintf("Rs %.2f", calc.Subtotal), "1", 1, "R", false, 0, "")

	// VAT
	pdf.CellFormat(summaryLabelWidth, 7, "VAT (13%)", "1", 0, "R", false, 0, "")
	pdf.CellFormat(summaryValueWidth, 7, fmt.Sprintf("Rs %.2f", calc.VAT), "1", 1, "R", false, 0, "")

	// Discount
	if calc.Discount > 0 {
		pdf.CellFormat(summaryLabelWidth, 7, "Discount", "1", 0, "R", false, 0, "")
		pdf.CellFormat(summaryValueWidth, 7, fmt.Sprintf("- Rs %.2f", calc.Discount), "1", 1, "R", false, 0, "")
	}

	// Grand Total
	pdf.SetFont("NotoSans", "B", 11)
	pdf.SetFillColor(230, 230, 230)
	pdf.CellFormat(summaryLabelWidth, 9, "Grand Total", "1", 0, "R", true, 0, "")
	pdf.CellFormat(summaryValueWidth, 9, fmt.Sprintf("Rs %.2f", calc.GrandTotal), "1", 1, "R", true, 0, "")

	// Payment method
	pdf.Ln(5)
	pdf.SetFont("NotoSans", "", 10)
	pdf.CellFormat(0, 6, "Payment Method: "+req.PaymentMethod, "", 1, "L", false, 0, "")

	// Footer
	pdf.Ln(8)
	pdf.SetLineWidth(0.3)
	pdf.Line(leftMargin, pdf.GetY(), leftMargin+pageWidth, pdf.GetY())
	pdf.Ln(3)

	pdf.SetFont("NotoSans", "B", 10)
	pdf.CellFormat(0, 5, "Thank you for shopping!", "", 1, "C", false, 0, "")

	pdf.SetFont("NotoSans", "", 8)
	pdf.CellFormat(0, 5, "smartbill.bibash.info.np | info@bibash.info.np", "", 1, "C", false, 0, "")

	// Save PDF
	fileName := filepath.Join(g.OutputDir, fmt.Sprintf("%s.pdf", receiptNo))
	if err := pdf.OutputFileAndClose(fileName); err != nil {
		return "", fmt.Errorf("failed to save PDF: %w", err)
	}

	return fileName, nil
}

// handleLogo processes logo from file path or URL
func (g *Generator) handleLogo(logo string) (string, error) {
	// Check if it's a URL
	if strings.HasPrefix(logo, "http://") || strings.HasPrefix(logo, "https://") {
		return g.downloadLogo(logo)
	}

	// It's a file path - verify it exists
	if _, err := os.Stat(logo); err != nil {
		return "", fmt.Errorf("logo file not found: %s", logo)
	}

	return logo, nil
}

// downloadLogo downloads logo from URL to temp directory
func (g *Generator) downloadLogo(url string) (string, error) {
	// Create temp directory for logos
	tempDir := filepath.Join(g.OutputDir, ".temp_logos")
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create temp logo directory: %w", err)
	}

	// Download the image
	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("failed to download logo: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to download logo: HTTP %d", resp.StatusCode)
	}

	// Determine file extension from Content-Type
	contentType := resp.Header.Get("Content-Type")
	ext := ".png"
	if strings.Contains(contentType, "jpeg") || strings.Contains(contentType, "jpg") {
		ext = ".jpg"
	}

	// Save to temp file
	tempFile := filepath.Join(tempDir, fmt.Sprintf("logo_%d%s", time.Now().Unix(), ext))
	out, err := os.Create(tempFile)
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	defer out.Close()

	if _, err := io.Copy(out, resp.Body); err != nil {
		return "", fmt.Errorf("failed to save logo: %w", err)
	}

	log.Printf("📥 Downloaded logo from URL: %s -> %s", url, tempFile)
	return tempFile, nil
}
