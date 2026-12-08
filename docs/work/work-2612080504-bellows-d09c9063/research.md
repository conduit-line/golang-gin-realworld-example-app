# Research: issue #1, signed-out readers see `"favorited": true` on a single article

## Issue points
1. `GET /api/articles/:slug` with no `Authorization` header returns `"favorited": true` once anyone has favourited the article.
2. Expected `"favorited": false`, because a signed-out reader has favourited nothing.
3. `GET /api/articles` returns `false` for the same article, so the list and the single article disagree.
4. No test covers the signed-out case. The fix must come with a test that fails today.
5. Also reported upstream as `realworld-apps/golang-gin-realworld-example-app#62`, seen at `de2be2a` (our HEAD).
6. Once the PR is up, post a short update on the issue that links it.
- **Reproduced** at `de2be2a` with a throwaway test (since deleted): one user creates and favourites an article.
  Anonymous `GET /api/articles/:slug` returns `"favorited":true`, and anonymous `GET /api/articles/` returns `"favorited":false`.
- The GitHub issue tool could not reach the server, so the issue text comes from the run goal. Comments were not read.

## Where (file:line)
- `articles/routers.go:99` `ArticleRetrieve` builds `ArticleSerializer{c, articleModel}` and calls `Response()`.
- `articles/serializers.go:68` and `:80` `ArticleSerializer.Response` reads `my_user_model`, which is the zero `UserModel` when signed out
  (set by `users/middlewares.go:45`). It then calls `isFavoriteBy(GetArticleUserModel(myUserModel))`.
- `articles/models.go:55-58` `GetArticleUserModel` returns a zero `ArticleUserModel` (ID 0) for user ID 0.
- `articles/models.go:77-85` `isFavoriteBy` is the **root cause**. It queries `db.Where(FavoriteModel{FavoriteID: article.ID, FavoriteByID: user.ID})`.
  GORM drops zero-valued fields from struct conditions, so `FavoriteByID: 0` disappears. The query becomes
  "any favourite of this article", and `favorite.ID != 0` is then true.
- `articles/models.go:113-115` `BatchGetFavoriteStatus`, used by the list in `articles/serializers.go:144-146`, returns early
  when `userID == 0`. That is why the list is correct.
- Other callers of `ArticleSerializer.Response` (create, update, favourite and unfavourite at `articles/routers.go:39,113,214,230`)
  always have a signed-in user, so they are not affected.

## What the spec says
- RealWorld endpoints spec: `GET /api/articles/:slug` takes no authentication and returns a single article. `favorited` belongs
  to the current user, so without a current user it is `false`. This matches the list endpoint, where "Auth is optional".
- The `realworld` folder (Hurl/Bruno suite) is not checked out in this repo, so this comes from the online spec.

## Tests today
- `go test ./...` passes: `articles`, `common` and `users` are all `ok`. The root package has no test files.
- `articles/unit_test.go:839` `TestArticleRetrieveEndpoint` only does an anonymous GET of an article nobody favourited, so it
  cannot catch the bug. `articles/unit_test.go:105-124` tests `isFavoriteBy` only with a real user.

## Sides touched
- **API only.** The bug is in the serializer and model query. The web app shows what the API returns and needs no change.
  The run roster holds only this repo and `ps_a2a_list_peers` returned no peers, so no peer message was sent.

## Surprises
- **Same bug class in follows.** `users/models.go:115-122` `isFollowing` uses the same struct-condition pattern. With a zero
  `UserModel` (signed out), `FollowedByID: 0` is dropped. I confirmed this with a throwaway test (since deleted): user A follows B, then
  `UserModel{}.isFollowing(B)` returns `true`. So signed-out readers likely see `"following": true` on any author someone
  follows. That covers `GET /api/profiles/:username`, the article `author` block and the comment `author` block
  (`users/serializers.go:46`). The issue does not mention it.
- `isFavoriteBy` and `isFollowing` ignore the query error. Zero-ID guards like `BatchGetFavoriteStatus` would also skip the query.

## Open questions
1. Scope: fix the sibling `isFollowing` bug in this PR (same root cause, same kind of fix and test), or leave it to a
   separate issue? The recommendation is to include it: it is small, it has the same cause, and the issue asks that signed-out readers be correct.
2. Fix style: add a zero-ID guard (`if user.ID == 0 { return false }`, matching `BatchGetFavoriteStatus`), use explicit
   column conditions (`Where("favorite_id = ? AND favorite_by_id = ?", ...)`), or both. The recommendation is both.
3. Upstream #62: mention it in the PR only, or also comment upstream? The goal asks only for an update on our issue #1.
