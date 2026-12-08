# Build log: issue #1, signed-out readers see `favorited`/`following` as true

Follows `plan.md`, with no deviations. No contract: one side.

## Files changed
- `articles/models.go`, `isFavoriteBy`: returns `false` for user ID 0, queries
  `favorite_id = ? AND favorite_by_id = ?` with explicit columns, and returns whether the query found a row (`err == nil`).
- `users/models.go`, `isFollowing`: returns `false` when either ID is 0, queries `following_id = ? AND followed_by_id = ?`
  with explicit columns, and returns `err == nil`. This is in scope per decision D1 (person's answer, 2026-12-08T05:51:51Z).
- `articles/unit_test.go`: new `TestArticleRetrieveAnonymousNotFavorited`.
- `users/unit_test.go`: new `TestProfileRetrieveAnonymousNotFollowing`.

## Tests added
- `TestArticleRetrieveAnonymousNotFavorited`: author A, reader R (favourites the article and follows A), and another user O.
  - Anonymous `GET /api/articles/:slug`: `favorited` false, `favoritesCount` 1, author `following` false.
  - Anonymous `GET /api/articles?author=A`: `favorited` matches the single-article response.
  - R's token: `favorited` true, author `following` true.
  - O's token: both false.
  - Model: `isFavoriteBy(ArticleUserModel{})` is false.
- `TestProfileRetrieveAnonymousNotFollowing`: F follows P.
  - Anonymous `GET /profiles/P`: `following` false.
  - F's token: `following` true.
  - Model: `UserModel{}.isFollowing(P)` is false.

## First failing run (tests written, fix not yet applied, base `de2be2a`)
`go test ./articles -run TestArticleRetrieveAnonymousNotFavorited` gave FAIL with these four assertions:
- "Signed-out reader should see favorited=false"
- "Signed-out reader should see following=false on the author"
- "List and single article should agree for a signed-out reader"
- "isFavoriteBy should be false for a signed-out user"

`go test ./users -run TestProfileRetrieveAnonymousNotFollowing` gave FAIL. The body was
`{"profile":{"username":"user4",...,"following":true}}`, which does not contain `"following":false`. The model assertion
"isFollowing should be false for a signed-out user" also failed.

Both tests failed for the reported reason: GORM drops the zero ID, so any favourite or follow matches.

## Final run (with the fix)
- Both new tests PASS.
- `go test -count=1 ./...`: `articles` ok, `common` ok, `users` ok. The root package has no test files.
- `go vet ./...`: clean.
- `gofmt -l .`: no output.
- `golangci-lint` is not installed in this environment, so it was not run.
- Diff search: no debug prints, no commented-out code, no TODOs.

## Checklist items
- Whole-request validation and nothing-changed tests (implement step 3): not applicable. No handler or request field changed.
  The fix is read-only and only touches query predicates.
- Concurrency: no Must hold property involves concurrent requests.
- Contract tests: not applicable, because there is no `contract.md` (one side).

## Notes for review
- `favoriteBy`, `unFavoriteBy`, `following` and `unFollowing` still use struct conditions. Only signed-in callers reach them,
  so a zero ID can't get through, and they were left unchanged (out of scope).
- A database error other than "record not found" now reads as "not favourited / not following". The old code effectively
  did the same, through a zero `ID`.
