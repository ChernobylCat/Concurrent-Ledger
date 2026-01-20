# Concurrent-Ledger

> **ACID Ledger** - High-concurrency financial ledger system with strict double-entry accounting guarantees.

---

**Concurrent-Ledger** (formerly Chrono Cluster) is a fullstack web application featuring a Go backend API and Next.js frontend. It demonstrates best practices for building modern web applications with type-safe APIs and atomic transactions.

## 🛠️ Tech Stack

### Backend (Go)
| Technology   | Purpose             |
|--------------|---------------------|
| `Go 1.23+`   | Language            |
| `echo/v4`    | Web framework       |
| `go-sqlite3` | Database (Embedded) |
| `decimal`    | High-precision math |

### Frontend (Next.js)
| Technology   | Purpose         |
|--------------|-----------------|
| Next.js      | React framework |
| TypeScript   | Type safety     |
| Tailwind CSS | Styling         |

## 📁 Project Structure

```
Concurrent-Ledger/
├── backend/              # Go API server
│   ├── main.go
│   ├── handlers/
│   └── ...
├── frontend/             # Next.js app
│   ├── app/
│   ├── components/
│   └── ...
├── go.mod
└── go.sum
```

## 🚀 Getting Started

### Backend
```bash
cd backend
go run .
```

### Frontend
```bash
cd frontend
npm install
npm run dev
```

## 📄 License
MIT
