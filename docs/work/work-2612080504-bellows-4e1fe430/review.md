# Review: CORS on the Go API (angular-realworld-example-app#1)

Diff reviewed: `git diff origin/main` (code: `common/cors.go`, `common/cors_test.go`, `hello.go`, `hello_test.go`,
`readme.md`, `.env.example`), plus this run folder.

## Issue points checked
- Preflight `OPTIONS /api/articles` + `Origin: http://localhost:4200` answered: 204 with allow headers (was 404). ✓
- CORS headers for the web app's origin on normal and error (401) responses. ✓
- Names and defaults agreed with the web app: contract round 3 AGREED, sha256 `267c9b37…db1d` equals the file;
  code matches every contract example (`hello_test.go`). No drift, so no `CONTRACT-DRIFT` message was sent. ✓
- Origin policy follows the person's answer (2026-12-08T05:51:25Z): env list, default localhost:4200, `*` only
  when set explicitly, with a start-up warning. ✓
- README documents the setting and how to run the API with the web app; `.env.example` updated. ✓
- Tests on the API side for the new behaviour. ✓ Must hold #1-9 in `plan.md`: each covered (see build-log.md).

## Mutation probe
1. Removed `r.Use(common.CORSMiddleware(cors))` from `setupRouter` → `TestRouterPreflightAllowedOrigin`,
   `...DisallowedOrigin`, `...Wildcard`, `TestRouterActualRequests` failed.
2. `allowed := true` (reflect every origin) → `TestRouterPreflightDisallowedOrigin`, `TestRouterActualRequests`,
   `TestCORSMiddlewarePreflightDisallowed`, `TestCORSMiddlewareActualRequest` failed.
3. Preflight `c.Next()` instead of `AbortWithStatus(204)` → the three router preflight tests and three
   middleware preflight tests failed.
Each fix restored afterwards; `git status` showed only the intended files.

## Suite result
`go test -count=1 ./...`: ok (root, articles, common, users). `go vet ./...` clean, `gofmt -l .` empty.
Bruno spec suite passed in implement (exit 0, 13 collections); the review change touches only a test.
Hurl not run here (binary missing; CI runs it). No pre-existing failures.

## Findings
1. **Stale test DB breaks `TestRouterActualRequests`** (a run interrupted before `TestDBFree` leaves
   `data/gorm_test.db` holding `corsuser`, so registration returns 422). Fixed: `TestMain` removes the test DB
   before `TestDBInit`. Proved: same stale DB fails on the old test, passes on the new one.
2. **Contract hash test reads the run folder** (`hello_test.go` → `docs/work/work-2612080504-bellows-4e1fe430/contract.md`).
   If run folders are not merged to `main`, or are cleaned up later, `TestCORSContractHash` fails on `main`.
   Asked: flare `a6db816e-6fa1-4893-8257-14f437de91ba`. Decided: keep the test as is; the run folder is merged
   with the PR. Source: person's answer (accepted the recommendation), 2026-12-08T06:03:51Z. → For the reviewer.
3. Origin match is exact and case-sensitive; a config entry like `HTTP://Localhost:4200` never matches
   (browsers send lowercase). Riskless, documented as "exact origins". → Accepted at go/no-go.
4. A config entry with a path (`https://a.example/app`) is silently never matched; no start-up warning.
   Riskless. → Accepted at go/no-go.
5. Pre-existing: gin warns "You trusted all proxies" at start-up. Unrelated to this issue. → Accepted at go/no-go.

Checked, no finding: no handler or request field added (whole-request and identifier checks do not apply); no
input the base accepted is refused (disallowed origins are still served, just without CORS headers; OPTIONS
preflight changes 404 → 204 only); no written data involved; no credentials header; `*` never the default;
`Vary: Origin` set whenever the response depends on Origin; requests without Origin are byte-for-byte unchanged
in headers.

## For the reviewer
- `hello.go`: routes moved verbatim from `main()` into `setupRouter`; only the `r.Use(CORS)` line is new.
- Preflight from a disallowed origin returns 204 without allow headers (contract §4a), not 403.
- `TestMain` in `hello_test.go` deletes the test DB at `TEST_DB_PATH` (default `./data/gorm_test.db`) first.
- Hurl suite was not run locally; check the CI `hurl-api-test` job.
- Keep the run folder `docs/work/work-2612080504-bellows-4e1fe430/` in the merge: `TestCORSContractHash` reads
  `contract.md` from it (decided, finding 2).

## Accepted at go/no-go
- Finding 3 (case-sensitive origin match), finding 4 (no warning for path entries), finding 5 (gin trusted
  proxies warning, pre-existing).
