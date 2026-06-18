# pramool-backoffice-core

Admin API for Pramool backoffice (port **3104**).

## Setup

1. Copy `.env.example` to `.env` (ใช้ `DATABASE_DSN` / `JWT_SECRET` ชุดเดียวกับ service อื่นได้)
2. **Migrate (รันที่ pramool-core เท่านั้น):**
   ```bash
   cd ../pramool-core && go run . migrate --db all
   ```
3. Start API:
   ```bash
   go run .
   ```

## First admin

When no admin exists yet:

```bash
curl -X POST http://localhost:3104/admin/bootstrap \
  -H 'Content-Type: application/json' \
  -d '{"email":"admin@example.com","password":"secret","display_name":"Admin"}'
```

Login ที่ backoffice UI ด้วย **อีเมล + รหัสผ่าน** ที่ตั้งใน bootstrap

## Commands

| Command | Description |
|---------|-------------|
| `go run .` | Start HTTP server |
| `go run . migrate` | **Deprecated** — use `pramool-core` migrate |
| `go run . rollback` | **Deprecated** — use `pramool-core` rollback |

Schema changes: `cd ../pramool-core && go run . migrate --db all` (table `bun_migrations`)

## Public endpoints

- `GET /categories` — active product categories

## Admin endpoints (cookie `admin_access_token`)

- Auth: `POST /admin/login`, `POST /admin/logout`, `GET /admin/me`
- Dashboard: `GET /admin/dashboard/stats`
- Users: `GET /admin/users?q=&limit=&offset=`
- Auctions: `GET /admin/auctions?scope=active|pending_ship|pending_confirm|shipments`
- Shipments: `GET /admin/shipments/:id`, `PATCH /admin/shipments/:id`
- Categories CRUD: `/admin/categories`
- Platform: `GET /admin/platform/revenue`, `POST /admin/platform/withdraw`, `GET /admin/platform/withdrawals`
