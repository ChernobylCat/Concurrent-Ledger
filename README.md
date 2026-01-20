# Chrono Cluster - Fullstack Application

> ⚡ **Go + Next.js Fullstack** - A production-ready fullstack application template with Go backend and Next.js frontend.

## 📋 Overview

Chrono Cluster is a fullstack web application featuring a Go backend API and Next.js frontend. It demonstrates best practices for building modern web applications with type-safe APIs.

---

## 🛠️ Tech Stack

### Backend (Go)
| Technology | Purpose |
|------------|---------|
| `echo/v4` | Web framework |
| `go-sqlite3` | Database |
| `go-redis/v9` | Caching |
| `pq` | PostgreSQL driver |

### Frontend (Next.js)
| Technology | Purpose |
|------------|---------|
| Next.js | React framework |
| TypeScript | Type safety |
| Tailwind CSS | Styling |

---

## 📁 Project Structure

```
chrono-cluster/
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

---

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

---

## 📄 License
MIT
