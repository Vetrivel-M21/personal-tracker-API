# Personal Tracker API (Go + MySQL 8.0)

Backend API for Aura Fitness Challenge.

## API Endpoints

### Health
- `GET /healthz` — Service & DB health check

### Auth (Public)
- `POST /api/auth/signup` — Create account & send verification code
- `POST /api/auth/login` — Authenticate with username/email & password
- `POST /api/auth/logout` — Revoke refresh session & clear cookies
- `POST /api/auth/refresh` — Rotate refresh token
- `POST /api/auth/google` — Sign in with Google ID token
- `POST /api/auth/verify-email` — Verify email code
- `POST /api/auth/resend-verification` — Resend verification code
- `POST /api/auth/forgot-password` — Request password reset code
- `POST /api/auth/reset-password` — Reset password with code

### Profile (`/api/me`)
- `GET /api/me` — Get caller profile (includes `country_code`, `region`, `city`, `location_visible`, `area`, `district`, `state`, `profile_private`)
- `PATCH /api/me` — Update profile & location (`country_code` ISO alpha-2, `region`, `city`, `location_visible`; computes `city_key` server-side)
- `DELETE /api/me` — Permanently delete account
- `PATCH /api/me/password` — Change password
- `GET /api/me/stats` — Aggregated user stats
- `GET /api/me/export` — Export user data

### Competition & Global Locations
- `POST /api/competition/attempts` — Submit max-rep attempt (`pushup` / `pullup`)
- `GET /api/competition/attempts/mine` — List caller's submitted attempts
- `GET /api/competition/leaderboard` — Ranked verified attempts (`?exercise=pushup|pullup&period=week|all_time&scope=global|country|region|city|area|district|state&country_code=&region=&city=&page=&page_size=`); `period=week` uses Monday 00:00 UTC; non-global scopes require `location_visible=true`; respects `profile_private`
- `GET /api/locations/suggest` — Prefix autocomplete over distinct visible user locations (`?type=region|city&country_code=&q=`, max 10 results, rate-limited)
- `GET /api/admin/attempts/pending` — Admin list of pending attempts
- `PATCH /api/admin/attempts/{id}` — Admin verify/reject attempt

### Habits, Progress, Todos, Focus & Workouts
- `GET /api/habits`, `POST /api/habits`, `PATCH /api/habits/{id}`, `DELETE /api/habits/{id}`, `POST /api/habits/{id}/restore`
- `GET /api/progress`, `GET /api/progress/{date}`, `PUT /api/progress/{date}`, `DELETE /api/progress/{date}`
- `GET /api/todos`, `POST /api/todos`, `PATCH /api/todos/{id}`, `DELETE /api/todos/{id}`
- `GET /api/focus-sessions`, `POST /api/focus-sessions`
- `GET /api/calisthenics/skills`, `POST /api/calisthenics/skills/{skillId}/unlock`
- `GET /api/workouts/templates`, `GET /api/workouts/templates/{id}`, `POST /api/workouts/templates/{id}/clone`
- `GET /api/workouts/splits`, `POST /api/workouts/splits`, `GET /api/workouts/splits/active`, `POST /api/workouts/splits/deactivate`, `GET/PATCH/DELETE /api/workouts/splits/{id}`, `POST /api/workouts/splits/{id}/activate`
- `POST/PUT/PATCH/DELETE /api/workouts/splits/{id}/days...` and `/exercises...`
- `GET/POST /api/workouts/sessions`, `GET/PUT/DELETE /api/workouts/sessions/{id}`, `GET /api/workouts/exercise-names`, `GET /api/workouts/exercise-history/{name}`, `GET /api/exercises`

### Hunter System, Social & Telemetry
- `GET /api/quests/today`, `POST /api/quests/{id}/start`, `PUT /api/quests/{id}/progress`, `POST /api/quests/{id}/complete`, `GET /api/me/system`
- `GET /api/leaderboard`, `GET /api/users`, `GET /api/users/{id}/habits-summary`, `POST /api/users/{id}/kudos`
- `POST /api/events`, `GET /api/events/stats`, `GET /api/referrals/stats`

