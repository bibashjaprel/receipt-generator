# Contributing to Receipt Generator API

Thank you for considering contributing to this project! 🎉

## 🚀 Quick Start for Contributors

1. **Fork** the repository
2. **Clone** your fork:
   ```bash
   git clone https://github.com/YOUR_USERNAME/receipt-generator.git
   cd receipt-generator
   ```
3. **Create a branch**:
   ```bash
   git checkout -b feature/your-feature-name
   ```

## 🛠️ Development Setup

### Prerequisites
- Go 1.24 or higher
- Git

### Install Dependencies
```bash
go mod download
```

### Run Tests
```bash
# All tests
go test ./...

# With coverage
go test -cover ./...

# Specific package
go test ./pkg/validator -v
```

### Build and Run
```bash
# Build
go build -o bin/receipt-generator ./cmd/server

# Run
export API_KEY="test-key"
./bin/receipt-generator
```

## 📝 Code Guidelines

### Style
- Follow standard Go formatting (`gofmt`)
- Run `go vet` before committing
- Keep functions small and focused
- Use meaningful variable names

### Testing
- Write tests for all new features
- Maintain or improve test coverage
- Use table-driven tests when possible
- Test edge cases and error conditions

### Commits
- Use clear, descriptive commit messages
- Start with a verb: "Add", "Fix", "Update", "Remove"
- Reference issues when applicable

**Good examples:**
```
Add logo caching for remote URLs
Fix VAT calculation rounding error
Update README with Docker instructions
```

**Bad examples:**
```
changes
fix bug
updated stuff
```

## 🐛 Reporting Bugs

**Before submitting:**
1. Check if the bug is already reported
2. Test with the latest version

**Include in your report:**
- Go version (`go version`)
- Operating system
- Steps to reproduce
- Expected vs actual behavior
- Error messages or logs

## 💡 Suggesting Features

We love new ideas! When suggesting features:

1. **Check existing issues** - Maybe it's already planned
2. **Explain the use case** - Why is this needed?
3. **Provide examples** - Show how it would work
4. **Consider alternatives** - Are there other ways to solve this?

## 🔍 Pull Request Process

### Before Submitting
- [ ] Code follows project style
- [ ] All tests pass (`go test ./...`)
- [ ] Added tests for new features
- [ ] Updated documentation if needed
- [ ] No unnecessary comments or debug code
- [ ] Commit messages are clear

### PR Description Should Include
- **What** - What does this PR do?
- **Why** - Why is this change needed?
- **How** - How does it work?
- **Testing** - How was it tested?

### Example PR Template
```markdown
## Description
Adds support for QR code generation on receipts

## Motivation
Many users requested the ability to add QR codes for payment links

## Changes
- Added `qrcode` package dependency
- Implemented QR generation in `internal/pdf/generator.go`
- Added validation for QR data
- Updated tests

## Testing
- [ ] Unit tests added
- [ ] Manual testing with various QR sizes
- [ ] Tested on Windows, Linux, macOS
```

## 🎯 Good First Issues

New to the project? Look for issues tagged with:
- `good first issue` - Easy wins for beginners
- `help wanted` - We need your expertise!
- `documentation` - Improve docs

## 🏗️ Architecture Guidelines

See [ARCHITECTURE.md](ARCHITECTURE.md) for detailed design patterns.

**Key principles:**
- Keep `internal/` packages focused and decoupled
- Put reusable code in `pkg/`
- Models should be simple data structures
- Business logic goes in models or handlers
- PDF logic stays in `internal/pdf/`

## 📚 Documentation

Update documentation when you:
- Add new API endpoints
- Change request/response formats
- Add configuration options
- Modify behavior

**Files to update:**
- `README.md` - User-facing features
- `ARCHITECTURE.md` - Design decisions
- `QUICKSTART.md` - Tutorial changes
- Code comments - Complex logic

## ⚡ Performance Considerations

When contributing:
- Avoid unnecessary allocations
- Use buffered I/O for large files
- Cache expensive operations
- Profile before optimizing
- Document performance-critical code

## 🔐 Security

**Never commit:**
- API keys or secrets
- Personal data
- Credentials
- `.env` files with real values

**Do:**
- Use environment variables
- Validate all inputs
- Sanitize file paths
- Check for injection attacks

## 📞 Questions?

- 💬 **Discussions**: Ask in GitHub Discussions
- 🐛 **Bugs**: Open an issue
- 📧 **Email**: info@bibash.info.np

## 📜 License

By contributing, you agree that your contributions will be licensed under the MIT License.

---

**Thank you for making this project better!** 🙏
