# feat: CORS for the web app's origin (conduit-line/angular-realworld-example-app#1)

## What changed
- `common/cors.go` (new): a small CORS middleware, with no new dependency.
  - The allowed origins come from `CORS_ALLOWED_ORIGINS`, a comma-separated list of exact origins.
    Unset or empty means `http://localhost:4200`.
  - `*` allows any origin, but only when it is set explicitly, and the server logs a warning at start-up.
  - Preflight (`OPTIONS` + `Origin` + `Access-Control-Request-Method`) gets `204`. For an allowed origin it
    adds `Access-Control-Allow-Origin`, `-Methods: GET, POST, PUT, DELETE, OPTIONS`,
    `-Headers: Authorization, Content-Type`, `-Max-Age: 600` and `Vary: Origin`.
  - Every response to an allowed origin, including 401/404/422, carries `Access-Control-Allow-Origin`.
    Disallowed origins get no CORS headers, so the browser blocks them.
  - Requests without `Origin` (curl, spec suites) are unchanged. No `Allow-Credentials`: the token is sent
    as `Authorization: Token <jwt>`.
- `hello.go`: the routes moved verbatim from `main()` into `setupRouter(cors)`. The CORS middleware is
  registered first, so it runs before routing and `AuthMiddleware`, and also for unmatched paths.
- `readme.md`: `CORS_ALLOWED_ORIGINS` in "Environment Config", and a new "Run with the web app" section.
- `.env.example`: a commented `CORS_ALLOWED_ORIGINS` line.
- Tests: `common/cors_test.go`, `hello_test.go` (new).
- Run record: `docs/work/work-2612080504-bellows-4e1fe430/` (research, plan, contract, build log, review).

## Why
The web app could not call our API from the browser. The preflight `OPTIONS /api/articles` with
`Origin: http://localhost:4200` returned `404`, and responses carried no `Access-Control-Allow-Origin`,
so every call was blocked. Which origins to allow was decided by a person's answer
(2026-12-08T05:51:25Z): configurable, default localhost:4200, `*` only when set explicitly, with a warning.

## How it was tested
- Tests were written first against a pass-through stub and failed with the issue's bug: preflight 404,
  no headers.
- `go test -count=1 ./...`: ok (root, articles, common, users). `go vet ./...` clean, `gofmt -l .` empty
  (re-run in this phase).
- Router tests through `setupRouter` with a test DB:
  - preflight on `/api/user` without a token, `/api/articles`, a favorite route and an unmatched path → 204
    with headers;
  - disallowed origin; wildcard;
  - a registered user's requests carry ACAO; 401 carries ACAO with the unchanged body;
  - no-Origin requests unchanged.
- Contract tests: the hash of `contract.md` equals the agreed hash, and every contract example runs through
  the router and matches.
- Mutation probes in review, each caught by failing tests: removing the CORS registration, allowing every
  origin, letting preflights fall through.
- `bash scripts/run-spec-tests.sh bruno`: exit 0, 13 collections, all requests passed.
  The Hurl suite was not run locally (`hurl` not installed); see the CI `hurl-api-test` job.
- Manual: preflight from localhost:4200 → 204 with headers (was 404). `GET /api/user` without a token →
  401 + ACAO. `*` logs the start-up warning.

## Look at closely
- `hello.go`: the routes moved verbatim from `main()` into `setupRouter`. Only the `r.Use(CORS)` line is new.
- A preflight from a disallowed origin returns 204 without allow headers (contract §4a), not 403.
- `TestMain` in `hello_test.go` first deletes the test DB at `TEST_DB_PATH` (default `./data/gorm_test.db`).
- The Hurl suite was not run locally; check the CI `hurl-api-test` job.
- Keep the run folder `docs/work/work-2612080504-bellows-4e1fe430/` in the merge: `TestCORSContractHash`
  reads `contract.md` from it (decided by a person's answer, 2026-12-08T06:03:51Z).
- Accepted at go/no-go (not fixed):
  - origin match is exact and case-sensitive;
  - a config entry with a path is never matched and gets no warning;
  - gin's pre-existing "You trusted all proxies" warning.

## Already broken
None. The suite passed before and after the change.

## Other side
conduit-line/angular-realworld-example-app (configurable `apiUrl`). Agreed contract:
`docs/work/work-2612080504-bellows-4e1fe430/contract.md`, sha256
`267c9b3720b41c3bacfdaa0af01ffafd3a80e9edd869d3dc24ac03b06d99db1d` (round 3).

Refs conduit-line/angular-realworld-example-app#1

(No `Closes` line: the issue lives in the web app repo and the web app PR closes it. Decided by a
person's answer, 2026-12-08T06:06:50Z.)

## Go/no-go
**Go** (nothing left to fix). It accepts as they are: the Hurl suite not run locally (CI covers it),
case-sensitive origin matching, no warning for config entries with a path, and gin's pre-existing
trusted-proxies warning. Source: person's answer (accepted the recommendation), 2026-12-08T06:06:50Z,
flare `d11791b6-8d94-4755-bce7-0ecab0b62bc8`.

## Questions raised in this repository during the run
1. Plan, flare `9acfcdbf-…`: which origins to allow → env list, default localhost:4200, `*` only when
   explicit with a warning (person's answer, accepted recommendation, 2026-12-08T05:51:25Z).
2. Review, flare `a6db816e-…`: contract hash test reads the run folder → keep as is (person's answer,
   accepted recommendation, 2026-12-08T06:03:51Z).
3. Commit, flare `d11791b6-…`, go/no-go → Go (person's answer, accepted recommendation, 2026-12-08T06:06:50Z).
4. Commit, same flare, issue link line → `Refs`, the web app PR closes the issue (person's answer, accepted
   recommendation, 2026-12-08T06:06:50Z).
No gaps: every question raised in this repository has a recorded decision.
