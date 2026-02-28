# fullstack app

This is a fullstack Payment Dashboard application built using:

-   **Backend:** Golang (Chi Router, OpenAPI, SQLite, JWT
    Authentication)
-   **Frontend:** Nuxt 3 (Vue 3), Pinia, TailwindCSS
-   **Containerization:** Docker & Docker Compose

The system provides authentication, protected dashboard access, payment
listing with filtering, and summary statistics.

------------------------------------------------------------------------

## List of tools version of your machine

``` bash
go version go1.25.5 darwin/arm64
node v24.13.1
```

------------------------------------------------------------------------

## Install all related requirements

### Backend (Local)

``` bash
# Ensure Go >= 1.24
go version

cd backend
go mod tidy
```

### Frontend (Local)

``` bash
# Ensure Node >= 18
node -v

cd frontend
npm install
```

------------------------------------------------------------------------

## How to run backend server on local

``` bash
cd backend
go run .
```

Backend will run at:

``` bash
http://localhost:8080
```

SQLite database will be automatically created and seeded on first run.

------------------------------------------------------------------------

## How to run backend server on production build

``` bash
cd backend
go build -o server .
./server
```

Or using Docker:

``` bash
docker compose up --build backend
```

------------------------------------------------------------------------

## How to run frontend on local

``` bash
cd frontend

# create .env file
echo "NUXT_PUBLIC_API_BASE=http://localhost:8080" > .env

npm run dev
```

Frontend will run at:

``` bash
http://localhost:3000
```

------------------------------------------------------------------------

## How to run frontend on production build

``` bash
cd frontend
npm run build
npm run preview
```

Or using Docker:

``` bash
docker compose up --build
```

------------------------------------------------------------------------

## To checking openapi documentations, you can visit this url after backend running

OpenAPI file location:

``` bash
openapi.yaml
```

If Swagger UI is enabled:

``` bash
http://localhost:8080/swagger/index.html
```

You can also import `openapi.yaml` into:

-   Swagger Editor
-   Postman
-   Insomnia

------------------------------------------------------------------------

## Login to frontend by visiting

``` bash
http://localhost:3000/login
```

Seeded credentials:

``` bash
Email: cs@test.com
Password: password

Email: operation@test.com
Password: password
```

------------------------------------------------------------------------

## API Testing Example

### Login

``` bash
curl -X POST http://localhost:8080/dashboard/v1/auth/login   -H "Content-Type: application/json"   -d '{"email":"cs@test.com","password":"password"}'
```

### Get Payments

``` bash
curl http://localhost:8080/dashboard/v1/payments   -H "Authorization: Bearer <TOKEN>"
```

------------------------------------------------------------------------

## Evidences

Add video evidences of your running service here (YouTube / Google Drive
link):

-   Backend running demo
-   Frontend login & dashboard demo
-   Docker build & run demo

------------------------------------------------------------------------

See backend documentation: [backend/README.md](backend/README.md)\
See frontend documentation: [frontend/README.md](frontend/README.md)
