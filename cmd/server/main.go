package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bibashjaprel/receipt-generator/config"
	"github.com/bibashjaprel/receipt-generator/internal/handlers"
	"github.com/bibashjaprel/receipt-generator/internal/middleware"
	"github.com/bibashjaprel/receipt-generator/internal/pdf"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Log resolved paths for debugging
	log.Printf("📁 Resolved output directory: %s", cfg.OutputDir)
	log.Printf("🖋️  Resolved font path: %s", cfg.FontPath)

	// Verify font exists
	if _, err := os.Stat(cfg.FontPath); err != nil {
		log.Fatalf("❌ Font file not found at %s", cfg.FontPath)
	}

	// Initialize PDF generator
	pdfGen := pdf.NewGenerator(cfg.OutputDir, cfg.FontPath)

	// Initialize handlers
	receiptHandler := handlers.NewReceiptHandler(pdfGen)

	// Setup routes with middleware
	mux := http.NewServeMux()

	// Protected route (requires API key)
	authMiddleware := middleware.APIKeyMiddleware(cfg.APIKey)
	corsMiddleware := middleware.CORSMiddleware

	// Apply CORS + Auth middleware
	mux.HandleFunc("/generate-receipt", corsMiddleware(authMiddleware(receiptHandler.GenerateReceipt)))

	// Public route (with CORS, no auth)
	mux.HandleFunc("/health", corsMiddleware(middleware.HealthCheckHandler))

	// Configure server
	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Printf("🚀 Receipt Generator API started on port %s", cfg.Port)
		log.Printf("🔑 API Key authentication enabled")
		log.Printf("📁 PDF output directory: %s", cfg.OutputDir)
		log.Printf("🖋️  Font path: %s", cfg.FontPath)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("⏳ Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("✅ Server stopped gracefully")
}
