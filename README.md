# Auth Service

A simple authentication REST API written in Go.  
Implements user registration, login with bcrypt password hashing, and two-factor authentication via TOTP (compatible with Google Authenticator).

## Endpoints

| Method | Path        | Description               |
|--------|-------------|---------------------------|
| POST   | `/register` | Register a new user       |
| POST   | `/login`    | Login and get TOTP secret |
| POST   | `/verify`   | Verify TOTP code          |
| GET    | `/health`   | Health check              |

## Run

```bash
go run main.go
```

## Usage

```bash
# Register
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"secret123"}'

# Login — returns totp_secret and qr_url on first login
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"secret123"}'

# Verify TOTP code (from Google Authenticator or any TOTP app)
curl -X POST http://localhost:8080/verify \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","code":"123456"}'

# Health check
curl http://localhost:8080/health
```

## Tech Stack

Go 1.22 · net/http · bcrypt · TOTP (pquerna/otp)
