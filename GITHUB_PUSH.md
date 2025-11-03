# 📤 GitHub Push Guide

Follow these steps to push this project to GitHub.

---

## ✅ Pre-Push Checklist

Before pushing, verify:

- [x] All tests pass (`go test ./...`)
- [x] Code is formatted (`go fmt ./...`)
- [x] No vet warnings (`go vet ./...`)
- [x] Dependencies are tidy (`go mod tidy`)
- [x] Test PDFs cleaned from `receipts/`
- [x] `.gitignore` configured correctly
- [x] Documentation complete

---

## 🚀 Push to GitHub

### Step 1: Initialize Git (if not done)
```bash
git init
```

### Step 2: Add All Files
```bash
git add .
```

### Step 3: Check What's Being Committed
```bash
git status
```

**Should see:**
```
On branch main
Untracked files:
  .gitignore
  ARCHITECTURE.md
  CONTRIBUTING.md
  Dockerfile
  LICENSE
  Makefile
  README.md
  QUICKSTART.md
  assets/
  cmd/
  config/
  go.mod
  go.sum
  internal/
  pkg/
  receipts/
```

**Should NOT see:**
- ❌ `bin/` directory
- ❌ `*.exe` files
- ❌ `*.pdf` files
- ❌ `.env` files

### Step 4: Make Initial Commit
```bash
git commit -m "Initial commit: Receipt Generator API with modular architecture"
```

### Step 5: Create GitHub Repository

1. Go to https://github.com/new
2. **Repository name:** `receipt-generator`
3. **Description:** `A modern REST API that generates professional PDF receipts with logo support`
4. **Visibility:** Public or Private
5. **DO NOT** initialize with README (we already have one)
6. Click **"Create repository"**

### Step 6: Link and Push
```bash
# Add remote (replace YOUR_USERNAME)
git remote add origin https://github.com/YOUR_USERNAME/receipt-generator.git

# Push to GitHub
git branch -M main
git push -u origin main
```

---

## 🎯 Alternative: Using GitHub Desktop

1. Open **GitHub Desktop**
2. Click **"Add an Existing Repository"**
3. Choose this folder
4. Click **"Publish repository"**
5. Set name and visibility
6. Click **"Publish Repository"**

---

## 📋 Recommended Repository Settings

After pushing, configure these on GitHub:

### About Section
- **Description:** `Modern REST API for generating professional PDF receipts`
- **Website:** `https://smartbill.bibash.info.np` (if applicable)
- **Topics:** `go` `golang` `pdf` `receipt` `api` `rest-api` `pdf-generation`

### Branch Protection (Optional)
Settings → Branches → Add rule:
- Branch name pattern: `main`
- ✅ Require pull request reviews
- ✅ Require status checks to pass

### Secrets (for CI/CD)
Settings → Secrets and variables → Actions:
- Add `API_KEY` for automated tests

---

## 🔄 Future Updates

After the initial push, use this workflow:

```bash
# 1. Make changes

# 2. Check status
git status

# 3. Stage changes
git add .

# 4. Commit with meaningful message
git commit -m "Add feature: QR code support"

# 5. Push
git push
```

---

## 📝 Commit Message Guidelines

**Good:**
```
Add logo URL caching feature
Fix VAT calculation for edge cases
Update README with Docker instructions
Remove unused dependencies
```

**Bad:**
```
updates
fixed stuff
changes
wip
```

**Format:**
```
<type>: <description>

[optional body]

[optional footer]
```

**Types:**
- `feat:` - New feature
- `fix:` - Bug fix
- `docs:` - Documentation
- `refactor:` - Code refactoring
- `test:` - Adding tests
- `chore:` - Maintenance

---

## 🏷️ Creating Releases

### Tag a Version
```bash
git tag -a v1.0.0 -m "Release version 1.0.0"
git push origin v1.0.0
```

### Create Release on GitHub
1. Go to repository → Releases
2. Click **"Create a new release"**
3. Choose tag `v1.0.0`
4. Title: `v1.0.0 - Initial Release`
5. Describe changes
6. Click **"Publish release"**

---

## 🛡️ .gitignore Verification

Ensure these are **NOT** tracked:

```bash
git check-ignore -v bin/receipt-generator.exe
git check-ignore -v receipts/*.pdf
git check-ignore -v .env
```

Each should show: `✓ ignored`

---

## 🎨 Add GitHub Badges (Optional)

Add to top of README.md:

```markdown
[![Go Version](https://img.shields.io/badge/Go-1.24-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](CONTRIBUTING.md)
```

---

## ✅ Post-Push Verification

After pushing, check on GitHub:

1. ✅ All files present
2. ✅ README renders correctly
3. ✅ No sensitive data exposed
4. ✅ .gitignore working (no bin/, .env, etc.)
5. ✅ License file present
6. ✅ Images/logos display

---

## 🚨 Troubleshooting

### "Authentication failed"
```bash
# Use personal access token
git remote set-url origin https://YOUR_TOKEN@github.com/USERNAME/receipt-generator.git
```

### "Permission denied (publickey)"
```bash
# Add SSH key to GitHub
ssh-keygen -t ed25519 -C "your_email@example.com"
# Add to GitHub: Settings → SSH Keys
```

### "Large files detected"
```bash
# Remove from history
git filter-branch --force --index-filter \
  "git rm --cached --ignore-unmatch PATH_TO_FILE" \
  --prune-empty --tag-name-filter cat -- --all
```

---

## 📞 Need Help?

- 📖 [GitHub Docs](https://docs.github.com)
- 💬 [Git Tutorial](https://git-scm.com/docs/gittutorial)
- 📧 Email: info@bibash.info.np

---

**Ready to push!** 🎉 Your code is clean and production-ready!
