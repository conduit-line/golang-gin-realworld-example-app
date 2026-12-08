# Review: issue #1, signed-out readers see `favorited`/`following` as true

Reviewed `git diff de2be2a` (the implementation is commit `2c8572f` on the run branch). No contract: one side.

## Issue points checked
1. An anonymous `GET /api/articles/:slug` returns `favorited:false` when someone else favourited the article. **Holds**
   (`TestArticleRetrieveAnonymousNotFavorited`).
2. The list and the single article agree for a signed-out reader. **Holds** (same test, `?author=` list assertion).
3. A test that fails today. **Holds**: both new tests failed on `de2be2a` (`build-log.md`) and fail under mutation (below).
4. Upstream #62: mentioned in the PR body only (plan decision). For the commit phase.
5. A short update on the issue linking the PR: for the commit phase.
- Must hold (plan.md), each holding:
  - anonymous `favorited:false`;
  - list and single agree;
  - `favoritesCount` unchanged (1);
  - the favouriter sees `true`;
  - another user sees `false`;
  - anonymous `following:false` on profile and article author, and the follower sees `true`.
- D1 (person's answer, 2026-12-08T05:51:51Z): the `isFollowing` fix is included and tested.

## Mutation probe
I ran each mutation against `go test -count=1 ./<pkg> -run Anonymous`, then restored the code. The tree matches `2c8572f`.

| # | Mutation | Result |
|---|---|---|
| M1 | Remove the zero-ID guard in `isFavoriteBy` only | pass (explicit columns still protect) |
| M2 | Restore the struct condition in `isFavoriteBy`, keep the guard | pass (the guard still protects) |
| M3 | Restore the original `isFavoriteBy` (no guard, struct condition) | **FAIL**: "Signed-out reader should see favorited=false" and the others |
| M4 | `isFavoriteBy` always returns `false` | **FAIL**: "The user who favorited should see favorited=true" |
| M5 | Restore the original `isFollowing` | **FAIL** in users ("Signed-out reader should see following=false") and articles ("...following=false on the author") |
| M6 | Remove the `isFollowing` guard only | pass (explicit columns still protect) |

The tests fail whenever the bug comes back. M1, M2 and M6 pass because the fix has two layers that each protect on
their own (see F1).

## Suite result
- `go test -count=1 ./...`: `articles` ok, `common` ok, `users` ok. The root package has no test files.
- `go vet ./...`: clean. `gofmt -l .`: no output. `golangci-lint`: not installed here.
- Pre-existing failures: none.

## Findings
- **F1 (Nit):** removing either the guard or the explicit columns alone does not fail any test, because each is enough by itself.
  No user-visible difference; this is defence in depth by design (plan decision on fix style). Destination: Accepted at go/no-go.
- **F2 (pre-existing, riskless):** `favoriteBy`, `unFavoriteBy`, `following` and `unFollowing` still use struct conditions,
  which would drop a zero ID. Only routes behind `AuthMiddleware(true)` reach them (`hello.go:48-52`), so the ID is never 0.
  Destination: Accepted at go/no-go.
- **F3 (pre-existing, riskless):** a database error other than "not found" in `isFavoriteBy`/`isFollowing` reads as `false`.
  The old code did the same in effect (zero `ID`). Destination: Accepted at go/no-go.
- **F4 (Nit):** comment author blocks use the same `ProfileSerializer`, so they are fixed by `isFollowing`, but no test
  targets comments directly. The serializer path is covered by the profile and article-author tests. Destination: Accepted at go/no-go.
- **F5 (process):** the run branch includes `docs/work/<run>/work.jsonl.lock`, an empty flock file the work-log appender
  creates. Destination: For the reviewer.
- **F6 (process):** the GitHub issue tool failed in research and plan, so the issue's comments have not been read.
  Destination: For the reviewer.
- Usual suspects:
  - Auth: read-only fix, with no new route or input.
  - Nil and empty: a zero `UserModel` and a zero `ArticleUserModel` are guarded and tested.
  - CORS: unchanged.
- Whole request first (step 5), identifiers (step 6), input the base accepted (step 7) and lasting changes (step 8):
  not applicable. No handler, request field or identifier parsing changed, and nothing is written.

## For the reviewer
- F5: the `work.jsonl.lock` file is platform tooling. Decide whether the PR should carry the run folder as it is, or whether
  the platform should handle it.
- F6: try reading issue #1's comments again before opening the PR, and check that nothing in them changes the scope.
- The PR body should name both fixes (`favorited` and `following`, the latter per D1, person's answer
  2026-12-08T05:51:51Z) and reference upstream `realworld-apps/golang-gin-realworld-example-app#62`.
- After the PR is up, post a short update on issue #1 that links it (the issue asks for this).

## Accepted at go/no-go
- F1: layered fix, each layer alone is enough; tests target the behaviour.
- F2: write-path helpers still use struct conditions, but only signed-in callers reach them.
- F3: a DB error reads as `false`, the same as before in effect.
- F4: no comment-specific anonymous `following` test; the shared serializer path is covered.
