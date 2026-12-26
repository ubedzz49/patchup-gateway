# Patch Up gateway

The single entry point for the API, adapted from the Unblur gateway. It verifies the HS256 JWT, sets `X-User-Id` and `X-User-Role` for the services, refuses `/admin/*` to anyone who is not an admin, and proxies by path prefix.

- `ROUTES`: JSON map of path prefix to upstream service URL.
- `PUBLIC_ROUTES`: comma-separated prefixes that need no token (`/auth`, `/public`).
- `JWT_SECRET`: shared with identity-service, which signs the tokens.

Suspended and banned accounts are refused at once with `403 account_blocked`, not just when their token expires. The gateway polls `BLOCKLIST_URL` (identity-service `/internal/users/blocked`) every 15 seconds and keeps the last good list if a fetch fails.

```
go test ./...
go build -o gateway ./cmd/gateway
```
