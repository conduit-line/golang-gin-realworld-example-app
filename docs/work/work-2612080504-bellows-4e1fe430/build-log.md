# Build log: CORS on the Go API (angular-realworld-example-app#1)

## Files changed
- `common/cors.go` (new): `DefaultCORSOrigin`, `CORSConfig`, `ParseAllowedOrigins`, `CORSConfigFromEnv`
  (logs a warning when `*` is set), `CORSMiddleware`.
- `hello.go`: routes moved unchanged from `main()` into `setupRouter(cors common.CORSConfig)`;
  `r.Use(common.CORSMiddleware(cors))` is registered first; `main()` passes `common.CORSConfigFromEnv()`.
- `common/cors_test.go` (new), `hello_test.go` (new, package main, test DB via `TestDBInit`/`TestDBFree`).
- `readme.md`: `CORS_ALLOWED_ORIGINS` in "Environment Config", new "Run with the web app" section.
- `.env.example`: commented `CORS_ALLOWED_ORIGINS` line.
- Run folder: `contract.md` (round 3 fix, see below), `plan.md` (round 3 recorded).

## Tests added
- `common`: `TestParseAllowedOrigins` (unset/blank/spaces/trailing `/`/several/`*`), `TestCORSConfigFromEnv`
  (default never `*`), `TestCORSMiddlewarePreflightAllowed` (every §4a header, no credentials, handler not
  reached), `...PreflightDisallowed`, `...ActualRequest`, `...NoOrigin`, `...Wildcard`.
- root: `TestCORSContractHash`, `TestRouterPreflightAllowedOrigin` (OPTIONS on `/api/user` without token,
  `/api/articles`, `/api/articles/:slug/favorite`, an unmatched path → all 204 with headers),
  `TestRouterPreflightDisallowedOrigin`, `TestRouterPreflightWildcard`, `TestRouterActualRequests`
  (register → token → GET /api/articles and /api/user with ACAO; disallowed origin; 401 with ACAO and body),
  `TestRouterNoOrigin`.
- Must hold #1-9 from `plan.md` are each covered by the tests above (#6 also by the Bruno suite).

## First failing run (tests written against a pass-through stub of `common/cors.go`)
`go test . ./common`: FAIL in both packages. Router: `TestRouterPreflightAllowedOrigin` expected 204,
actual 404 (the issue's bug), ACAO/Allow-* headers empty; `...Disallowed`, `...Wildcard`,
`TestRouterActualRequests` failed on missing headers/status. `common`: all six CORS tests failed (empty
config, no headers). `TestRouterNoOrigin`, `TestCORSMiddlewareNoOrigin` and the hash test passed, as expected.

## Final runs
- `go test -count=1 ./...`: ok (root, articles, common, users).
- `go vet ./...`: clean. `gofmt -l .`: no files.
- `bash scripts/run-spec-tests.sh bruno`: exit 0, 13 collections, every request passed.
- `bash scripts/run-spec-tests.sh hurl`: not run, `hurl` is not installed here (CI runs it).
- Manual: built and ran on :18080 with default config.
  `OPTIONS /api/articles` + `Origin: http://localhost:4200` + `Access-Control-Request-Method: GET` → 204 with
  Allow-Origin/Methods/Headers/Max-Age and `Vary: Origin` (was 404 in research).
  `GET /api/user` with Origin, no token → 401 + ACAO. `GET /api/tags` without Origin → no CORS headers.
  With `CORS_ALLOWED_ORIGINS='*'` the start-up warning is logged. Servers stopped afterwards.

## Contract tests
- Hash test: `TestCORSContractHash` checks `contract.md` against
  `267c9b3720b41c3bacfdaa0af01ffafd3a80e9edd869d3dc24ac03b06d99db1d`: pass.
- Examples: each example in §4a (allowed, disallowed, `*`), §4b (allowed with token, disallowed, 401) and
  §4c (no Origin, plain OPTIONS) runs through `setupRouter` in `hello_test.go` and matches: pass.
  Examples are encoded in the tests, not parsed from the file; the hash test pins the file they came from.

## Deviations from the plan
- Contract round 3: running the §4b 401 example showed its body was wrong in the contract (string instead
  of the API's existing array `{"errors":{"token":["is missing"]}}`). Fixed the example only, re-offered,
  web app replied AGREED `267c9b37…` (message `a5143aac-…`). Recorded in `plan.md`.
- No request-validation or concurrency tests: the change adds no handler and no field, and writes nothing;
  the middleware is stateless (config read once at start-up).
