# Plan: CORS on the Go API (API side of angular-realworld-example-app#1)

Based on `research.md`. Contract: `contract.md` in this folder (API is the provider).

## Changes, file by file

1. `common/cors.go` (new): a small hand-written gin middleware.
   - `type CORSConfig struct { AllowedOrigins []string; AllowAll bool }`
   - `func ParseAllowedOrigins(raw string) CORSConfig`: split on `,`, trim spaces and a trailing `/`, drop empty
     entries; `*` sets `AllowAll`; empty result → default `http://localhost:4200`.
   - `func CORSConfigFromEnv() CORSConfig`: reads `CORS_ALLOWED_ORIGINS`; logs a warning when `*` is set.
   - `func CORSMiddleware(cfg CORSConfig) gin.HandlerFunc`, behaviour exactly as contract §4:
     no `Origin` → `c.Next()` untouched; with `Origin` → add `Vary: Origin`, and `Access-Control-Allow-Origin`
     when allowed (`*` when AllowAll); preflight (`OPTIONS` + `Origin` + `Access-Control-Request-Method`) →
     allowed: add Allow-Methods / Allow-Headers / Max-Age 600; both cases `AbortWithStatus(204)`.
2. `hello.go`: move router building out of `main()` into `func setupRouter(cors common.CORSConfig) *gin.Engine`
   (same routes, same order, `RedirectTrailingSlash = false`), with `r.Use(common.CORSMiddleware(cors))`
   registered first, before any group, so it runs before `AuthMiddleware` and also on NoRoute.
   `main()` calls `setupRouter(common.CORSConfigFromEnv())`. No other behaviour changes.
3. `common/unit_test.go` or new `common/cors_test.go`: unit tests for parsing and the middleware.
4. `hello_test.go` (new, package main): router-level tests through `setupRouter` with a test DB
   (`common.TestDBInit()` / `TestDBFree()` + `Migrate`).
5. `readme.md`: add `CORS_ALLOWED_ORIGINS` to "Environment Config" (readme.md:85-108), and a short
   "Run with the web app" section (API on 8080, web app `apiUrl = http://localhost:8080/api` on 4200,
   production example with an explicit origin list; wildcard warning).
6. `.env.example`: add a commented `CORS_ALLOWED_ORIGINS=http://localhost:4200` line.

No new dependency (decided, see below). No JSON shape changes. No changes to auth, models or other routes.

## Decisions made here (not open)

- Hand-written middleware instead of `github.com/gin-contrib/cors`: ~50 lines, no new module or `go.sum`
  churn, and the behaviour we need is small and fully pinned by the contract and tests.
- Preflight answers `204 No Content`; `Max-Age: 600`; allowed methods `GET, POST, PUT, DELETE, OPTIONS`;
  allowed headers `Authorization, Content-Type` (the only ones the web app sends per RealWorld spec).
- No `Access-Control-Allow-Credentials`: the token travels in a header, not a cookie.
- Disallowed origin: no CORS headers (browser blocks), not a 403; preflight still terminated with 204 so it
  never falls through to routing/auth. Matches what common CORS libraries do.
- Requests without `Origin` are untouched, so the Hurl/Bruno spec suites and curl usage do not change.
- Origin match is exact string match after trimming; no pattern/subdomain wildcards (not asked for).

## Must hold

| # | Property | Condition | Check |
|---|---|---|---|
| 1 | Preflight from an allowed origin gets 204 + allow headers | on an auth-only route (`OPTIONS /api/user`), no token | `hello_test.go`: OPTIONS /api/user with Origin localhost:4200 → 204, ACAO = origin, Allow-Headers contains Authorization |
| 2 | Preflight never 404s | on a route that has no OPTIONS handler (`/api/articles`, the issue's repro) | `hello_test.go`: OPTIONS /api/articles → 204 |
| 3 | Error responses carry CORS headers | allowed origin, 401 from AuthMiddleware | `hello_test.go`: GET /api/user, no token → 401 with ACAO |
| 4 | Actual requests carry ACAO + Vary | allowed origin, anonymous GET /api/tags | `hello_test.go`: 200, ACAO = origin, `Vary: Origin` |
| 5 | Disallowed origin gets no ACAO | preflight and actual request from `https://evil.example` | middleware + router tests: no `Access-Control-Allow-Origin` |
| 6 | No-Origin requests unchanged | curl / spec suites (no Origin header) | test: GET /api/tags without Origin → no CORS headers; `scripts/run-spec-tests.sh hurl` if network allows (CI runs it) |
| 7 | Config parsing | unset, empty, spaces, trailing `/`, several origins, `*` | `common` table test for `ParseAllowedOrigins` |
| 8 | Wildcard only when set | `CORS_ALLOWED_ORIGINS=*` | middleware test: ACAO `*`; default config never yields `*` |
| 9 | Contract headers exact | allowed preflight | middleware test asserts every header value in contract §4a |

## How we prove it

- `go test ./...` (all packages, including new `hello_test.go` and `common` CORS tests).
- `go vet ./...` and `gofmt -l .` clean (`scripts/gofmt.sh`).
- Manual repro from research: build, run on a spare port, curl the preflight with `Origin: http://localhost:4200`
  → 204 with headers (was 404); stop the server afterwards.
- `bash scripts/run-spec-tests.sh hurl` if the network allows; otherwise note it is left to CI.

## Out of scope

Web app changes (peer repo), any change to response bodies, cookies/credentials, per-route CORS rules.

## Contract

- Round 1: `contract.md` sha256 `e3d62a3e61c2c76b0a1e05b1137eae5acb6a77b910b43ba06270ae8aa6e8167e`,
  offer `1f40f1af-a6da-4197-b072-ae8db143127b`, sent to the web app (18050ba6-…) as message
  `44cd2ca5-7acf-4a82-9668-067503c7af7b`. Reply: OPTION (message `3fde92f0-…`): make §2 `apiUrl` Kind
  mechanism-neutral and drop the build-time recommendation (web app recommends runtime `config.js`).
- Round 2: §2 changed as asked; sha256 `e3137bec02f97675a2f2bbc3328eac53959dfe6308b24f283c08356a608556cd`,
  offer `155c07c6-2ae3-4582-b2d9-6ea7f7db7572`, message `120bb088-e4ee-4723-95fc-2381ec0df805`.
  Reply: AGREED `e3137bec02f97675a2f2bbc3328eac53959dfe6308b24f283c08356a608556cd` (message `f9c84e3e-…`), round 2.
- Round 3 (changed in implement: the §4b 401 example body was wrong; the API returns
  `{"errors":{"token":["is missing"]}}`, unchanged behaviour): sha256
  `267c9b3720b41c3bacfdaa0af01ffafd3a80e9edd869d3dc24ac03b06d99db1d`, offer `140c341e-…`, message `0b728d55-…`.
  Reply: AGREED `267c9b3720b41c3bacfdaa0af01ffafd3a80e9edd869d3dc24ac03b06d99db1d` (message `a5143aac-…`).

## Open decisions

1. Allowed-origins policy (issue's open question): asked by flare. Recommendation: configurable via
   `CORS_ALLOWED_ORIGINS`, default `http://localhost:4200`, `*` only when explicitly set (logged warning).
   Flare `9acfcdbf-e564-4cd7-98b2-5502b7700d78`, question `a48dfd0b-…`.
   **Decided:** configurable via `CORS_ALLOWED_ORIGINS` (comma-separated), default `http://localhost:4200`, `*`
   only when set explicitly, with a start-up warning. Source: person's answer (accepted the recommendation),
   2026-12-08T05:51:25Z. This is what agreed contract §1 already says, so the contract needs no new round.
