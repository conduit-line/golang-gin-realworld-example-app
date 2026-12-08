# fix: signed-out readers see favorited/following as true (#1)

## What changed
- `articles/models.go`, `isFavoriteBy`:
  - returns `false` for a signed-out user (ID 0);
  - otherwise looks the favourite up with explicit columns (`favorite_id = ? AND favorite_by_id = ?`);
  - checks the query error.
- `users/models.go`, `isFollowing`: the same fix. It returns `false` when either user ID is 0, queries with explicit
  columns (`following_id = ? AND followed_by_id = ?`) and checks the error.
- New tests:
  - `articles/unit_test.go`: `TestArticleRetrieveAnonymousNotFavorited`
  - `users/unit_test.go`: `TestProfileRetrieveAnonymousNotFollowing`

## Why
`GET /api/articles/:slug` with no `Authorization` header returned `"favorited": true` as soon as anyone had favourited
the article. `GET /api/articles` returned `false` for the same article.

GORM drops zero-valued fields from struct conditions. A signed-out reader has user ID 0, so the lookup became
"any favourite of this article". The list endpoint was correct only because its batch lookup returns early for ID 0.

`isFollowing` had the same flaw. Signed-out readers saw `"following": true` on any profile or article/comment author
that someone follows. It is fixed here too; including it was the person's answer of 2026-12-08T05:51:51Z.

Also reported upstream as `realworld-apps/golang-gin-realworld-example-app#62` (seen at `de2be2a`). No comment
was posted upstream.

## How it was tested
- **New tests fail before the fix and pass after it** (see `build-log.md`).
  - Signed-out reader: single article has `favorited:false` and `favoritesCount:1`, and the author has `following:false`.
  - The list and the single article agree.
  - The user who favourited and follows sees `true`/`true`; another signed-in user sees `false`/`false`.
  - Signed-out profile shows `following:false`; the follower's profile shows `true`.
  - Model checks: `isFavoriteBy(ArticleUserModel{})` and `UserModel{}.isFollowing(...)` are both false.
- **Mutation probe** (see `review.md`):
  - Restoring either original function fails the tests.
  - Making `isFavoriteBy` always return `false` fails the favouriter assertion.
- **Commands:** `go test -count=1 ./...` passes (articles, common, users ok). `go vet ./...` is clean. `gofmt -l .` prints nothing.
  `golangci-lint` was not available in the environment.

## Look at closely
- **F5 (fixed):** `work.jsonl.lock`, the empty lock file from the work-log tooling, was removed from the run folder.
- **F6 (retried, still unread):** the issue's comments could not be read. The GitHub issue tool failed in every phase, and
  the one retry in the commit phase (2026-12-08) failed too. The scope comes from the issue body as given in the run goal.
  Please check the issue's comments for anything that changes scope.
- The fix has two layers (an early return for user ID 0, and explicit columns). Each is enough by itself (F1).

## Already broken
- None. The suite passed on `de2be2a` before the change.

## Accepted at go/no-go (from review.md)
- F1: layered fix; removing one layer alone does not fail a test.
- F2: `favoriteBy`, `unFavoriteBy`, `following` and `unFollowing` still use struct conditions, but only signed-in
  routes (`AuthMiddleware(true)`) reach them.
- F3: a database error other than "not found" reads as `false`, as before in effect.
- F4: no comment-specific signed-out `following` test; the shared serializer is covered.

## After the PR is up
- Post a short update on issue #1 linking the PR (the issue asks for this).

## Go/no-go
- **Go after fixing F5, F6** (accepted recommendation `go_after_fixing`). F1-F4 were accepted as listed. Source: person's
  answer, 2026-12-08T06:00:26Z (flare f2e96615-57c9-44fa-9805-3abd2acc710e).
- F5: fixed. F6: retried once, the tool was still down, and the PR says so. Full suite re-run after these changes:
  `go test -count=1 ./...` passes (articles, common, users ok), `go vet ./...` is clean and `gofmt -l .` prints nothing.

## Questions raised in this repository during the run
- Flare 530eeadb-9efe-4d79-8ea1-68734f891784, D1 "also fix isFollowing?": decided `include_following` (accepted
  recommendation). Source: person's answer, 2026-12-08T05:51:51Z.
- Flare f2e96615-57c9-44fa-9805-3abd2acc710e, go/no-go: decided `go_after_fixing` (accepted recommendation). Source:
  person's answer, 2026-12-08T06:00:26Z.
- No gaps: every question has a recorded answer.

Closes #1
