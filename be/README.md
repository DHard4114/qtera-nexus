# Qtera Taskflow API

Backend Go + Gin untuk Qtera Taskflow, disusun mengikuti blueprint clean architecture:

```text
cmd/api/main.go          Bootstrap server, dependency wiring, route registration
internal/auth/           Register, login, profile, change password
internal/projects/       Project CRUD + owner/admin authorization
internal/tasks/          Task CRUD, filters, summary, creator/assignee/admin authorization
internal/users/          Admin user listing/detail
internal/analytics/      Workspace statistics
pkg/config/              Env loader
pkg/database/            PostgreSQL/Neon connection + auto migration
pkg/hash/                bcrypt password hashing
pkg/jwt/                 JWT HS256 generation/validation
pkg/middleware/          Auth, CORS, logging, rate limit
pkg/pagination/          Safe pagination + sort whitelist
pkg/response/            JSON response helpers
```

## Setup Neon

1. Salin `.env.example` menjadi `.env`.
2. Isi `DATABASE_URL` dengan connection string Neon dan pastikan `sslmode=require`.
3. Jalankan API:

```bash
go mod tidy
go run ./cmd/api
```

Saat server start, migration akan membuat tabel dan index otomatis. Jika database masih kosong, admin default dibuat:

```text
Email:    admin@nexus.com
Password: admin123
```

## Endpoint

Base path: `/api/v1`

| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| POST | `/auth/register` | No | Register user |
| POST | `/auth/login` | No | Login and return JWT |
| GET | `/auth/me` | Yes | Current user |
| PUT | `/auth/profile` | Yes | Update profile |
| POST | `/auth/change-password` | Yes | Change password |
| GET | `/projects` | Yes | List projects |
| POST | `/projects` | Yes | Create project |
| GET | `/projects/:id` | Yes | Project detail |
| PUT | `/projects/:id` | Owner/Admin | Update project |
| DELETE | `/projects/:id` | Owner/Admin | Soft delete project |
| GET | `/tasks` | Yes | List tasks |
| POST | `/tasks` | Yes | Create task |
| GET | `/tasks/summary` | Yes | Task counts |
| GET | `/tasks/:id` | Yes | Task detail |
| PUT | `/tasks/:id` | Creator/Assignee/Admin | Update task |
| DELETE | `/tasks/:id` | Creator/Assignee/Admin | Soft delete task |
| GET | `/users` | Admin | List users |
| GET | `/users/:id` | Admin | User detail |
| GET | `/analytics/stats` | Yes | Dashboard stats |

List endpoints support `page`, `limit`, `sort_by`, `sort_dir`, `search`, plus domain filters such as `status`, `priority`, and `project_id`.
