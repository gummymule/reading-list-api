# Reading List API

REST API for [Bookshelf](https://github.com/gummymule/reading-list), a personal reading tracker. Written in Go with the standard library router and PostgreSQL.

**[Live demo](https://reading-list-ruby-tau.vercel.app/)** · **[Frontend repository](https://github.com/gummymule/reading-list)**

## Tech stack

- Go 1.26, `net/http` with no web framework
- PostgreSQL through `database/sql` and `pgx`
- JWT in an `HttpOnly` cookie, bcrypt password hashing
- Deployed on Railway

## Technical decisions

- **Every book query is scoped to the user in SQL.** Queries filter by `user_id`, so one user can't read or change another user's books, even with a valid book ID.
- **Listing books uses the HTTP `QUERY` method.** It is a safe read, like `GET`, but filters go in a JSON body.
- **Sort options are allow-listed.** User input is never placed directly in `ORDER BY`.
- **Tables are created at startup** if they don't exist, and later column changes are applied then too, so no manual setup is needed.

## Endpoints

| Method | Path | Login required | Description |
|---|---|---|---|
| `POST` | `/api/auth/register` | No | Create an account and log in |
| `POST` | `/api/auth/login` | No | Log in |
| `POST` | `/api/auth/logout` | No | Clear the login cookie |
| `GET` | `/api/auth/profile` | Yes | Get the current user |
| `QUERY` | `/api/books` | Yes | List books, with filters |
| `POST` | `/api/books` | Yes | Add a book |
| `PATCH` | `/api/books/{id}` | Yes | Update a book |
| `PATCH` | `/api/books/{id}/favorite` | Yes | Toggle favorite |
| `DELETE` | `/api/books/{id}` | Yes | Delete a book |
| `GET` | `/api/reading-goal?year=2026` | Yes | Get the goal for a year (default: current year) |
| `PATCH` | `/api/reading-goal` | Yes | Set the goal for a year |

### Filtering books

All fields are optional.

```json
{
  "status": "currently-reading",
  "search": "tolkien",
  "sort": "title-asc"
}
```

- `status`: `want-to-read`, `currently-reading`, or `read`
- `favorite`: `true` returns favorites only and ignores `status`
- `search`: matches title, author, or genre
- `sort`: `newest` (default), `oldest`, `title-asc`, or `title-desc`

### Response format

```json
{
  "responseCode": "00",
  "responseDesc": "Success Get Books",
  "responseData": []
}
```

| Code | Meaning |
|---|---|
| `00` | Success |
| `01` | Bad request |
| `02` | Not found |
| `03` | Internal error |
| `04` | Unauthorized |

## Run locally

You need Go 1.26.4 or later and PostgreSQL.

```bash
git clone https://github.com/gummymule/reading-list-api.git
cd reading-list-api
createdb reading_list

export DATABASE_URL="postgresql://USER:PASSWORD@localhost:5432/reading_list"
export JWT_SECRET="$(openssl rand -base64 32)"
go run ./cmd/api
```

These commands are for Bash (use Git Bash on Windows). The API runs at `http://localhost:8080`.

### Run the tests

The database tests need PostgreSQL and are skipped if `TEST_DATABASE_URL` is not set. Each test runs in its own temporary schema.

```bash
export TEST_DATABASE_URL="postgresql://USER:PASSWORD@localhost:5432/reading_list_test"
go test ./...
```

### Environment variables

| Name | Required | Description | Default |
|---|---|---|---|
| `DATABASE_URL` | Yes | PostgreSQL connection string | None |
| `JWT_SECRET` | In production | Secret used to sign login tokens | Insecure development value |
| `CORS_ORIGIN` | No | Origin allowed to call the API directly | `http://localhost:3000` |
| `PORT` | No | Server port | `8080` |
| `ENABLE_DEV_PASSWORD_RESET` | No | `true` enables the password reset endpoints. **Local use only:** the reset code is returned in the response | Disabled |

## Project structure

```
cmd/api/            Entry point, CORS, and wiring
internal/
├── auth/           JWT, password hashing, auth middleware
├── book/           Books: handler, model, repository
├── database/       Connection, table creation, and migrations
│   └── dbtest/     Temporary schemas for database tests
├── goal/           Reading goals
├── response/       Shared response format
└── user/           Accounts and login
```

## Next steps

- Send password reset codes by email
- Move search filtering into SQL and add pagination