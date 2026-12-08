# Contract: Conduit web app ↔ Go API (CORS + configurable API URL)

Issue: conduit-line/angular-realworld-example-app#1. Provider: Go API. Consumer: Angular web app.
No JSON request/response body changes. The contract is about config names, defaults and HTTP headers.

## 1. API configuration (provider)

| Name | Kind | Default | Meaning |
|---|---|---|---|
| `CORS_ALLOWED_ORIGINS` | env var, comma-separated list | `http://localhost:4200` | Origins the browser may call the API from. |
| `PORT` | env var (exists) | `8080` | API port. API base URL for local dev: `http://localhost:8080/api`. |

- Each entry is an exact origin: scheme + host + optional port, no path, no trailing slash
  (`https://conduit.example.com`). Spaces around entries are trimmed; empty entries are ignored.
- Unset or empty → the default `http://localhost:4200` (the Angular dev server).
- `*` as an entry allows any origin. It is only used when someone sets it explicitly; the API logs a warning at
  start-up when it is set. (Default and wildcard policy are being confirmed by the team; see plan.md. The
  names and header behaviour below do not depend on that answer.)

## 2. Web app configuration (consumer)

| Name | Kind | Default | Meaning |
|---|---|---|---|
| `apiUrl` | web app setting; how it is set is the consumer's choice | `https://api.realworld.show/api` | API base URL, including `/api`, no trailing slash. |

- Running both locally: web app with `apiUrl = http://localhost:8080/api`, served from `http://localhost:4200`
  (matches the API default above, so no API config is needed).
- How `apiUrl` is set is the consumer's choice, pending a person's decision on the web app side: runtime
  `config.js` next to `index.html` setting `window.__CONDUIT_CONFIG__.apiUrl` (consumer's recommendation), or
  build-time `src/environments/environment*.ts`. The API side does not depend on it.

## 3. Auth header (unchanged, both sides)

`Authorization: Token <jwt>` (RealWorld spec). The web app must send this header, not cookies.
The API does not send `Access-Control-Allow-Credentials`; the web app must not use `withCredentials`.

## 4. CORS behaviour (provider), all paths

Applies to every request to the API, including `/api/user` and other auth-only routes, and including error
responses (401, 404, 422).

### 4a. Preflight: `OPTIONS` with `Origin` and `Access-Control-Request-Method`

Request:
```
OPTIONS /api/user HTTP/1.1
Origin: http://localhost:4200
Access-Control-Request-Method: PUT
Access-Control-Request-Headers: authorization,content-type
```
Response (allowed origin):
```
HTTP/1.1 204 No Content
Access-Control-Allow-Origin: http://localhost:4200
Access-Control-Allow-Methods: GET, POST, PUT, DELETE, OPTIONS
Access-Control-Allow-Headers: Authorization, Content-Type
Access-Control-Max-Age: 600
Vary: Origin
```
- Answered before routing and auth: never 401 or 404, for any path.
- With `*` configured: `Access-Control-Allow-Origin: *` (no `Vary: Origin`).

Response (origin not allowed, e.g. `Origin: https://evil.example`):
```
HTTP/1.1 204 No Content
Vary: Origin
```
No `Access-Control-Allow-*` headers, so the browser blocks the real request. No 403 body (browsers ignore it).

### 4b. Actual request with `Origin`

Request:
```
GET /api/articles HTTP/1.1
Origin: http://localhost:4200
Authorization: Token eyJ...
```
Response (allowed origin): the normal response and status, plus
```
Access-Control-Allow-Origin: http://localhost:4200
Vary: Origin
```
Origin not allowed: the normal response, with `Vary: Origin` and no `Access-Control-Allow-Origin`.
Example error case, allowed origin, no token on an auth route:
```
GET /api/user   Origin: http://localhost:4200
→ 401, Access-Control-Allow-Origin: http://localhost:4200, body {"errors":{"token":["is missing"]}} (unchanged)
```

### 4c. Requests without `Origin` (curl, Hurl/Bruno spec tests, server-to-server)

Unchanged: no CORS headers added, same status and body as today. `OPTIONS` without the preflight headers is
also unchanged (routed as today).

## 5. READMEs

- API `readme.md`: documents `CORS_ALLOWED_ORIGINS` and a "Run with the web app" section
  (`go run hello.go` on 8080; web app with `apiUrl = http://localhost:8080/api` on 4200).
- Web app README: documents `apiUrl` and links to the API README section for the API side.
