# My Todos - Full-Stack Todo Application

A modern, production-ready todo application built with React, TypeScript, Go, and PostgreSQL. Features a beautiful glassmorphism UI, JWT authentication, file attachments, and advanced filtering capabilities.

![License](https://img.shields.io/badge/license-MIT-blue.svg)
![Go Version](https://img.shields.io/badge/go-1.21+-00ADD8.svg)
![Node Version](https://img.shields.io/badge/node-20+-339933.svg)

## 📸 Screenshots

### Todo List
![Todo List](screenshots/todos.png)

### Create New Todo
![New Todo](screenshots/new-todo.png)

### Category Management
![Categories](screenshots/categories.png)

## ✨ Features

### Core Functionality
- 🔐 **JWT Authentication** - Secure login with access and refresh tokens
- ✅ **Todo Management** - Create, read, update, delete todos with status tracking
- 🏷️ **Categories** - Organize todos with color-coded categories
- 📎 **File Attachments** - Upload, download, and delete files (supports local and S3 storage)
- 🔍 **Advanced Filtering** - Filter by status, priority, category, and search
- 📅 **Due Dates** - Track deadlines with automatic completion detection

### User Experience
- 🎨 **Modern Glassmorphism UI** - Beautiful, responsive design with smooth animations
- 🖱️ **Drag & Drop** - Drag and drop files for easy uploads
- ⚡ **Real-time Updates** - Instant UI updates with RTK Query
- 📱 **Responsive Design** - Works seamlessly on desktop and mobile

### Technical Features
- 🏗️ **Hexagonal Architecture** - Clean, maintainable backend structure
- 📝 **Comprehensive Logging** - API and error logs with automatic rotation
- 🛡️ **Rate Limiting** - 100 requests/second per IP
- 🔄 **CORS Support** - Configurable cross-origin requests
- 🚀 **Production Ready** - Graceful shutdown, connection pooling, error handling

## 🛠️ Tech Stack

### Backend
- **Go 1.21+** - High-performance backend
- **Gin** - Web framework
- **PostgreSQL 18** - Database
- **SQLc** - Type-safe SQL queries
- **JWT** - Authentication
- **AWS SDK** - S3 file storage

### Frontend
- **React 18** - UI library
- **TypeScript** - Type safety
- **Redux Toolkit** - State management
- **RTK Query** - Data fetching
- **Shadcn/ui** - UI components
- **Tailwind CSS** - Styling
- **Vite** - Build tool

## 📋 Prerequisites

- Go 1.21 or higher
- Node.js 20 or higher
- Docker and Docker Compose
- PostgreSQL 18 (via Docker)
- Make (optional, for convenience commands)

## 🚀 Quick Start

### 1. Clone the Repository

```bash
git clone <repository-url>
cd sample_one
```

### 2. Start PostgreSQL Database

```bash
docker start bfd6639eafe8
# Or if container doesn't exist:
docker run -d --name postgres \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=1234 \
  -e POSTGRES_DB=todo_app \
  -p 5434:5432 \
  postgres:18
```

### 3. Setup Backend

```bash
cd backend
cp .env.example .env
# Edit .env with your configuration

# Run migrations
go run cmd/api/main.go migrate

# Start backend server
go run cmd/api/main.go
```

Backend will be available at `http://localhost:8080`

### 4. Setup Frontend

```bash
cd frontend
npm install
npm run dev
```

Frontend will be available at `http://localhost:5173`

### 5. Login

Use the test account:
- **Email:** test@example.com
- **Password:** password123

## 📁 Project Structure

```
.
├── backend/
│   ├── cmd/api/              # Application entry point
│   ├── internal/
│   │   ├── domain/           # Business entities & validation
│   │   ├── ports/            # Interface definitions
│   │   ├── adapters/         # External implementations
│   │   │   ├── http/         # HTTP handlers & middleware
│   │   │   ├── repositories/ # Database implementations
│   │   │   └── services/     # External services (JWT, storage)
│   │   └── usecases/         # Application business logic
│   └── db/
│       ├── migrations/       # SQL migrations
│       ├── queries/          # SQLc queries
│       └── sqlc/             # Generated type-safe code
├── frontend/
│   └── src/
│       ├── components/       # React components
│       ├── features/         # Feature modules (auth, todos, categories)
│       ├── pages/            # Page components
│       └── store/            # Redux store
├── storage/
│   ├── api-logs/             # Application logs
│   └── uploads/              # File uploads
└── builds/
    ├── dev/                  # Development builds
    ├── sandbox/              # Sandbox builds
    ├── demo/                 # Demo builds
    └── prod/                 # Production builds
```

## 🔧 Configuration

### Backend Environment Variables

Create `backend/.env`:

```env
# Database
DB_HOST=localhost
DB_PORT=5434
DB_USER=postgres
DB_PASSWORD=1234
DB_NAME=todo_app
DB_SSLMODE=disable

# JWT
JWT_SECRET=your-secret-key-change-in-production
JWT_ACCESS_EXPIRY=15m
JWT_REFRESH_EXPIRY=168h

# Server
SERVER_PORT=8080

# Storage (local or s3)
STORAGE_TYPE=local
UPLOAD_DIR=../storage/uploads
MAX_UPLOAD_SIZE=10485760

# S3 (for production)
AWS_REGION=us-east-1
AWS_BUCKET=todo-app-attachments
```

### Frontend Environment Variables

Create `frontend/.env`:

```env
VITE_API_URL=http://localhost:8080
```

## 📚 API Documentation

### Authentication

- `POST /api/auth/register` - Register new user
- `POST /api/auth/login` - Login user
- `POST /api/auth/refresh` - Refresh access token
- `POST /api/auth/logout` - Logout user

### Todos

- `GET /api/todos` - List todos (with filters)
- `POST /api/todos` - Create todo
- `GET /api/todos/:id` - Get todo
- `PUT /api/todos/:id` - Update todo
- `DELETE /api/todos/:id` - Delete todo

### Categories

- `GET /api/categories` - List categories
- `POST /api/categories` - Create category
- `PUT /api/categories/:id` - Update category
- `DELETE /api/categories/:id` - Delete category

### Attachments

- `POST /api/todos/:id/attachments` - Upload attachment
- `GET /api/todos/:id/attachments` - List attachments
- `GET /api/attachments/:id` - Download attachment
- `DELETE /api/attachments/:id` - Delete attachment

### Health

- `GET /api/health` - Health check

## 🧪 Testing

### Backend

```bash
cd backend
go test ./...
go vet ./...
golangci-lint run ./...
```

### Frontend

```bash
cd frontend
npm run lint
npm run type-check
npm run build
```

## 🏗️ Building for Production

### Backend

```bash
cd backend
go build -o ../builds/prod/todo-api ./cmd/api
```

### Frontend

```bash
cd frontend
npm run build
# Output will be in frontend/dist/
```

## 🚢 Deployment

### Using Docker

```bash
# Start PostgreSQL
docker start bfd6639eafe8

# Run backend
cd backend
go run cmd/api/main.go

# Serve frontend (use nginx or similar)
cd frontend/dist
```

### Environment-Specific Builds

The project includes deployment scripts for different environments:

```bash
# Development
bash builds/dev/deployfull.sh

# Production
bash builds/prod/deployfull.sh
```

## 📊 Logging

Logs are stored in `storage/api-logs/`:
- `api_YYYY-MM-DD_NNN.log` - API request logs (1000 lines per file)
- `error_YYYY-MM-DD_NNN.log` - Error logs with stack traces (100 lines per file)

Logs rotate automatically based on line count and date.

## 🔒 Security Features

- JWT-based authentication with refresh tokens
- Password hashing with bcrypt
- Rate limiting (100 requests/second per IP)
- CORS configuration
- SQL injection prevention (parameterized queries)
- Input validation
- Secure file upload handling

## 🤝 Contributing

Contributions are welcome! Please follow these steps:

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 👥 Authors

- Dhruv Joshi - Initial work

## 🙏 Acknowledgments

- [Gin](https://github.com/gin-gonic/gin) - Web framework
- [SQLc](https://github.com/sqlc-dev/sqlc) - SQL compiler
- [Shadcn/ui](https://ui.shadcn.com/) - UI components
- [Redux Toolkit](https://redux-toolkit.js.org/) - State management

## 📞 Support

For support, email dhruv.imsd@gmail.com or open an issue in the repository.

## 🗺️ Roadmap

- [ ] Email notifications
- [ ] Todo sharing and collaboration
- [ ] Mobile app (React Native)
- [ ] Dark/Light theme toggle
- [ ] Export todos to PDF/CSV
- [ ] Recurring todos
- [ ] Todo templates

---

Made with ❤️ using Go and React
