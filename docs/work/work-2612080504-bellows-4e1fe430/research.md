# Research: run the web app against our own API (API side)

Issue: conduit-line/angular-realworld-example-app#1 (configurable API URL + CORS on the API).

## Issue points
1. The web app hard-codes `https://api.realworld.show/api` in `src/app/core/interceptors/api.interceptor.ts` (web app side).
2. The API has no CORS handling. A preflight `OPTIONS /api/articles` with `Origin: http://localhost:4200` returns 404.
   **Reproduced** (see Tests today).
3. Wanted: the API answers preflights and sends CORS headers for the web app's origin.
4. Wanted: both sides agree on names and defaults (env var names, which header carries the token).
5. Wanted: READMEs on both sides explain how to run the two together.
6. Wanted: tests on both sides.
7. Open question from the issue: which origins to allow, and whether that is configurable (wildcard vs production).
8. Deliverable: one PR per repo, then a short update on the issue linking both.

## Where (file:line)
- `hello.go:35` `r := gin.Default()`: the engine; no CORS middleware is registered anywhere.
- `hello.go:39` `r.RedirectTrailingSlash = false`. `HandleMethodNotAllowed` is off (gin default), so an OPTIONS on
  any route falls through to NoRoute and gives `404 text/plain`.
- `hello.go:41-53` the `/api` group; `hello.go:43` `AuthMiddleware(false)`, `hello.go:48` `AuthMiddleware(true)`.
  A CORS middleware must run before these, or preflights to auth routes (`/api/user`) would get 401.
- `hello.go:63` `os.Getenv("PORT")`: the only env read in main; config is env-based (`common/database.go:22` DB_PATH,
  `common/database.go:32` TEST_DB_PATH).
- `users/middlewares.go:13-27` `extractToken`: token comes from `Authorization: Token <jwt>` (case-insensitive
  prefix, line 16) or the `access_token` query param (line 21). So `Authorization` must be an allowed request header.
- `users/middlewares.go:50,65` 401 responses via `AbortWithStatusJSON`: error responses need CORS headers too,
  or the browser hides the error body from the web app.
- `readme.md:85-108` "Environment Config" lists env vars; `.env.example:1-9` is the template. New var(s) go in both.
- `go.mod:5-14`: no `gin-contrib/cors` dependency today. `access_token` query auth needs no CORS header.

## What the spec says
- RealWorld backend spec (endpoints/API response format): auth header is `Authorization: Token jwt.token.here`;
  JSON bodies. Endpoints use GET, POST, PUT, DELETE. The spec does not define CORS behaviour; CORS is a deployment
  concern, so the allowed origins/headers are ours to choose. No `realworld` folder is checked out; the Hurl/Bruno
  suites are fetched by `scripts/run-spec-tests.sh` and do not send `Origin`, so CORS must not break them.

## Tests today
- `go test ./...` (go1.26.10): `articles` ok, `common` ok, `users` ok; root package has no test files.
- Repro: built the API, ran on port 18080, then
  `curl -X OPTIONS /api/articles -H 'Origin: http://localhost:4200' -H 'Access-Control-Request-Method: GET'`
  → `HTTP/1.1 404 Not Found`. `GET /api/tags` with that Origin → 200 but no `Access-Control-Allow-Origin`.
- Spec suites (`bash scripts/run-spec-tests.sh hurl|bruno`) not run here (need network download); CI runs them.

## Sides touched
Both. API: CORS middleware, config, README, tests. Web app: configurable base URL, README, tests.
The web app repo is already in `roster` (entry project 18050ba6-…), so no peer message was sent this phase.

## Surprises
- Router setup lives in `main()` (`hello.go:24-70`), so it cannot be tested without refactoring a small
  `setupRouter()`-style function out of it, or by testing the middleware alone in `common`.

## Open questions (for the plan phase)
1. Which origins are allowed, and is it configurable? (issue's open question) Candidate: env var e.g.
   `CORS_ALLOWED_ORIGINS` (comma-separated), default `http://localhost:4200`; wildcard allowed only if set explicitly?
2. Env var name and default must be agreed with the web app (and the web app's own config name/default).
3. Use `github.com/gin-contrib/cors` (new dependency) or a small hand-written middleware?
4. Allowed headers (`Authorization`, `Content-Type`, others?), credentials (`Allow-Credentials` not needed: token
   is a header, not a cookie), and preflight `Max-Age`.
5. Preflight status code: 204 or 200?
6. Behaviour for a disallowed origin: no CORS headers (browser blocks) vs explicit 403.
