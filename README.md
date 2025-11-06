# RESTful API - Production-Ready Go REST API

A production-ready RESTful API built with Go, demonstrating modern best practices for authentication, authorization, logging, rate limiting, and containerization.

## Features

- 🔐 **JWT Authentication** - Access and refresh token flow
- 🛡️ **Role-Based Access Control (RBAC)** - User and admin roles
- 📊 **Structured JSON Logging** - Request tracing with correlation IDs
- 🚦 **Rate Limiting** - Per-IP and per-user token bucket implementation
- 🐳 **Docker & Podman Support** - Multi-stage builds for minimal images
- ⚡ **CI/CD Pipeline** - GitHub Actions for automated testing and deployment
- 🧪 **Comprehensive Testing** - Unit and integration tests
- 📈 **Health & Metrics** - Ready for monitoring and observability

## Tech Stack

- **Go 1.21+**
- **Chi Router** - Lightweight, composable HTTP router
- **Zerolog** - High-performance structured logging
- **JWT** - Secure token-based authentication
- **Bcrypt** - Password hashing
- **In-memory stores** - Easy to swap for Redis/Postgres

## Quick Start

### Prerequisites

- Go 1.21 or higher
- Docker/Podman (optional)
- Build tools (choose one):
  - **GNU Make** (Linux/Mac/Windows with MinGW or WSL)
  - **nmake** (Windows with Visual Studio 2022)
  - **PowerShell** (Windows - `build.ps1` script included)

### Local Development

1. Clone the repository:
```bash
git clone https://github.com/yourusername/restful-api.git
cd restful-api
```

2. Copy the environment example:
```bash
cp .env.example .env
```

3. Install dependencies:
```bash
go mod download
```

4. Run the server:
```bash
go run cmd/server/main.go
```

Or using Make:
```bash
# GNU Make (Linux/Mac/Windows with MinGW)
make run

# nmake (Windows with Visual Studio)
# First open "Developer Command Prompt for VS 2022"
nmake run
```

Or using PowerShell script (Windows):
```powershell
.\build.ps1 run
```

The server will start on `http://localhost:8080` (configurable via PORT env var).

## API Endpoints

### Authentication

- `POST /api/v1/auth/register` - Register a new user
- `POST /api/v1/auth/login` - Login and receive tokens
- `POST /api/v1/auth/refresh` - Refresh access token
- `POST /api/v1/auth/logout` - Logout and revoke refresh token

### User

- `GET /api/v1/users/me` - Get current user info (authenticated)

### Admin

- `GET /api/v1/admin/users` - List all users (admin only)
- `PUT /api/v1/admin/users/{id}/role` - Update user role (admin only)

### Protected Resources

- `GET /api/v1/data/metrics` - Sample protected endpoint (authenticated)

### Health

- `GET /healthz` - Health check endpoint

## Usage Examples

### Register a new user
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "securepassword123"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "securepassword123"
  }'
```

### Access protected endpoint
```bash
curl -X GET http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

## Docker

### Build and run with Docker
```bash
docker build -t restful-api .
docker run -p 8080:8080 --env-file .env restful-api
```

### Build and run with Podman
```bash
podman build -t restful-api -f Podmanfile .
podman run -p 8080:8080 --env-file .env restful-api
```

## Development

### Run tests
```bash
# Using Go directly
go test ./... -v

# Using Make (Linux/Mac)
make test

# Using PowerShell (Windows)
.\build.ps1 test
```

### Run linter
```bash
# Using Make (Linux/Mac)
make lint

# Using PowerShell (Windows)
.\build.ps1 lint
```

### Build binary
```bash
# Using Go directly
go build -o bin/server cmd/server/main.go

# Using GNU Make (Linux/Mac/Windows with MinGW)
make build

# Using nmake (Windows with Visual Studio)
# Open "Developer Command Prompt for VS 2022" and run:
nmake build

# Using PowerShell (Windows)
.\build.ps1 build
```

## Build Tools

This project supports three build systems for maximum compatibility:

### 1. GNU Make (Cross-platform)
Works on Linux, Mac, and Windows (with MinGW, Cygwin, or WSL).

```bash
make help          # Show all available targets
make build         # Build the binary
make test          # Run tests
make lint          # Run linter
make all           # Run all checks and build
```

### 2. nmake (Windows with Visual Studio)
The Makefile is fully compatible with Microsoft's nmake. You can use it in two ways:

**Option A: Use the included build.bat wrapper (easiest)**
```cmd
build.bat help     # Show all available targets
build.bat build    # Build the binary
build.bat test     # Run tests
build.bat lint     # Run linter
build.bat all      # Run all checks and build
```

**Option B: Manually open Developer Command Prompt**
Open "Developer Command Prompt for VS 2022" or run:
```cmd
"C:\Program Files\Microsoft Visual Studio\2022\Community\Common7\Tools\VsDevCmd.bat"
nmake help         # Show all available targets
nmake build        # Build the binary
nmake test         # Run tests
nmake lint         # Run linter
nmake all          # Run all checks and build
```

### 3. PowerShell Script (Windows)
For Windows users who prefer PowerShell or don't have Make/nmake:

```powershell
.\build.ps1 help   # Show all available commands
.\build.ps1 build  # Build the binary
.\build.ps1 test   # Run tests with coverage
.\build.ps1 lint   # Run linter
.\build.ps1 all    # Run all checks and build
```

All three build systems provide the same functionality and can be used interchangeably.

### Comparison Table

| Feature | GNU Make | nmake (build.bat) | PowerShell (build.ps1) |
|---------|----------|-------------------|------------------------|
| **Platforms** | Linux, Mac, Windows (MinGW/WSL) | Windows with VS 2022 | Windows (PS 5.1+) |
| **Command** | `make <target>` | `build.bat <target>` | `.\build.ps1 <command>` |
| **Setup** | Built-in on Unix | Auto-detects VS 2022 | No setup needed |
| **Performance** | Fast | Fast | Moderate |
| **Best For** | Unix developers | Windows/VS developers | Windows users |

See [BUILD_SYSTEMS.md](BUILD_SYSTEMS.md) for detailed compatibility information.

## Configuration

All configuration is done via environment variables. See `.env.example` for available options:

- `PORT` - Server port (default: 8080)
- `JWT_SECRET` - Secret for JWT signing (required in production)
- `JWT_ACCESS_TTL` - Access token TTL (default: 15m)
- `JWT_REFRESH_TTL` - Refresh token TTL (default: 7d)
- `BCRYPT_COST` - Bcrypt hashing cost (default: 10)
- `RATE_LIMIT_IP` - Requests per second per IP (default: 10)
- `RATE_LIMIT_USER` - Requests per second per user (default: 20)
- `CORS_ALLOWED_ORIGINS` - Comma-separated list of allowed origins
- `LOG_LEVEL` - Logging level (debug, info, warn, error)
- `ENV` - Environment (development, production)

## Security Considerations

⚠️ **Important for Production:**

1. **JWT Secret**: Use a strong, randomly generated secret and rotate regularly
2. **Environment Variables**: Never commit `.env` file or expose secrets
3. **CORS**: Configure allowed origins appropriately
4. **HTTPS**: Always use TLS in production
5. **Rate Limiting**: Adjust limits based on your infrastructure
6. **Password Policy**: Enforce strong passwords in production
7. **Token Storage**: Clients should store tokens securely (httpOnly cookies or secure storage)

## Project Structure

```
.
├── .github/
│   └── workflows/
│       └── ci.yml           # CI/CD pipeline
├── api/
│   └── handlers/            # HTTP handlers
├── cmd/
│   └── server/
│       └── main.go          # Application entry point
├── internal/
│   ├── auth/                # Authentication logic
│   ├── server/              # Server setup and routing
│   └── user/                # User domain logic
├── pkg/
│   ├── logging/             # Logging utilities
│   └── ratelimit/           # Rate limiting
├── tests/                   # Integration tests
├── .env.example             # Environment variables template
├── Dockerfile               # Docker build
├── Podmanfile              # Podman build
├── Makefile                 # Build automation
└── README.md
```

## License

MIT

## Contributing

Contributions are welcome! Please open an issue or submit a pull request.

---

Built with ❤️ using Go
