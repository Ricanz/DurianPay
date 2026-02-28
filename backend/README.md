# Backend (Go) — Payments API

Scaffold demonstrating **entity / repository / usecase / service** separation.

This backend exposes authentication and payments APIs for the Payments Dashboard.

---

## Tech Stack
- Go **1.24+**
- Chi Router
- OpenAPI (oapi-codegen)
- SQLite (file-based)
- JWT (HS256)

---

## Prerequisites
- Go 1.24+
- Make
- CGO toolchain (required by SQLite driver)
  - macOS: `xcode-select --install`

Check:

```bash
go version
make -v
```

---

## Useful Make Targets

### Generate OpenAPI client/server code
```bash
make openapi-gen
```

### Generate JWT secret (writes into `.env` or prints depending on Makefile)
```bash
make gen-secret
```

> If your Makefile writes the secret into `.env`, make sure `.env` exists first (`cp env.sample .env`).

---

## Run Server (Local)

From `backend/` directory:

```bash
cp env.sample .env
make tool-openapi
make openapi-gen
make dep
make gen-secret
make run
```

Backend will run at:

```bash
http://localhost:8080
```

---

## Environment Variables

The server reads environment variables from `.env` (recommended).

Typical values:

```bash
PORT=8080
JWT_SECRET=<generated>
```

---

## Data Seeding (Automatic)

On first start (when the SQLite DB is empty), the backend automatically seeds:
- Default users:
  - `cs@test.com` / `password`
  - `operation@test.com` / `password`
- Sample payment records

No manual migration required.

---

## API Documentation (OpenAPI)

OpenAPI spec is available at repository root:

```bash
openapi.yaml
```

You can import `openapi.yaml` into:
- Swagger Editor
- Postman
- Insomnia
- Stoplight

---

## API Endpoints

- **POST** `/dashboard/v1/auth/login`  
  Body: `{ "email": "...", "password": "..." }`

- **GET** `/dashboard/v1/payments?sort=sort,status=status,id=id`  
  Query params:
  - `sort` (example: `-created_at` or `created_at`)
  - `status` (`completed | processing | failed`)
  - `id` (payment id)

- **PUT** `/dashboard/v1/payment/{id}/review`  
  Used to review a payment by id (CS/Operation flow depends on your implementation).

---

## Example Requests

### 1) Login (Get JWT Token)
```bash
curl -X POST http://localhost:8080/dashboard/v1/auth/login   -H "Content-Type: application/json"   -d '{"email":"cs@test.com","password":"password"}'
```

Example response:
```json
{
  "email": "cs@test.com",
  "role": "cs",
  "token": "<JWT_TOKEN>"
}
```

### 2) List Payments
```bash
curl "http://localhost:8080/dashboard/v1/payments?status=completed&sort=-created_at"   -H "Authorization: Bearer <JWT_TOKEN>"
```
---

## Tests

Run all tests:

```bash
cd backend
go test ./...
```

---

## Docker (Backend Only)

From repository root:

```bash
docker compose build --no-cache backend
docker compose up backend
```

Backend exposed to host:

```bash
http://localhost:8080
```
