# Dev Login Guide — Document Management Platform

This guide explains how to sign in through the frontend UI and how to obtain
a token directly with `curl` for API testing.

> **Dev mode only.** The `/auth/session` endpoint and the simple sign-in form
> are enabled only when `DMS_DEV_AUTH_MODE=true` is set in the backend `.env`.
> In production the frontend must use the real identity provider.

---

## Prerequisites

| Service   | Default address           | How to start                       |
|-----------|---------------------------|------------------------------------|
| Backend   | `http://localhost:8080`   | `cd backend && go run ./cmd/dms-api` |
| Frontend  | `http://localhost:5173`   | `cd frontend && npm run dev`        |
| Postgres  | `localhost:5432`          | already running (see main README)  |

Make sure `backend/.env` contains:

```dotenv
DMS_DEV_AUTH_MODE=true
DMS_DB_DSN=postgres://dms:dms@localhost:5432/dms?sslmode=disable
```

---

## Signing in from the UI

1. Open **http://localhost:5173** in your browser.
2. You are redirected to the **Sign In** page automatically.
3. Fill in the three fields:

   | Field       | What to enter                                    | Example                                  |
   |-------------|--------------------------------------------------|------------------------------------------|
   | **Tenant ID** | Any valid UUID that identifies your "workspace" | `00000000-0000-0000-0000-000000000001`   |
   | **User ID**   | Any string (becomes the username / `sub` claim) | `alice`                                  |
   | **Roles**     | Comma-separated list of roles                   | `editor` (leave blank to default to `editor`) |

4. Click **Sign In**.
5. The app stores a JWT in `localStorage` and redirects you to the folder
   browser. The root folder for your tenant is created automatically on first
   access.

### Signing out

Click the **Sign Out** button in the top-right corner (or any navigation menu
that exposes it). The token is cleared from `localStorage` and you are
redirected back to the Sign In page.

---

## Signing in from curl (API testing)

### Step 1 — Obtain a token

```bash
curl -s -X POST http://localhost:8080/api/v1/auth/session \
  -H 'Content-Type: application/json' \
  -d '{
    "tenantId": "00000000-0000-0000-0000-000000000001",
    "userId":   "alice",
    "roles":    ["editor"]
  }'
```

**Response:**

```json
{
  "data": {
    "token":     "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expiresAt": "2026-04-24T12:00:00Z"
  }
}
```

The token is a signed JWT valid for **24 hours**.

### Step 2 — Store the token in a shell variable

```bash
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/session \
  -H 'Content-Type: application/json' \
  -d '{"tenantId":"00000000-0000-0000-0000-000000000001","userId":"alice","roles":["editor"]}' \
  | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['token'])")
```

### Step 3 — Call protected endpoints

Pass the token in the `Authorization: Bearer` header:

```bash
# Get root folder
curl -s http://localhost:8080/api/v1/folders/root \
  -H "Authorization: Bearer $TOKEN"

# List folder children
curl -s "http://localhost:8080/api/v1/folders/<folderId>/children?page=1&pageSize=20" \
  -H "Authorization: Bearer $TOKEN"

# Upload a document
curl -s -X POST http://localhost:8080/api/v1/documents \
  -H "Authorization: Bearer $TOKEN" \
  -F "folderId=<folderId>" \
  -F "title=My Report" \
  -F "file=@/path/to/report.pdf"

# Search documents
curl -s "http://localhost:8080/api/v1/search/documents?q=report&page=1&pageSize=10" \
  -H "Authorization: Bearer $TOKEN"
```

---

## Available roles

| Role      | What it allows                                      |
|-----------|-----------------------------------------------------|
| `editor`  | Read, upload, download, and update document metadata |
| `admin`   | All editor permissions + manage folders and users   |
| `auditor` | Read-only access to audit logs                      |

Pass multiple roles as a JSON array:

```json
{ "roles": ["editor", "auditor"] }
```

---

## How the dev token works (internals)

`POST /auth/session` creates a short-lived **HS256 JWT** containing:

```json
{
  "sub":       "alice",
  "tenant_id": "00000000-0000-0000-0000-000000000001",
  "roles":     ["editor"],
  "email":     "alice@dev.local",
  "exp":       1745497200
}
```

The backend verifies this token using the same HMAC secret (`dev-secret-change-me`)
it used to sign it.  Any request that arrives with an `Authorization: Bearer <jwt>`
header is decoded and the `sub`, `tenant_id`, and `roles` claims are extracted
to build the security principal for that request.

---

## Troubleshooting

| Symptom | Likely cause | Fix |
|---------|-------------|-----|
| Sign-in button does nothing / network error | Backend not running | `cd backend && go run ./cmd/dms-api` |
| `AUTH_REQUIRED` on first load | Token expired or cleared | Sign in again |
| `VALIDATION_ERROR` on tenant ID | Tenant ID is not a valid UUID | Use a proper UUID, e.g. `00000000-0000-0000-0000-000000000001` |
| `INTERNAL_ERROR` on `/folders/root` | Database migration not applied | Run `psql -U dms -d dms < backend/migrations/0001_init.sql` |
| CORS error in browser console | Backend CORS not configured for your origin | Check `DMS_CORS_ALLOWED_ORIGIN` in `backend/.env` |

