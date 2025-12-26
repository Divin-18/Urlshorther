# LinkSnip - URL Shortener

A modern URL shortener application built with **React** (frontend), **Golang** (backend), and **PostgreSQL** (database).

![URL Shortener](https://img.shields.io/badge/Stack-React%20%2B%20Go%20%2B%20PostgreSQL-blue)

## 🚀 Features

- **Shorten URLs** - Transform long URLs into short, memorable links
- **Click Analytics** - Track how many times each link is clicked
- **Copy to Clipboard** - One-click copying of shortened URLs
- **Delete Links** - Remove links you no longer need
- **Modern UI** - Beautiful dark theme with glassmorphism effects
- **Responsive Design** - Works on desktop and mobile devices

## 📁 Project Structure

```
Urlshorther/
├── backend/                 # Golang API Server
│   ├── main.go             # Entry point
│   ├── go.mod              # Go modules
│   ├── .env                # Environment variables
│   ├── database/
│   │   └── database.go     # PostgreSQL connection
│   ├── handlers/
│   │   └── url_handler.go  # HTTP handlers
│   ├── models/
│   │   └── url.go          # Data models
│   └── utils/
│       └── shortcode.go    # Short code generator
│
└── frontend/               # React Application
    ├── index.html
    ├── package.json
    ├── vite.config.js
    └── src/
        ├── main.jsx
        ├── App.jsx         # Main component
        ├── App.css         # Component styles
        └── index.css       # Global styles
```

## 🛠️ Prerequisites

- **Go** 1.21 or higher
- **Node.js** 18 or higher
- **PostgreSQL** 14 or higher

## 📦 Database Setup

1. Install PostgreSQL if not already installed
2. Create the database:

```sql
CREATE DATABASE urlshortener;
```

3. Update the `.env` file in the backend folder with your PostgreSQL credentials:

```env
DATABASE_URL=postgres://username:password@localhost:5432/urlshortener?sslmode=disable
PORT=8080
BASE_URL=http://localhost:8080
```

## 🚀 Running the Application

### Backend (Go)

```bash
cd backend

# Download dependencies
go mod tidy

# Run the server
go run main.go
```

The API will be available at `http://localhost:8080`

### Frontend (React)

```bash
cd frontend

# Install dependencies (if not already installed)
npm install

# Run the development server
npm run dev
```

The frontend will be available at `http://localhost:5173`

## 🔌 API Endpoints

| Method | Endpoint           | Description              |
| ------ | ------------------ | ------------------------ |
| POST   | `/api/shorten`     | Create a shortened URL   |
| GET    | `/api/urls`        | Get all URLs             |
| GET    | `/api/stats/:code` | Get URL statistics       |
| DELETE | `/api/urls/:code`  | Delete a URL             |
| GET    | `/:code`           | Redirect to original URL |
| GET    | `/health`          | Health check             |

### Example Request

**Shorten URL:**

```bash
curl -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://www.example.com/very/long/url/here"}'
```

**Response:**

```json
{
  "short_url": "http://localhost:8080/abc123",
  "short_code": "abc123",
  "original_url": "https://www.example.com/very/long/url/here"
}
```

## 🎨 Tech Stack

### Frontend

- **React 18** - UI library
- **Vite** - Build tool
- **CSS3** - Styling with modern features

### Backend

- **Go 1.21** - Programming language
- **Gin** - Web framework
- **pgx** - PostgreSQL driver

### Database

- **PostgreSQL** - Relational database

## 📝 License

MIT License
