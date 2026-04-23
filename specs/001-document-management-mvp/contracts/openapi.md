# API Contract (MVP) — REST / JSON

Primary contract source is `spec.md` (API Contract section). This file makes the contract testable and implementable.

## Conventions

- Base path: `/api/v1`
  - All endpoint paths listed below are **relative to** this base path unless explicitly stated otherwise.
- JSON envelope:
  - Success: `{ "data": ..., "meta": ... }`
  - Error: `{ "error": { "code": "...", "message": "...", "details": {..}?, "correlationId": "..." } }`
- Required response header: `X-Correlation-Id`
- Auth header: `Authorization: Bearer <token>`

## Endpoints (surface)

Auth:
- `POST /auth/session`
- `DELETE /auth/session`

Folders:
- `GET /folders/root`
- `GET /folders/{folderId}`
- `GET /folders/{folderId}/children`
- `POST /folders`
- `PATCH /folders/{folderId}`
- `POST /folders/{folderId}:move`
- `DELETE /folders/{folderId}`

Documents:
- `POST /documents` (multipart)
- `GET /documents/{documentId}`
- `PATCH /documents/{documentId}`
- `POST /documents/{documentId}/versions` (multipart)
- `GET /documents/{documentId}/versions`
- `GET /documents/{documentId}/versions/{versionId}/download` (stream)
- `GET /documents/{documentId}/versions/{versionId}/preview` (stream)
- `DELETE /documents/{documentId}`

Audit:
- `GET /audit/events`

Search:
- `GET /search/documents`

Health:
- `GET /health`

## Error codes

See `spec.md`.

## Contract tests (requirements)

- Verify every endpoint returns the envelope for JSON responses
- Verify stable error codes and HTTP mappings
- Verify pagination meta shape
- Verify 401/403/404 behavior matches policy (including anti-enumeration)
- Verify streaming endpoints:
  - no JSON envelope
  - correct `Content-Type`, `Content-Disposition`
  - still include `X-Correlation-Id`
