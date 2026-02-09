<h1 align="center">AppDrop Mini API</h1>
<p align="center"><samp>Lightweight page + widget configuration service</samp></p>

## Overview
AppDrop Mini API is a small, focused backend for managing pages and their widgets.
It supports creating pages, listing them, fetching a page with its widgets, and
adding widgets in a predictable order.

## Tech Stack
- Go 1.22+
- PostgreSQL
- chi router, pgx pool

## Data Model (Short)
- Page: `id`, `name`, `route`, `is_home`
- Widget: `id`, `page_id`, `type`, `position`, `config`
- Rules: unique `route`, only one `is_home` page, widgets are ordered by `position`.

## API Endpoints
- `POST /pages` Create a page
- `GET /pages` List pages
- `GET /pages/{id}` Get a page with widgets
- `DELETE /pages/{id}` Delete a page (home page is protected)
- `POST /pages/{id}/widgets` Add a widget to a page

### Error Format
```json
{
	"error": {
		"code": "VALIDATION_ERROR",
		"message": "Name and route are required"
	}
}
```

## Setup
1. Create the database and run the migration:
```powershell
psql "postgres://postgres:YOUR_PASSWORD@localhost:5432/appdrop" -f migrations/001_init.sql
```
2. Set `DATABASE_URL` and run the server:
```powershell
setx DATABASE_URL "postgres://postgres:YOUR_PASSWORD@localhost:5432/appdrop"
go mod tidy
go run cmd/server/main.go
```

## Sample Requests
```bash
curl -X POST http://localhost:8080/pages \
	-H "Content-Type: application/json" \
	-d '{"name":"Home","route":"/","is_home":true}'

curl http://localhost:8080/pages

curl http://localhost:8080/pages/{id}

curl -X POST http://localhost:8080/pages/{id}/widgets \
	-H "Content-Type: application/json" \
	-d '{"type":"banner","config":{"image":"banner.png"}}'

curl -X DELETE http://localhost:8080/pages/{id}
```

## Notes
- `type` must be one of: `banner`, `product_grid`, `text`, `image`, `spacer`.
- Home page cannot be deleted.

#OUTPUT-
<img width="755" height="988" alt="Screenshot 2026-02-09 140623" src="https://github.com/user-attachments/assets/7edb1740-0d43-4b1e-9f33-c4aeac1f50aa" />

