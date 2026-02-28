# Frontend (Nuxt 3) — Payments Dashboard UI

This Nuxt 3 application provides:
- Login page
- Protected dashboard
- Payments table (ID, Merchant, Date, Amount, Status)
- Summary widget (total + breakdown by status)

## Tech Stack
- Nuxt 3 (Vue 3)
- Pinia
- TailwindCSS

---

## Prerequisites
- Node.js 18+ or 20+ (your machine: Node v24.x also works)
- npm

Check:

```bash
node -v
npm -v
```

---

## Environment Variables

Create `frontend/.env`:

```bash
NUXT_PUBLIC_API_BASE=http://localhost:8080
```

### Docker Note
When running with Docker Compose, browser must call the host-exposed backend:

- Use `http://localhost:8080` for browser requests
- `http://localhost:8080` works only *inside* Docker network (container-to-container), not from your browser.

Recommended approach:
- Keep `NUXT_PUBLIC_API_BASE=http://localhost:8080` for browser
- Or configure Nuxt server-side proxy if desired

---

## Install Dependencies

```bash
cd frontend
npm install
```

---

## Run Locally (Development)

```bash
cd frontend
npm run dev
```

Open:

```bash
http://localhost:3000
```

Login page:

```bash
http://localhost:3000/login
```

---

## Production Build

```bash
cd frontend
npm run build
npm run preview
```

Preview will run on:

```bash
http://localhost:3000
```

---

## Login Credentials (Seeded by Backend)

```bash
Email: cs@test.com
Password: password

Email: operation@test.com
Password: password
```

---

## UI Pages

- `/login` — login
- `/dashboard` — payments dashboard (protected)

If you refresh and it redirects to login:
- Ensure your auth store persists token properly (cookie/localStorage) and middleware hydrates it on client.

---

## Payments API Response Mapping

Backend returns (example):

```json
{
  "payments": [
    {
      "amount": "22250",
      "created_at": "2026-02-28T06:00:13.891235Z",
      "id": "49",
      "merchant": "Merchant D",
      "status": "completed"
    }
  ]
}
```

Frontend store normalizes this to table-ready shape:
- `merchant` -> `merchant_name`
- `amount` (string) -> `number`

---

## Docker (Frontend only)

From repository root:

```bash
docker compose build --no-cache frontend
docker compose up frontend
```

Open:

```bash
http://localhost:3000
```

---

## Troubleshooting

### CORS blocked
If you run frontend on `localhost:3000` and backend on `localhost:8080`, backend must allow CORS (or use Nuxt proxy).

### `Failed to fetch` using `http://backend:8080`
That hostname only works inside Docker network. From your browser, use:

```bash
http://localhost:8080
```

### Tailwind CSS not found
Ensure file exists:

```bash
frontend/assets/css/tailwind.css
```

and configured in `nuxt.config.ts`:

```ts
css: ['~/assets/css/tailwind.css']
```

Restart dev server after changes.
