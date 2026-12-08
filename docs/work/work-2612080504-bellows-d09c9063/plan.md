# Plan: issue #1, signed-out readers see `"favorited": true` on a single article

Source: `research.md` in this folder. No contract: one side (API only, and there are no peers in the roster).

## Changes, file by file
1. `articles/models.go`, `isFavoriteBy` (line 77):
   - Return `false` when `user.ID == 0` (a signed-out reader). This matches `BatchGetFavoriteStatus`.
   - Replace the struct condition with explicit columns:
     `Where("favorite_id = ? AND favorite_by_id = ?", article.ID, user.ID)`. A zero ID can then never be dropped.
   - Check the query error instead of reading `favorite.ID`: favourited means the row was found, with no error.
2. `articles/unit_test.go`, new regression tests (they fail on `de2be2a`):
   - `TestArticleRetrieveAnonymousNotFavorited`: user A creates and favourites an article. An anonymous
     `GET /api/articles/:slug` must give `"favorited":false` and `"favoritesCount":1`.
   - Same test, list case: anonymous `GET /api/articles` gives `"favorited":false` for that article, so list and single agree.
   - Same test, signed-in favouriter: `GET /api/articles/:slug` with A's token gives `"favorited":true`.
   - Same test, other signed-in user B: `"favorited":false`.
   - Model test: `article.isFavoriteBy(ArticleUserModel{})` is `false` after A favourites.
3. **In scope (D1 decided: include).**
   - `users/models.go`, `isFollowing` (line 115): same fix. Guard `u.ID == 0 || v.ID == 0`, explicit columns
     `following_id = ? AND followed_by_id = ?`, and check the error.
   - `users/unit_test.go`, new tests: A follows B. Anonymous `GET /api/profiles/B` gives `"following":false`, and
     `UserModel{}.isFollowing(B)` is `false`. A's token gives `"following":true`.
   - `articles/unit_test.go`: the anonymous single-article test also asserts the author block shows `"following":false` when
     someone follows the author.

## Scope
- In scope: the anonymous `favorited` flag on single-article responses, and its tests.
- In scope (D1): the anonymous `following` flag (`users/models.go` `isFollowing`) and its tests.
- Not changed: the serializers, middleware, list batching, and other uses of struct conditions where the zero value cannot occur.
  This is a minimal fix, not a refactor.

## Must hold
| Property | Production condition | Check |
|---|---|---|
| A signed-out reader sees `favorited: false` on `GET /api/articles/:slug` | No `Authorization` header, and the article is favourited by another user | `TestArticleRetrieveAnonymousNotFavorited`, single-article assertion (fails today) |
| The list and the single article agree for a signed-out reader | Same article, both endpoints, anonymous | The same test, list assertion |
| `favoritesCount` is unchanged by the fix | Anonymous, 1 favourite | Assert `"favoritesCount":1` |
| The user who favourited still sees `favorited: true` | A's valid token | The same test, A's assertion |
| Another signed-in user sees `false` | B's valid token, where B has never favourited | The same test, B's assertion |
| A signed-out reader sees `following: false` | No token, and the profile or author is followed by someone | The new users and articles anonymous tests |

## Commands
- `go test ./articles -run Anonymous -v`: run on the unfixed code first to show the new test fails, then after the fix.
- `go test ./...`, `go vet ./...`, `gofmt -l .` (the last must print nothing).

## Decisions
- **Fix style:** use both a zero-ID guard and explicit column conditions. I decided this myself because it is not a matter
  of preference. The guard matches `BatchGetFavoriteStatus` and avoids a query. Explicit columns protect any other caller
  that passes a zero ID.
- **Upstream #62:** we will not comment upstream. The goal asks only for an update on our issue #1, and posting to another
  organisation's repo is outward-facing and was not requested. The PR body will mention #62.
- **D1, whether to fix `isFollowing` in this PR:** decided: fix both `favorited` and `following` in this PR, each with its own
  test that fails first. Source: person's answer (accepted recommendation `include_following`) to flare
  530eeadb-9efe-4d79-8ea1-68734f891784, 2026-12-08T05:51:51Z.

## Open decisions
- No open decisions.
