# Patch Up gateway

The single entry point for the API, adapted from the Unblur gateway. It verifies the HS256 JWT, sets `X-User-Id` and `X-User-Role` for the services, refuses `/admin/*` to anyone who is not an admin, and proxies by path prefix.

- `ROUTES`: JSON map of path prefix to upstream service URL.
- `PUBLIC_ROUTES`: comma-separated prefixes that need no token (`/auth`, `/public`).
- `JWT_SECRET`: shared with identity-service, which signs the tokens.

```
go test ./...
go build -o gateway ./cmd/gateway
```
