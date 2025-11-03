# 🧾 Receipt Generator API

> A clean, modern REST API that generates professional PDF receipts from JSON. Built with Go.

[![Go Version](https://img.shields.io/badge/Go-1.24-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](CONTRIBUTING.md)

Transform your sales data into beautiful PDF receipts with automatic calculations, VAT (13%), and clean formatting.

---

## ✨ Features

- 🎨 **Beautiful PDFs** - Professional layout with alternating row colors
- 🔐 **Secure** - API key authentication built-in
- 🌐 **Logo Support** - Use local files OR remote URLs (auto-downloads!)
- 📦 **Modular** - Clean architecture, easy to extend
- 🐳 **Docker Ready** - Deploy anywhere
- ⚡ **Fast** - Built with Go for performance

---

## � Quick Start

```bash
# Clone and build
git clone https://github.com/bibashjaprel/receipt-generator.git
cd receipt-generator
go build -o bin/receipt-generator ./cmd/server

# Set API key and run
export API_KEY="your-secret-key"
./bin/receipt-generator
```

**That's it!** Server runs on `http://localhost:8080`

📖 **New to the project?** Check out [QUICKSTART.md](QUICKSTART.md) for a detailed walkthrough.

---

## 📡 API Usage

### Health Check
```bash
curl http://localhost:8080/health
```

### Generate Receipt
```bash
curl -X POST http://localhost:8080/generate-receipt \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-secret-key" \
  -d @request.json \
  -o receipt.pdf
```

**Request Example:**
```json
{
  "shop": {
    "name": "My Shop",
    "address": "123 Main St",
    "phone": "+1-555-0100",
    "logo": "https://example.com/logo.png"
  },
  "customer": {
    "name": "John Doe",
    "contact": "john@example.com"
  },
  "items": [
    {"description": "Product A", "quantity": 2, "unit_price": 50.00}
  ],
  "discount": 10,
  "payment_method": "Cash"
}
```

**Response:** PDF file (binary)

---

## 🖼️ Logo Support

Pass logos in **two ways**:

```json
// Local file
{"shop": {"logo": "assets/logo.png"}}

// Remote URL (auto-downloads!)
{"shop": {"logo": "https://cdn.example.com/logo.png"}}
```

Supports PNG and JPEG. The API automatically caches downloaded logos.

---

## 🔐 Configuration

Set via environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `API_KEY` | `your-secret-api-key-here` | Authentication key |
| `PORT` | `8080` | Server port |
| `OUTPUT_DIR` | `receipts` | PDF output directory |
| `FONT_PATH` | `assets/NotoSans-Regular.ttf` | Font file path |

---

## 🐳 Docker

```bash
# Build
docker build -t receipt-api .

# Run
docker run -p 8080:8080 -e API_KEY=your-key receipt-api
```

---

## 🧪 Testing

```bash
# Run all tests
go test ./...

# With coverage
go test -cover ./...

# Using Makefile
make test
```

---

## 📁 Project Structure

```
receipt-generator/
├── cmd/server/         # Main application
├── internal/           # Private packages
│   ├── handlers/       # HTTP handlers
│   ├── middleware/     # Auth & logging
│   ├── models/         # Data structures
│   └── pdf/            # PDF generation
├── pkg/validator/      # Input validation
├── config/             # Configuration
└── assets/             # Fonts & resources
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for detailed design documentation.

---

## 🤝 Contributing

We love contributions! Here's how:

1. **Fork** the repo
2. **Create** a feature branch: `git checkout -b feature/amazing-feature`
3. **Commit** your changes: `git commit -m 'Add amazing feature'`
4. **Push** to branch: `git push origin feature/amazing-feature`
5. **Open** a Pull Request

### Contribution Guidelines

- ✅ Write tests for new features
- ✅ Follow existing code style
- ✅ Update documentation
- ✅ Keep commits atomic and meaningful

**Questions?** Open an issue or check [ARCHITECTURE.md](ARCHITECTURE.md)

---

## 🛠️ Development

```bash
# Install dependencies
go mod download

# Build
make build

# Run tests
make test

# Clean artifacts
make clean

# Format code
make format
```

---

## 📋 API Reference

### Required Fields

| Field | Type | Description |
|-------|------|-------------|
| `shop.name` | string | Business name |
| `shop.address` | string | Business address |
| `shop.phone` | string | Contact phone |
| `items` | array | Items (min 1) |
| `items[].description` | string | Item name |
| `items[].quantity` | number | Quantity (> 0) |
| `items[].unit_price` | number | Price (≥ 0) |
| `discount` | number | Discount (≥ 0) |
| `payment_method` | string | Payment type |

### Optional Fields
- `shop.logo` - File path or URL
- `customer.name` - Customer name
- `customer.contact` - Email/phone

### Response Codes
- `200` - Success (PDF returned)
- `400` - Bad Request (validation error)
- `401` - Unauthorized (invalid API key)
- `500` - Server Error

---

## 🎨 Code Examples

<details>
<summary><strong>JavaScript / Node.js</strong></summary>

```javascript
const response = await fetch('http://localhost:8080/generate-receipt', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
    'X-API-Key': 'your-key'
  },
  body: JSON.stringify(receiptData)
});

const blob = await response.blob();
// Save or display PDF
```
</details>

<details>
<summary><strong>Python</strong></summary>

```python
import requests

response = requests.post(
    'http://localhost:8080/generate-receipt',
    headers={'X-API-Key': 'your-key'},
    json=receipt_data
)

with open('receipt.pdf', 'wb') as f:
    f.write(response.content)
```
</details>

<details>
<summary><strong>cURL</strong></summary>

```bash
curl -X POST http://localhost:8080/generate-receipt \
  -H "X-API-Key: your-key" \
  -H "Content-Type: application/json" \
  -d @request.json \
  -o receipt.pdf
```
</details>

---

## 📄 License

MIT License - see [LICENSE](LICENSE) file for details.

---

## 🙏 Acknowledgments

- [gofpdf](https://github.com/jung-kurt/gofpdf) - PDF generation library
- Go community for excellent tooling

---

## 📞 Support

- 🐛 **Bug reports:** [Open an issue](https://github.com/bibashjaprel/receipt-generator/issues)
- 💬 **Questions:** [Discussions](https://github.com/bibashjaprel/receipt-generator/discussions)
- 📧 **Email:** info@bibash.info.np
- 🌐 **Website:** smartbill.bibash.info.np

---

<p align="center">Made with ❤️ by developers, for developers</p>
<p align="center">⭐ Star this repo if you find it helpful!</p>

## ⚡ Quick Start (3 steps)

### 1️⃣ Clone and build
```powershell
git clone https://github.com/bibashjaprel/receipt-generator.git
cd receipt-generator
go build -o bin/receipt-generator.exe ./cmd/server
```

### 2️⃣ Set your API key (important!)
```powershell
# Windows PowerShell
$env:API_KEY = "my-super-secret-key-12345"

# Linux/Mac
export API_KEY="my-super-secret-key-12345"
```

### 3️⃣ Run the server
```powershell
# Windows
.\bin\receipt-generator.exe

# Linux/Mac
./bin/receipt-generator
```

You should see:
```
🚀 Receipt Generator API started on port 8080
🔑 API Key authentication enabled
📁 PDF output directory: receipts
🖋️  Font path: assets/NotoSans-Regular.ttf
```

**That's it! Your API is running on `http://localhost:8080`**

---

## 🔐 API Authentication

**Every request needs an API key in the headers:**

```
X-API-Key: your-secret-api-key-here
```

### How to set your API key:

**Option 1: Environment Variable (Recommended for production)**
```powershell
# Windows
$env:API_KEY = "your-production-api-key"
$env:PORT = "8080"

# Linux/Mac
export API_KEY="your-production-api-key"
export PORT="8080"
```

**Option 2: Edit the config (For development)**

Open `config/config.go` and change the default API key:
```go
APIKey: getEnv("API_KEY", "change-this-to-your-key"),
```

⚠️ **Security Tip:** Never commit real API keys to Git! Use environment variables in production.

---

## 🖼️ Logo Support (NEW!)

You can now pass logos in **TWO ways**:

### 1. File Path (Local)
```json
{
  "shop": {
    "logo": "assets/my-logo.png"
  }
}
```

### 2. URL (Remote) - **NEW!**
```json
{
  "shop": {
    "logo": "https://example.com/logo.png"
  }
}
```

**The API will automatically:**
- ✅ Download the logo from the URL
- ✅ Cache it in `receipts/.temp_logos/`
- ✅ Support both PNG and JPEG formats
- ✅ Handle errors gracefully (continues without logo if download fails)

**Supported formats:** PNG, JPEG/JPG

---

## 📡 API Endpoints

### 1. Generate Receipt
**`POST /generate-receipt`**

Generate a PDF receipt from JSON data.

**Headers:**
```
Content-Type: application/json
X-API-Key: your-secret-api-key-here
```

**Request Body:**
```json
{
  "shop": {
    "name": "BibaShop Electronics",
    "address": "Kathmandu Market Plaza, Floor 2",
    "phone": "+977-1-4234567",
    "logo": ""
  },
  "customer": {
    "name": "Rajesh Kumar",
    "contact": "rajesh.kumar@email.com"
  },
  "items": [
    {
      "description": "Samsung Galaxy S23 Ultra 256GB",
      "quantity": 1,
      "unit_price": 145000.00
    },
    {
      "description": "AirPods Pro 2nd Generation",
      "quantity": 2,
      "unit_price": 32500.50
    }
  ],
  "discount": 5000,
  "payment_method": "Credit Card"
}
```

**Success Response (200 OK):**
```
Content-Type: application/pdf
[PDF file bytes - ready to save or display]
```

**Error Responses:**
- `401 Unauthorized` - Missing or invalid API key
- `400 Bad Request` - Invalid JSON or validation failed
- `500 Internal Server Error` - Server error during PDF generation

---

### 2. Health Check
**`GET /health`**

Check if the server is running (no API key needed).

**Response:**
```json
{
  "status": "healthy",
  "service": "receipt-generator",
  "time": "2025-11-03T17:30:00Z"
}
```

---

## 💻 How to Use in Your App

### Example 1: JavaScript/Node.js (Fetch API)

```javascript
async function generateReceipt(receiptData) {
  const response = await fetch('http://localhost:8080/generate-receipt', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'X-API-Key': 'your-secret-api-key-here'
    },
    body: JSON.stringify(receiptData)
  });

  if (!response.ok) {
    throw new Error(`Error: ${response.status} - ${await response.text()}`);
  }

  // Get PDF as blob
  const pdfBlob = await response.blob();
  
  // Save to file or display in browser
  const url = window.URL.createObjectURL(pdfBlob);
  window.open(url); // Opens PDF in new tab
  
  return pdfBlob;
}

// Usage
const receipt = {
  shop: {
    name: "My Store",
    address: "123 Main Street",
    phone: "555-0100",
    logo: ""
  },
  customer: {
    name: "John Doe",
    contact: "john@example.com"
  },
  items: [
    { description: "Product A", quantity: 2, unit_price: 50.00 }
  ],
  discount: 5.00,
  payment_method: "Cash"
};

generateReceipt(receipt);
```

### Example 2: Python (requests library)

```python
import requests

def generate_receipt(receipt_data):
    url = "http://localhost:8080/generate-receipt"
    headers = {
        "Content-Type": "application/json",
        "X-API-Key": "your-secret-api-key-here"
    }
    
    response = requests.post(url, json=receipt_data, headers=headers)
    
    if response.status_code == 200:
        # Save PDF to file
        with open("receipt.pdf", "wb") as f:
            f.write(response.content)
        print("✅ Receipt saved as receipt.pdf")
    else:
        print(f"❌ Error: {response.status_code} - {response.text}")

# Usage
receipt = {
    "shop": {
        "name": "My Store",
        "address": "123 Main Street",
        "phone": "555-0100",
        "logo": ""
    },
    "customer": {
        "name": "Jane Smith",
        "contact": "jane@example.com"
    },
    "items": [
        {"description": "Laptop", "quantity": 1, "unit_price": 50000}
    ],
    "discount": 0,
    "payment_method": "Credit Card"
}

generate_receipt(receipt)
```

### Example 3: PHP (cURL)

```php
<?php
function generateReceipt($receiptData) {
    $url = "http://localhost:8080/generate-receipt";
    
    $headers = [
        "Content-Type: application/json",
        "X-API-Key: your-secret-api-key-here"
    ];
    
    $ch = curl_init($url);
    curl_setopt($ch, CURLOPT_POST, true);
    curl_setopt($ch, CURLOPT_POSTFIELDS, json_encode($receiptData));
    curl_setopt($ch, CURLOPT_HTTPHEADER, $headers);
    curl_setopt($ch, CURLOPT_RETURNTRANSFER, true);
    
    $response = curl_exec($ch);
    $httpCode = curl_getinfo($ch, CURLINFO_HTTP_CODE);
    curl_close($ch);
    
    if ($httpCode === 200) {
        file_put_contents("receipt.pdf", $response);
        echo "✅ Receipt generated successfully!\n";
    } else {
        echo "❌ Error: HTTP $httpCode - $response\n";
    }
}

// Usage
$receipt = [
    "shop" => [
        "name" => "My PHP Store",
        "address" => "456 PHP Avenue",
        "phone" => "555-0200",
        "logo" => ""
    ],
    "customer" => [
        "name" => "Bob Johnson",
        "contact" => "bob@example.com"
    ],
    "items" => [
        ["description" => "PHP Book", "quantity" => 3, "unit_price" => 29.99]
    ],
    "discount" => 10,
    "payment_method" => "PayPal"
];

generateReceipt($receipt);
?>
```

### Example 4: cURL (Command Line)

```powershell
# Create a test receipt JSON file first
echo '{
  "shop": {"name": "Test Shop", "address": "123 St", "phone": "555-0100", "logo": ""},
  "customer": {"name": "Alice", "contact": "alice@example.com"},
  "items": [{"description": "Widget", "quantity": 2, "unit_price": 150.50}],
  "discount": 10,
  "payment_method": "Cash"
}' > test-receipt.json

# Generate receipt
curl.exe -X POST "http://localhost:8080/generate-receipt" `
  -H "Content-Type: application/json" `
  -H "X-API-Key: your-secret-api-key-here" `
  --data @test-receipt.json `
  -o my-receipt.pdf

# Check health
curl.exe http://localhost:8080/health
```

---

## 📋 Request Fields Reference

| Field | Required? | Type | Description | Example |
|-------|-----------|------|-------------|---------|
| `shop.name` | ✅ Yes | string | Your business name | "BibaShop Electronics" |
| `shop.address` | ✅ Yes | string | Business address | "123 Market St, Kathmandu" |
| `shop.phone` | ✅ Yes | string | Contact phone | "+977-1-4234567" |
| `shop.logo` | ❌ No | string | Logo file path OR URL | "assets/logo.png" or "https://cdn.example.com/logo.png" |
| `customer.name` | ❌ No | string | Customer name | "Rajesh Kumar" |
| `customer.contact` | ❌ No | string | Email or phone | "rajesh@email.com" |
| `items` | ✅ Yes | array | List of items (min 1) | See below |
| `items[].description` | ✅ Yes | string | Item name | "Samsung Galaxy S23" |
| `items[].quantity` | ✅ Yes | number | Quantity (> 0) | 2 |
| `items[].unit_price` | ✅ Yes | number | Price per unit (≥ 0) | 145000.00 |
| `discount` | ✅ Yes | number | Discount amount (≥ 0) | 5000 |
| `payment_method` | ✅ Yes | string | How customer paid | "Cash", "Credit Card", "UPI" |

---

## 🎨 What the Receipt Looks Like

The generated PDF includes:

```
┌─────────────────────────────────────────┐
│  [Logo]                                 │
│                                         │
│         BibaShop Electronics            │ ← Bold, 16pt
│    Kathmandu Market Plaza, Floor 2     │
│         Phone: +977-1-4234567          │
├─────────────────────────────────────────┤
│                                         │
│ Receipt No: RCPT-1699012345            │
│ Date: 03-Nov-2025 17:30                │
│ Customer: Rajesh Kumar                 │
│ Contact: rajesh.kumar@email.com        │
│                                         │
├─────────────────────────────────────────┤
│ Description      │Qty│Unit Price│Total │ ← Gray header
├──────────────────┼───┼──────────┼──────┤
│ Samsung Galaxy.. │ 1 │145,000.00│145,..│ ← Wraps long text
│ AirPods Pro 2nd  │ 2 │ 32,500.50│ 65,..│
├─────────────────────────────────────────┤
│                      Subtotal│212,501.00│
│                     VAT (13%)│ 27,625.13│
│                     Discount │ -5,000.00│
│                  Grand Total │235,126.13│ ← Bold + gray bg
├─────────────────────────────────────────┤
│ Payment Method: Credit Card             │
├─────────────────────────────────────────┤
│       Thank you for shopping!           │
│  smartbill.bibash.info.np               │
└─────────────────────────────────────────┘
```

**Features:**
- ✅ Auto-calculates subtotal, 13% VAT, and grand total
- ✅ Long item descriptions wrap automatically
- ✅ Alternating row colors for easy reading
- ✅ Professional formatting with right-aligned numbers
- ✅ Optional logo support (PNG format)

---

## 🛠️ Running in Production

### Using Environment Variables

```powershell
# Set configuration
$env:API_KEY = "prod-super-secret-key-xyz789"
$env:PORT = "8080"
$env:OUTPUT_DIR = "receipts"
$env:FONT_PATH = "assets/NotoSans-Regular.ttf"

# Run the server
.\bin\receipt-generator.exe
```

### Using Docker 🐳

**Build:**
```bash
docker build -t receipt-generator:latest .
```

**Run:**
```bash
docker run -d \
  -p 8080:8080 \
  -e API_KEY=your-production-key \
  -e PORT=8080 \
  -v $(pwd)/receipts:/root/receipts \
  receipt-generator:latest
```

**Docker Compose:**
```yaml
version: '3.8'
services:
  receipt-api:
    build: .
    ports:
      - "8080:8080"
    environment:
      - API_KEY=your-production-key
      - PORT=8080
    volumes:
      - ./receipts:/root/receipts
```

### Using Makefile

```bash
make build      # Build the binary
make run        # Run the server
make test       # Run tests
make clean      # Clean artifacts
```

---

## 🧪 Testing

### Run All Tests
```powershell
go test -v ./...
```

### Run Tests with Coverage
```powershell
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

### Using Makefile
```bash
make test              # Run all tests
make test-coverage     # Generate coverage report
```

**Expected output:**
```
✅ pkg/validator.TestValidateReceiptRequest - PASS
✅ internal/models.TestReceiptCalculation - PASS
```

---

## ❌ Common Errors & Solutions

| Error | Cause | Solution |
|-------|-------|----------|
| `401 Unauthorized - Missing API key` | No `X-API-Key` header | Add the header to your request |
| `401 Unauthorized - Invalid API key` | Wrong API key | Check your API key matches server config |
| `400 Bad Request - shop name is required` | Missing required field | Check all required fields in JSON |
| `400 Bad Request - quantity must be positive` | Quantity ≤ 0 | Set quantity to at least 1 |
| `500 Internal Server Error` | PDF generation failed | Check logs, verify font file exists |

---

## 📁 Project Structure

```
receipt-generator/
├── main.go              # API server + PDF generation logic
├── main_test.go         # Unit tests
├── README.md            # This file
├── go.mod               # Go dependencies
├── assets/
│   ├── NotoSans-Regular.ttf  # Font for PDF (required!)
│   └── sample_request2.json  # Example request
└── receipts/            # Generated PDFs (auto-created)
```

---

## 🔧 Configuration

Edit these values in `main.go` or use environment variables:

| Setting | Environment Variable | Default | Description |
|---------|---------------------|---------|-------------|
| API Key | `API_KEY` | `"your-secret-api-key-here"` | Authentication key |
| Port | `PORT` | `"8080"` | Server port |
| VAT Rate | - | `13%` | Tax rate (edit in code) |

---

## 🚀 Next Steps & Enhancements

Want to extend this API? Here are some ideas:

- [ ] 📧 Email receipts automatically
- [ ] 🔗 Add QR code for payment verification
- [ ] 🎨 Support multiple receipt templates/themes
- [ ] 💾 Store receipt history in database
- [ ] 🌍 Multi-currency support
- [ ] 🖼️ Watermark support (PAID, COPY, etc.)
- [ ] 📊 Analytics dashboard for receipts generated

---

## 📞 Support & Contact

**Found a bug?** Open an issue on GitHub

**Need help integrating?** Contact: info@bibash.info.np

**Website:** smartbill.bibash.info.np

---

## 📄 License

This project is provided as-is for demonstration and commercial use.

---

**Made with ❤️ for developers who need simple receipt generation**
