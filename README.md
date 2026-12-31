# Abrar Sholat API

Backend API MVP to help parents record their children's five daily prayers and qada, and monitor history, points, and badges. Full specifications are in [`docs/SRS.md`](docs/SRS.md) and [`docs/PRD.md`](docs/PRD.md).

## Key Features

Available now:

- 🔐 JWT authentication with registration and login
- 👤 Profile management with optional Cloudinary image upload
- 💾 Ready-to-use middlewares including authentication, logging, CORS, request validation, and rate limiting
- 🗂️ Extendable application architecture with GORM and PostgreSQL
- 📦 Essential custom packages including:
  - 🌐 Generic HTTP Client with configurable headers and `context.Context` support
  - 📁 File Upload with Cloudinary
  - ⚙️ App configuration with Viper

Planned MVP features per SRS (not implemented yet):

- 📍 Account prayer schedule location based on equran.id province/city names
- 👶 Child profile CRUD with ownership isolation and soft delete
- 🕌 Prayer schedules from equran.id with database cache
- 📝 Five daily prayer and qada records with a 7-day correction window
- 🏅 Automatic points and badges, history, and monitoring summary

## 💿 Tech Stacks

- Go 1.27.1
- Fiber v3: web framework
- GORM: ORM library
- PostgreSQL: database
- Validator: validation library
- Zap: logging
- Viper: configuration

## Prerequisites

- Go 1.27.1 (see `go.mod`)
- PostgreSQL database
- Cloudinary account/URL for profile image uploads

## Environment Variables

Copy `.env.example` to `.env` for local development and fill in the values.

| Variable | Required | Description |
|---|---|---|
| `APP_MODE` | No | Set to `production` to read OS environment variables only. Otherwise the app loads `.env`. |
| `PORT` | Yes | HTTP server port, for example `8080`. |
| `DB_HOST` | Yes | PostgreSQL host. |
| `DB_PORT` | Yes | PostgreSQL port, for example `5432`. |
| `DB_USERNAME` | Yes | PostgreSQL username. |
| `DB_PASSWORD` | Yes | PostgreSQL password. |
| `DB_NAME` | Yes | PostgreSQL database name. |
| `JWT_SECRET_KEY` | Yes | JWT signing secret, minimum 32 characters. |
| `JWT_EXPIRE_DURATION` | Yes | JWT lifetime in minutes; must be a positive integer. |
| `CLOUDINARY_URL` | Yes | Cloudinary connection URL. |
| `CORS_ALLOWED_ORIGINS` | Yes | Comma-separated list of allowed origins, at least one origin. |
| `EQURAN_BASE_URL` | No | Base URL for equran.id integration; defaults to `https://equran.id/api/v2/shalat`. Used once the equran.id schedule/location endpoints are implemented. |
| `ADMIN_*` | Only for admin generator | Username, email, password, and address values used by `cmd/generate/admin.go`. |

## How to Use

1. Clone this repository.

2. Copy the sample configuration and fill in the values.

```sh
cp .env.example .env
```

3. Seed the PostgreSQL `role` enum. This command is required before the application creates the `users` table.

```sh
go run ./cmd/seed/role.go
```

4. Run the application.

```sh
go run ./cmd/api
```

The API runs on `http://localhost:8080` by default, or on the port configured in `PORT`.

For development, consider using `air` for hot reload. Learn more [here](https://github.com/air-verse/air).

## API Endpoints

Responses use this envelope:

```json
{
  "status": "success",
  "message": "message",
  "data": {}
}
```

Error responses use `"status": "failed"` and may include error data.

Protected endpoints require the JWT token returned by login:

```http
Authorization: Bearer <token>
```

### Currently Available Endpoints

| Method | Endpoint | Auth | Success | Rate limit |
|---|---|---|---|---|
| `POST` | `/api/v1/auth/register` | No | 201 | 100 requests/minute per IP |
| `POST` | `/api/v1/auth/login` | No | 200 | 5 requests/minute per IP |
| `GET` | `/api/v1/profile` | Yes | 200 | 50 requests/minute per IP |
| `PATCH` | `/api/v1/profile/edit` | Yes | 200 | 100 requests/minute per IP |

Rate limits are applied per IP, HTTP method, and endpoint path. Exceeding a limit returns HTTP `429`.

### Register

Request body fields: `username`, `email`, `password`, and `address` are required. The password must be at least 8 characters and contain uppercase, lowercase, numeric, and special characters; it must also be at most 72 bytes.

On success the endpoint returns HTTP `201` with the created user. New users get role `user`; `prayer_province` and `prayer_city` are `null` initially.

```sh
curl -X POST "http://localhost:8080/api/v1/auth/register" \
  -H "Content-Type: application/json" \
  -d '{"username":"cooluser","email":"cooluser@mail.com","password":"$P455w0rdz","address":"Somewhere"}'
```

### Login

The raw JWT token is returned in `data`.

```sh
curl -X POST "http://localhost:8080/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"email":"cooluser@mail.com","password":"$P455w0rdz"}'
```

### Get Profile

Returns the authenticated user. The response includes nullable `prayer_province` and `prayer_city` fields for the account's prayer schedule location.

```sh
curl "http://localhost:8080/api/v1/profile" \
  -H "Authorization: Bearer $TOKEN"
```

### Edit Profile

Send `multipart/form-data` with `username`, `email`, and `address`. The `file` field is optional; when present, it must be a PNG or JPEG image up to 2 MB. This endpoint does not change the prayer schedule location.

```sh
curl -X PATCH "http://localhost:8080/api/v1/profile/edit" \
  -H "Authorization: Bearer $TOKEN" \
  -F "username=cooluser" \
  -F "email=cooluser@mail.com" \
  -F "address=Somewhere" \
  -F "file=@/path/to/avatar.png"
```

### Planned MVP Endpoints (per SRS)

These endpoints are specified in `docs/SRS.md` but are not implemented yet. All require JWT and use the default rate limit of 100 requests/minute per IP + method + path.

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/api/v1/prayer-locations/provinces` | List province names from equran.id |
| `GET` | `/api/v1/prayer-locations/cities?province={nama}` | List regencies/cities for the province |
| `PUT` | `/api/v1/profile/prayer-location` | Set/update the account's prayer schedule location |
| `POST` | `/api/v1/children` | Create a child |
| `GET` | `/api/v1/children` | List the account's children |
| `GET` | `/api/v1/children/{childId}` | Child detail |
| `PATCH` | `/api/v1/children/{childId}` | Update child data (partial) |
| `DELETE` | `/api/v1/children/{childId}` | Soft-delete a child |
| `GET` | `/api/v1/prayer-schedules?date=YYYY-MM-DD` | Prayer schedule for the account location on the requested date |
| `POST` | `/api/v1/children/{childId}/prayer-records` | Create a prayer record |
| `PATCH` | `/api/v1/children/{childId}/prayer-records/{recordId}` | Update a prayer record |
| `DELETE` | `/api/v1/children/{childId}/prayer-records/{recordId}` | Delete a prayer record |
| `GET` | `/api/v1/children/{childId}/prayer-records` | Prayer record history |
| `GET` | `/api/v1/children/{childId}/summary?from=YYYY-MM-DD&to=YYYY-MM-DD` | Child monitoring summary |

Key rules from the SRS:

- The correction window is `[today - 7 days, today]` based on the account's prayer-location timezone (fallback to `Asia/Jakarta` when the location is unset).
- Points: `tepat_waktu` 10, `terlambat` 5, `tidak_sholat` + qada `sudah` 3, otherwise 0. Badges are awarded at totals of 100/300/600 and are never revoked.
- Children/records owned by another account or soft-deleted are treated as not found (`404`).
- On equran.id failure: the schedule endpoint returns `503` when cache is unavailable, and location/prayer-location endpoints return `503`; start-time validation during record creation is skipped so recording still succeeds.
- Full request/response contracts, business rules, and error messages are in `docs/SRS.md` sections 4–8.

## Validation and Error Behavior

- Malformed request bodies return HTTP `400`.
- Validation failures return HTTP `422`.
- Duplicate username or email returns HTTP `409`.
- Invalid image format or files larger than 2 MB return HTTP `422`.
- Invalid or missing JWT returns HTTP `401`.
- Children/records owned by another account or not found return HTTP `404`.
- Unavailable equran.id without cache returns HTTP `503`.
- Rate limit exceeded returns HTTP `429` with `too many requests, please try again later`.

## Additional Notes

Generate an admin account using `ADMIN_*` values from `.env`:

```sh
go run ./cmd/generate/admin.go
```

This is a starter/operational utility for creating a user with the `admin` role; SRS MVP does not define any admin API features.

Run the test suite:

```sh
go test ./...
```

The test suite uses sqlmock for database tests and may print expected GORM `record not found` logs during negative test cases.

On startup, the database migration creates/updates the schema and drops the legacy `province_id`, `city_id`, and `district_id` columns from `users` if they still exist.

## Docker

The application container listens on port `8080`. The runtime image does not contain a `.env` file, so set `APP_MODE=production` and provide all required environment variables at runtime:

```sh
APP_MODE=production docker compose up --build
```
