# 🚀 Quick Start Guide

Get the Receipt Generator API running in 5 minutes!

---

## ⚡ Option 1: Quick Local Run

```bash
# 1. Clone the repository
git clone https://github.com/bibashjaprel/receipt-generator.git
cd receipt-generator

# 2. Build
go build -o bin/receipt-generator ./cmd/server

# 3. Set API key and run
export API_KEY="my-secret-key"
./bin/receipt-generator
```

**Server running at:** `http://localhost:8080` ✅

---

## 🐳 Option 2: Docker (Recommended)

```bash
# Build image
docker build -t receipt-api .

# Run container
docker run -p 8080:8080 -e API_KEY=my-secret-key receipt-api
```

---

## 🧪 Test It Out

### 1. Health Check
```bash
curl http://localhost:8080/health
```

Expected response:
```json
{"status": "healthy"}
```

### 2. Generate Your First Receipt

Create `request.json`:
```json
{
  "shop": {
    "name": "Coffee Shop",
    "address": "123 Main Street, City",
    "phone": "+1-555-0100",
    "logo": "assets/logo.png"
  },
  "customer": {
    "name": "John Doe",
    "contact": "john@example.com"
  },
  "items": [
    {
      "description": "Cappuccino",
      "quantity": 2,
      "unit_price": 4.50
    },
    {
      "description": "Croissant",
      "quantity": 1,
      "unit_price": 3.00
    }
  ],
  "discount": 1.00,
  "payment_method": "Credit Card"
}
```

**On Windows (PowerShell):**
```powershell
$headers = @{
    "Content-Type" = "application/json"
    "X-API-Key" = "my-secret-key"
}
Invoke-WebRequest -Uri http://localhost:8080/generate-receipt `
  -Method POST `
  -Headers $headers `
  -InFile request.json `
  -OutFile receipt.pdf
```

**On Linux/Mac:**
```bash
curl -X POST http://localhost:8080/generate-receipt \
  -H "Content-Type: application/json" \
  -H "X-API-Key: my-secret-key" \
  -d @request.json \
  -o receipt.pdf
```

**Open `receipt.pdf`** - You should see a professionally formatted receipt! 🎉

---

## 🖼️ Using Logo URLs

Want to use a logo from the internet? Just use a URL:

```json
{
  "shop": {
    "name": "My Shop",
    "logo": "https://example.com/logo.png"
  }
}
```

The API automatically downloads and caches it!

---

## 🔧 Configuration

Set these environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `API_KEY` | `your-secret-api-key-here` | **Required** - Your API key |
| `PORT` | `8080` | Server port |
| `OUTPUT_DIR` | `receipts` | Where PDFs are saved |
| `FONT_PATH` | `assets/NotoSans-Regular.ttf` | Font file |

**Example:**
```bash
export API_KEY="super-secret-key"
export PORT="3000"
./bin/receipt-generator
```

---

## 🧪 Running Tests

```bash
# All tests
go test ./...

# With coverage
go test -cover ./...

# Verbose output
go test -v ./...
```

---

## 📝 Development Workflow

```bash
# 1. Make changes to code

# 2. Format code
go fmt ./...

# 3. Check for issues
go vet ./...

# 4. Run tests
go test ./...

# 5. Build
go build -o bin/receipt-generator ./cmd/server

# 6. Test manually
./bin/receipt-generator
```

---

## 🐛 Common Issues

### "Permission denied" on Linux/Mac
```bash
chmod +x bin/receipt-generator
```

### "API key required"
Set the `X-API-Key` header in your request:
```bash
-H "X-API-Key: your-key-here"
```

### "Font not found"
Make sure `assets/NotoSans-Regular.ttf` exists, or set `FONT_PATH`:
```bash
export FONT_PATH="/path/to/your/font.ttf"
```

### Logo not showing
- Check the file path is correct
- For URLs, ensure the image is publicly accessible
- Supported formats: PNG, JPEG

### Port already in use
Change the port:
```bash
export PORT="9000"
./bin/receipt-generator
```

---

## 📚 Next Steps

- 📖 Read [ARCHITECTURE.md](ARCHITECTURE.md) to understand the code structure
- 🤝 Check [CONTRIBUTING.md](CONTRIBUTING.md) to contribute
- 📘 See full API docs in [README.md](README.md)

---

## 💡 Tips

1. **Use Docker** for consistent environments
2. **Set strong API keys** in production
3. **Keep fonts in assets/** for portability
4. **Monitor `receipts/` directory** size (PDFs accumulate)
5. **Use `.env` files** for environment variables (gitignored)

---

## 🎯 Real-World Examples

### E-commerce Integration (Node.js)
```javascript
const axios = require('axios');
const fs = require('fs');

async function generateReceipt(orderData) {
  const response = await axios.post(
    'http://localhost:8080/generate-receipt',
    orderData,
    {
      headers: { 'X-API-Key': process.env.RECEIPT_API_KEY },
      responseType: 'arraybuffer'
    }
  );
  
  fs.writeFileSync(`receipt-${Date.now()}.pdf`, response.data);
}
```

### Python POS System
```python
import requests
import os

def create_receipt(data):
    response = requests.post(
        'http://localhost:8080/generate-receipt',
        json=data,
        headers={'X-API-Key': os.getenv('RECEIPT_API_KEY')}
    )
    
    with open(f'receipt-{int(time.time())}.pdf', 'wb') as f:
        f.write(response.content)
```

---

**You're all set!** 🚀 Happy coding!
