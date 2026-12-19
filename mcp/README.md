# BrowserSync MCP (`cloudcookie-mcp`)

Stage 1 retains the Go MCP transport (stdio and Streamable HTTP) and authentication infrastructure, with **no browser data capabilities**. The executable does not accept a CloudCookie root key or connect to the sync server. Remove obsolete `CLOUDCOOKIE_E2E_KEY` and `CLOUDCOOKIE_SERVER_URL` from any prior MCP configuration before using this version. `tools/list` and `resources/list` return empty arrays; direct calls to any previous cookie, slot, bookmark or resource endpoint fail with a JSON-RPC error. The original CloudCookie protocol and matching libraries remain in the monorepo for compatibility tests.

Future history and bookmark access requires a separately approved, scoped, read-only grant. Website cookies, LocalStorage, login tokens, password data and browser encryption keys must never be exposed via MCP. OAuth tokens for authenticating MCP itself are separate transport credentials.

## Local verification

Use Go 1.26.12 or a newer patched toolchain.

```sh
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
CGO_ENABLED=0 go build -o cloudcookie-mcp .
printf '%s\n' '{"jsonrpc":"2.0","id":1,"method":"tools/list"}' | ./cloudcookie-mcp
```

Expected result: `{"jsonrpc":"2.0","id":1,"result":{"tools":[]}}`.

The default transport is stdio. HTTP is available for transport tests on loopback with `--transport=http --listen=127.0.0.1:6777`; configure a synthetic transport bearer token using `CLOUDCOOKIE_MCP_BEARER_TOKEN`. See `--help` for OAuth and JWKS options. Authentik authorization and user-scoped data endpoints are planned; no production deployment is part of this stage.
