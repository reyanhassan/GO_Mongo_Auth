# Go Mongo Auth (Gin + MongoDB + JWT + React)

Beginner-friendly starter showing registration, login, JWT auth, MongoDB integration, and a small React dashboard (no build step, just CDN React in `ui/index.html`).

## Tech stack
- Go (Gin)
- MongoDB (official driver)
- JWT (golang-jwt/jwt)
- bcrypt for password hashing
- React (CDN) for the UI dashboard

## Project structure
```
go-mongo-auth/
├── main.go                 # entry point
├── config/db.go            # Mongo connection
├── controllers/auth_controller.go # register/login/profile/users
├── middleware/auth_middleware.go  # JWT auth middleware
├── models/user.go          # user model
├── routes/routes.go        # routes + CORS + static UI
├── utils/jwt.go            # token generation/validation
├── ui/index.html           # React SPA (register/login/dashboard)
├── ui/login.html           # legacy static login (not used by SPA)
└── MONGODB_SETUP.md        # Mongo setup guide
```

## Prereqs
- Go (latest stable)
- MongoDB connection (local or Atlas). See `MONGODB_SETUP.md` for setup.

## Configure MongoDB
Edit `config/db.go` and set `uri := "<your_connection_string>"` (Atlas or local). If password has special chars, URL-encode them.

## Run the server
```bash
cd go-mongo-auth
go run main.go
```
- Server runs on `http://localhost:8090`

## UI (React dashboard)
- Open `http://localhost:8090/` (serves `ui/index.html`).
- Features:
  - Register a user (POST /api/register)
  - Login and store JWT in localStorage (POST /api/login)
  - Dashboard shows total users + table of users (GET /api/users, protected)
  - Logout clears token

## API endpoints
- `POST /api/register` — body `{ "email", "password" }`
- `POST /api/login` — body `{ "email", "password" }` returns `token`
- `GET /api/profile` — protected; needs `Authorization: Bearer <token>`
- `GET /api/users` — protected; returns `{ count, users[] }`

## Notes
- CORS is open to simplify local testing.
- Passwords are stored hashed (bcrypt) and never returned in responses.
- Default mode is Gin debug; set `GIN_MODE=release` for production.

## Troubleshooting
- Port in use: change in `main.go` (default 8090) or stop the other process.
- Mongo errors: check connection string, IP whitelist (Atlas), or server running locally.
- Special characters in password: URL-encode (e.g., `@` -> `%40`).
