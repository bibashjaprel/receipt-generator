# Receipt Generator - Architecture Guide

## 🏗️ Architecture Overview

This project follows **Clean Architecture** principles with a modular, maintainable structure.

### Design Principles

1. **Separation of Concerns** - Each package has a single responsibility
2. **Dependency Rule** - Inner layers don't depend on outer layers
3. **Testability** - Easy to unit test individual components
4. **Modularity** - Packages can be reused or swapped independently

---

## 📦 Package Structure Explained

### `cmd/server`
**Purpose:** Application entry point

- Initializes configuration
- Sets up HTTP server
- Wires up dependencies
- Handles graceful shutdown

**When to modify:** When adding new CLI flags or changing server setup

---

### `internal/`
**Purpose:** Private application code (cannot be imported by other projects)

#### `internal/models`
- Data structures (Shop, Customer, Item, ReceiptRequest)
- Business logic (Calculate method for totals)
- **Zero dependencies** on other internal packages

#### `internal/handlers`
- HTTP request/response handling
- Depends on: models, pdf, validator
- Thin layer that orchestrates the request flow

#### `internal/middleware`
- Cross-cutting concerns (authentication, logging)
- Wraps HTTP handlers
- Reusable across different endpoints

#### `internal/pdf`
- PDF generation logic
- Logo handling (file + URL)
- Complex formatting and layout
- **Single responsibility:** Convert models to PDF

---

### `pkg/`
**Purpose:** Public packages (can be imported by other projects)

#### `pkg/validator`
- Request validation logic
- Reusable validation rules
- Returns clear error messages

---

### `config/`
**Purpose:** Configuration management

- Loads from environment variables
- Provides defaults
- Single source of truth for config

---

## 🔄 Request Flow

```
HTTP Request
    │
    ├─→ Middleware (API Key Check)
    │       │
    │       ├─→ 401 Unauthorized (if invalid)
    │       │
    │       └─→ Handler (if valid)
    │               │
    │               ├─→ Parse JSON → models.ReceiptRequest
    │               │
    │               ├─→ Validate → validator.ValidateReceiptRequest()
    │               │       │
    │               │       ├─→ 400 Bad Request (if invalid)
    │               │       │
    │               │       └─→ Continue (if valid)
    │               │
    │               ├─→ Generate PDF → pdf.Generator.GenerateReceipt()
    │               │       │
    │               │       ├─→ Handle logo (file or URL)
    │               │       ├─→ Create PDF with gofpdf
    │               │       └─→ Save to receipts/
    │               │
    │               └─→ Serve PDF file
    │
    └─→ HTTP Response (PDF or Error)
```

---

## 🧩 Adding New Features

### Example: Add Email Delivery

1. **Create new package:**
   ```
   pkg/email/
   ├── sender.go
   └── sender_test.go
   ```

2. **Add to handler:**
   ```go
   // internal/handlers/receipt.go
   func (h *ReceiptHandler) GenerateAndEmail(w http.ResponseWriter, r *http.Request) {
       // ... generate PDF ...
       err := h.EmailSender.Send(req.Customer.Contact, filePath)
       // ... handle response ...
   }
   ```

3. **Wire up in main:**
   ```go
   // cmd/server/main.go
   emailSender := email.NewSender(cfg.SMTPHost, cfg.SMTPPort)
   receiptHandler := handlers.NewReceiptHandler(pdfGen, emailSender)
   ```

---

## 🧪 Testing Strategy

### Unit Tests
- `internal/models/*_test.go` - Business logic tests
- `pkg/validator/*_test.go` - Validation tests

### Integration Tests (Future)
- Test HTTP endpoints end-to-end
- Mock external dependencies (logo URLs)

### Test Coverage Goals
- Models: 100%
- Validators: 100%
- Handlers: 80%+
- Overall: 70%+

---

## 🔐 Security Considerations

1. **API Key Storage**
   - ✅ Loaded from environment (not hardcoded)
   - ✅ Never committed to Git
   - 🔄 TODO: Support rotating keys

2. **Input Validation**
   - ✅ All fields validated before processing
   - ✅ Clear error messages
   - 🔄 TODO: Rate limiting

3. **File System**
   - ✅ PDFs stored in configurable directory
   - ✅ Temp logos cleaned up
   - 🔄 TODO: Add file size limits

4. **External Resources**
   - ✅ HTTP timeout for logo downloads
   - 🔄 TODO: Whitelist allowed logo domains
   - 🔄 TODO: Virus scanning for uploaded files

---

## 🚀 Performance Tips

1. **Caching Logos**
   - Downloaded logos are cached in `receipts/.temp_logos/`
   - Same URL won't be downloaded twice

2. **Concurrent Requests**
   - Each request gets its own goroutine
   - PDF generation is CPU-bound, consider scaling horizontally

3. **Font Loading**
   - Font is loaded once per PDF (gofpdf limitation)
   - Keep font file size small

---

## 📚 Further Reading

- [Go Project Layout](https://github.com/golang-standards/project-layout)
- [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Effective Go](https://golang.org/doc/effective_go)

---

**Questions?** Open an issue on GitHub!
