# RESTful API Demo Script

This script demonstrates the core authentication and authorization flow of the API.

## Prerequisites

Ensure the server is running:
```bash
# Option 1: Run directly
go run cmd/server/main.go

# Option 2: Build and run
make build
./bin/server

# Option 3: Using Make
make run
```

The server starts on `http://localhost:8080` by default.

## Demo Flow

### 1. Health Check

```bash
curl http://localhost:8080/healthz
```

**Expected Response:**
```json
{
  "status": "healthy",
  "service": "restful-api"
}
```

### 2. Register a New User

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "demo@example.com",
    "password": "demo123"
  }'
```

**Expected Response:**
```json
{
  "user": {
    "id": "...",
    "email": "demo@example.com",
    "role": "user",
    "created_at": "..."
  }
}
```

### 3. Login

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "demo@example.com",
    "password": "demo123"
  }'
```

**Expected Response:**
```json
{
  "access_token": "eyJhbGci...",
  "refresh_token": "eyJhbGci...",
  "expires_in": 900
}
```

**Save the access_token for subsequent requests!**

### 4. Access Protected Endpoint (Get Current User)

```bash
# Replace YOUR_ACCESS_TOKEN with the token from step 3
curl -X GET http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

**Expected Response:**
```json
{
  "user": {
    "id": "...",
    "email": "demo@example.com",
    "role": "user",
    "created_at": "..."
  }
}
```

### 5. Access Sample Protected Data Endpoint

```bash
curl -X GET http://localhost:8080/api/v1/data/metrics \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

**Expected Response:**
```json
{
  "metrics": {
    "requests": {
      "total": 12345,
      "success": 12000,
      "errors": 345
    },
    "users": {
      "total": 100,
      "active": 85
    },
    "performance": {
      "avg_response_time": "45ms",
      "uptime": "99.9%"
    }
  },
  "message": "Sample protected endpoint - accessed successfully"
}
```

### 6. Try Admin Endpoint (Should Fail with Regular User)

```bash
curl -X GET http://localhost:8080/api/v1/admin/users \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

**Expected Response:**
```json
{
  "error": {
    "code": 403,
    "message": "Insufficient permissions"
  }
}
```

### 7. Login as Admin (Demo Admin Account)

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@example.com",
    "password": "admin123"
  }'
```

**Save the new admin access_token!**

### 8. Access Admin Endpoint (List All Users)

```bash
curl -X GET http://localhost:8080/api/v1/admin/users \
  -H "Authorization: Bearer ADMIN_ACCESS_TOKEN"
```

**Expected Response:**
```json
{
  "users": [
    {
      "id": "admin-001",
      "email": "admin@example.com",
      "role": "admin",
      "created_at": "..."
    },
    {
      "id": "user-001",
      "email": "user@example.com",
      "role": "user",
      "created_at": "..."
    },
    {
      "id": "...",
      "email": "demo@example.com",
      "role": "user",
      "created_at": "..."
    }
  ],
  "count": 3
}
```

### 9. Update User Role (Admin Only)

```bash
# Get the user ID from the previous response
curl -X PUT http://localhost:8080/api/v1/admin/users/USER_ID/role \
  -H "Authorization: Bearer ADMIN_ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "role": "admin"
  }'
```

**Expected Response:**
```json
{
  "user": {
    "id": "...",
    "email": "demo@example.com",
    "role": "admin",
    "created_at": "..."
  },
  "message": "Role updated successfully"
}
```

### 10. Refresh Access Token

```bash
curl -X POST http://localhost:8080/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{
    "refresh_token": "YOUR_REFRESH_TOKEN"
  }'
```

**Expected Response:**
```json
{
  "access_token": "eyJhbGci...",
  "refresh_token": "eyJhbGci...",
  "expires_in": 900
}
```

### 11. Logout

```bash
curl -X POST http://localhost:8080/api/v1/auth/logout \
  -H "Content-Type: application/json" \
  -d '{
    "refresh_token": "YOUR_REFRESH_TOKEN"
  }'
```

**Expected Response:**
```json
{
  "message": "Successfully logged out"
}
```

## Default Accounts

The server creates two default accounts on startup:

1. **Admin Account**
   - Email: `admin@example.com`
   - Password: `admin123`
   - Role: `admin`

2. **Regular User Account**
   - Email: `user@example.com`
   - Password: `user123`
   - Role: `user`

## Testing with PowerShell

For Windows users, here's a PowerShell version of the login request:

```powershell
$body = @{
    email = "admin@example.com"
    password = "admin123"
} | ConvertTo-Json

$response = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/auth/login" `
    -Method Post `
    -ContentType "application/json" `
    -Body $body

$response
```

## Rate Limiting

The API implements rate limiting:
- **IP-based**: 10 requests/second (general endpoints)
- **Auth endpoints**: 5 requests/second
- **User-based**: 20 requests/second (authenticated endpoints)

If you exceed the limit, you'll receive:
```json
{
  "error": {
    "code": 429,
    "message": "Rate limit exceeded"
  }
}
```

## Notes

- Access tokens expire after 15 minutes (configurable via `JWT_ACCESS_TTL`)
- Refresh tokens expire after 7 days (configurable via `JWT_REFRESH_TTL`)
- All passwords are hashed using bcrypt
- JWT secret should be changed in production (set via `JWT_SECRET` environment variable)
