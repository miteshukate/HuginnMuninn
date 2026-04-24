# HuginnMuninn — Document Management Platform (MVP)

This repository contains the MVP implementation of the Document Management Platform.

## Overview

- **Backend**: Go API (Gin + GORM + Postgres + OpenSearch + MinIO/Disk blob)
- **Frontend**: React + TypeScript + Vite + TailwindCSS SPA

## Quick start

See [`specs/001-document-management-mvp/quickstart.md`](specs/001-document-management-mvp/quickstart.md) for full run steps and environment variables.

### TL;DR

```bash
# Start dependencies
cd backend && docker-compose up -d

# Copy and fill env
cp backend/.env.example backend/.env

# Start API
cd backend && go run ./cmd/dms-api

# Start Frontend
cd frontend && npm install && npm run dev
```

## Spec & design

All specification documents live under [`specs/001-document-management-mvp/`](specs/001-document-management-mvp/):

- [`spec.md`](specs/001-document-management-mvp/spec.md) — Feature requirements
- [`plan.md`](specs/001-document-management-mvp/plan.md) — Architecture & technical plan
- [`data-model.md`](specs/001-document-management-mvp/data-model.md) — Entity model
- [`contracts/openapi.md`](specs/001-document-management-mvp/contracts/openapi.md) — API contracts
- [`quickstart.md`](specs/001-document-management-mvp/quickstart.md) — Dev setup guide

## Project structure

```
backend/    Go API service
frontend/   React SPA
specs/      Design & specification documents
```

