# BrowserSync (DOM)

BrowserSync extends CloudCookie into one common browser environment per account, with independently authorized browser installations. Stage 1 retains protocol v1 and its encrypted SQLite slots while adding managed accounts and device registration. See [ROADMAP.md](ROADMAP.md) and [MEMORY.md](MEMORY.md) for the current scope and tests.

## Managed accounts and devices

The server defaults to managed mode. Set `CLOUDCOOKIE_ADMIN_TOKEN` through a secure environment/credential mechanism before starting it on loopback. Use TLS outside loopback; the extension rejects non-loopback HTTP when signed device identity is configured. The existing admin UI is for legacy client metadata; account and device management is available via the following administrator-authenticated JSON API.

| Method | Path | JSON body / result |
|---|---|---|
| POST | `/admin/accounts` | `{ "client_id": "<public account key>", "label": "Personal" }` → `account.account_id`, `client_id`, `label` |
| GET | `/admin/accounts` | `accounts` array |
| POST | `/admin/accounts/{account_id}/devices` | `{ "device_id": "<public browser device key>", "label": "Laptop Zen" }` → `device` |
| GET | `/admin/accounts/{account_id}/devices` | `devices` array with revoked status |
| POST | `/admin/accounts/{account_id}/devices/{device_id}/revoke` | Empty body; permanently revokes this public key for the account |

Every `/admin/*` API requires the administrator's `Authorization: Bearer …` header. The root key is never submitted to an administrator or stored on the server. In the extension's connection screen, generate/paste the account's CloudCookie root key, copy the derived Client ID and Browser Device ID, and give these **public IDs** to the administrator. The administrator creates or adopts the account and registers the installation. Connect after approval. Repeat with the same account root key and each installation's independent generated device key. Each browser installation has a distinct device ID, and uses the existing slot selection for its browser snapshots. Use distinct native browser profiles when different people share a computer, since the browser itself owns the native cookies, bookmarks and site storage. A revoked installation must generate a new identity and be explicitly registered again. The old device key stays revoked. A device may have retained previously decrypted data; revocation blocks further server access, and cannot erase remote copies or revoke website sessions.

Existing CloudCookie clients are supported by explicitly starting with `--allow-legacy-clients` (`BROWSERSYNC_ALLOW_LEGACY_CLIENTS=true`). Adoption into a managed account permanently requires device signatures even in legacy mode. Existing slot ciphertext and root keys are preserved, and SQLite schema v2 is installed on startup. Keep a consistent pre-upgrade backup before opening a real database; the old upstream binary rejects schema v2. New connection settings and device seed are local to the browser installation; legacy `storage.sync` settings are read for compatibility. Reconnect to save them locally; remove previously replicated keys from browser sync only after all installations have been migrated and recovery is verified.

MCP's browser data capabilities are disabled pending scoped access to history and bookmarks. The remaining README documents CloudCookie's retained storage and sync mechanics, with legacy-specific configuration clearly opt-in. No production service is deployed by this stage.

## CloudCookie

[CloudCookie][] is an end-to-end encrypted, multi-slot self-hosting browser cookies, `localStorage`, & bookmarks synchronization system inspired by [CookieCloud][]. It consists of a zero-knowledge Rust server and a cross-browser extension (Chrome MV3 & Firefox) built with WXT, React, and TypeScript.

The browser extension uploads cookies (and optionally per-site `localStorage`) & bookmarks of the current browser instance to the server automatically and periodically in the background. Each browser instance uploads data to its own "slot" so they won't conflict. The uploaded cookies, `localStorage`, & bookmarks can be imported to any other browser instance via the same extension on-demand at any time. You can choose to import cookies (with `localStorage` for the active tab) of the current browser tab website or all websites.

The [MCP transport](./mcp/README.md) does not expose browser data in BrowserSync stage 1.

- [CloudCookie](#cloudcookie)
- [Quick Start](#quick-start)
  - [Install Browser Extension](#install-browser-extension)
  - [Official Demo Server](#official-demo-server)
- [Features](#features)
- [Project Structure](#project-structure)
- [Guides](#guides)
  - [Run CloudCookie server with Docker Compose](#run-cloudcookie-server-with-docker-compose)
  - [Server Configuration](#server-configuration)
  - [Build and Run CloudCookie server](#build-and-run-cloudcookie-server)
  - [Build and Load the Browser Extension](#build-and-load-the-browser-extension)
  - [Server Tests](#server-tests)
  - [Extension Type-Check and Tests](#extension-type-check-and-tests)
  - [Build and Test MCP Server](#build-and-test-mcp-server)
- [License](#license)

---

## Quick Start

### Install Browser Extension

For BrowserSync managed accounts, build this fork (see Build and Load the Browser Extension). The original CloudCookie extension is for explicit legacy mode:

- [Chrome Web Store](https://chromewebstore.google.com/detail/cloudcookie/mepfaodpnpcfocghicbhpfobklcecedn)

<details>
<summary>Extension Screenshot</summary>

![Extension Popup Screenshot](./docs/screenshots/extension.png)

</details>

### Official Demo Server

An official public-mode instance is available at **<https://cloudcookie.sagan.me/>**. It's selectable directly from the browser extension's server dropdown):

- **Public Mode**: Anyone can connect and use it without prior registration or admin approval.
- **Demo / Evaluation / Test Only**: This server is provided strictly for demonstration, evaluation, and testing purposes. Stored data may be deleted or flushed at any time without prior notice.
- For production or persistent cookie synchronization, self-host your own `cloudcookie-server` instance.

---

## Features

- **Zero-Knowledge End-to-End Encryption**: The server never receives the root key (`e2e_key`) or encryption keys, and never performs server-side decryption.
- **Minimal Client Configuration (legacy)**: Two fields are required to connect a legacy browser—`server_url` (origin only) and a 256-bit `e2e_key` generated via CSPRNG.
- **Modern Fixed Cryptography** ([PROTOCOL.md](PROTOCOL.md)):
  - **Key Derivation**: HKDF-SHA256 (`RFC 5869`) with domain separation for authentication (`client-auth-ed25519`) and encryption (`e2e-xaes256gcm`).
  - **AEAD**: XAES-256-GCM (192-bit random nonce, 128-bit GCM tag) with AAD bound to `client_id`, `slot`, and `version`.
  - **Request Authentication**: Stateless Ed25519 signatures over `(action, client_id, slot, expected_version, timestamp, nonce, payload_sha256_hex)` with configurable timestamp freshness and optional nonce replay caching.
  - **Optimistic Concurrency Control**: Mandatory `expected_version` (CAS) on `update` requests.
- **Multi-Slot Storage**: Each client can manage multiple independent 0-based slots (e.g., Slot `0` for encrypted slot metadata/index, Slots `1+` for individual browser profiles/instances and bookmarks).
- **Per-Site Opt-In `localStorage` Sync**: Configure an exact-domain whitelist in Settings (stored encrypted in Slot `0` and shared across the `client_id`). An injected content script monitors whitelisted sites, canonicalizes snapshots with change-only timestamp updates, bundles them with cookies in Slots `1+`, and supports one-click overwrite import or JSON clipboard copy on `Base Domain` / `Domain` tabs.
- **Flexible Client Authorization**: Supports **Managed** accounts and, with explicit legacy compatibility, **Private**, **Approval**, and **Public** modes, plus a built-in Admin Web UI (`/admin.html`) and REST API (`/admin/*`).

## Project Structure

- [`server/`](server/) — Rust sync server (`cloudcookie-server`) built with Axum, Tokio, `ring`, and `aes-gcm`.
- [`ext/`](ext/) — Browser extension (`cloudcookie-ext`) built with WXT, React, Tailwind CSS, and `@noble/*` cryptography libraries.
- [`mcp/`](mcp/) — Standalone Go MCP transport (`cloudcookie-mcp`) without browser data capabilities.
- [`PROTOCOL.md`](PROTOCOL.md) — CloudCookie Protocol v1 specification, HTTP API, security model, and reference test vectors.
- [`ext/SCHEMA.md`](ext/SCHEMA.md) — Browser storage layout and encrypted Slot `0` / Slot `1+` JSON schemas.
- [`LICENSE`](LICENSE) — MIT License.

## Guides

### Run CloudCookie server with Docker Compose

Prebuilt multi-arch (`linux/amd64`, `linux/arm64`) images are published to GitHub Container Registry (`ghcr.io/sagan/cloudcookie`).

Sample `compose.yaml` with [Traefik](https://traefik.io/) reverse proxy labels:

```yaml
services:
  cloudcookie:
    image: ghcr.io/sagan/cloudcookie:latest
    container_name: cloudcookie
    restart: unless-stopped
    ports:
      - "127.0.0.1:6767:6767"
    environment:
      CLOUDCOOKIE_ADMIN_TOKEN: "${CLOUDCOOKIE_ADMIN_TOKEN:-}"
      # Optional: explicit upstream compatibility mode
      # BROWSERSYNC_ALLOW_LEGACY_CLIENTS: "true"
      # CLOUDCOOKIE_AUTO_REGISTER_PENDING: "true"
      # CLOUDCOOKIE_PUBLIC_MODE: "true"
    volumes:
      - ./data:/var/lib/cloudcookie
    labels:
      - "traefik.enable=true"
      - "traefik.http.routers.${COMPOSE_PROJECT_NAME}.rule=Host(`${DOMAIN:-cloudcookie.example.com}`)"
      - "traefik.http.routers.${COMPOSE_PROJECT_NAME}.entrypoints=websecure"
      - "traefik.http.routers.${COMPOSE_PROJECT_NAME}.tls=true"
      - "traefik.http.services.${COMPOSE_PROJECT_NAME}.loadbalancer.server.port=6767"
```

`.env` :

```sh
DOMAIN=cloudcookie.example.com
CLOUDCOOKIE_ADMIN_TOKEN=my-admin-token
```

Set `CLOUDCOOKIE_ADMIN_TOKEN` through your secret management mechanism. It is required in managed mode. Legacy compatibility mode retains upstream ephemeral-token behavior.

Open `https://<domain>/admin.html` and auth with the admin token to open Admin UI.

### Server Configuration

All options can be passed as CLI flags or environment variables:

| CLI Flag                     | Environment Variable                   | Default                | Description                                                         |
| ---------------------------- | -------------------------------------- | ---------------------- | ------------------------------------------------------------------- |
| `--listen`                   | `CLOUDCOOKIE_LISTEN`                   | `127.0.0.1:6767`       | Address and port to listen on. In docker image it's `0.0.0.0:6767`  |
| `--data-dir`                 | `CLOUDCOOKIE_DATA_DIR`                 | `/var/lib/cloudcookie` | Directory for client registry and encrypted blobs                   |
| `--admin-token`              | `CLOUDCOOKIE_ADMIN_TOKEN`              | _(required in managed mode)_ | Bearer token for `/admin/*` endpoints                               |
| `--private-mode`             | `CLOUDCOOKIE_PRIVATE_MODE`             | `false`                | Private mode for legacy access (when neither public nor auto-register is set) |
| `--auto-register-pending`    | `CLOUDCOOKIE_AUTO_REGISTER_PENDING`    | `false`                | Record unknown legacy `client_id`s as pending admin approval               |
| `--allow-legacy-clients`     | `BROWSERSYNC_ALLOW_LEGACY_CLIENTS`          | `false`                | Allow upstream clients with no managed account or device; managed accounts are always protected. |
| `--public-mode`              | `CLOUDCOOKIE_PUBLIC_MODE`              | `false`                | Automatically approve new `client_id`s                              |
| `--max-pending`              | `CLOUDCOOKIE_MAX_PENDING`              | `1000`                 | Maximum pending client registrations                                |
| `--max-slot`                 | `CLOUDCOOKIE_MAX_SLOT`                 | `1023`                 | Maximum 0-based slot index allowed per client                       |
| `--max-slots-per-client`     | `CLOUDCOOKIE_MAX_SLOTS_PER_CLIENT`     | _(unlimited)_          | Maximum number of stored slots per client                           |
| `--max-client-storage-bytes` | `CLOUDCOOKIE_MAX_CLIENT_STORAGE_BYTES` | _(unlimited)_          | Maximum total encrypted storage bytes per client                    |
| `--auth-window-secs`         | `CLOUDCOOKIE_AUTH_WINDOW_SECS`         | `300`                  | Allowed clock skew / request auth window in seconds                 |
| `--enable-nonce-cache`       | `CLOUDCOOKIE_ENABLE_NONCE_CACHE`       | `false`                | Enable in-memory `(client_id, nonce)` replay cache                  |
| `--max-body-bytes`           | `CLOUDCOOKIE_MAX_BODY_BYTES`           | `16777216`             | Maximum HTTP request body size in bytes (16 MiB)                    |
| `--rate-limit-per-min`       | `CLOUDCOOKIE_RATE_LIMIT_PER_MIN`       | `1000`                 | Maximum requests per minute per IP (`0` disables)                   |

### Build and Run CloudCookie server

Requires a Rust toolchain (`cargo`).

```sh
cd server
cargo build --release
```

Run in **managed** mode (default, accounts and devices must be registered via `/admin/*`):

```sh
CLOUDCOOKIE_ADMIN_TOKEN="your-secret-admin-token" \
./target/release/cloudcookie-server
```

Or run in **Approval** mode (unknown clients are queued as pending for admin approval) or **Public** mode (auto-approve new clients):

```sh
# Approval mode
./target/release/cloudcookie-server --allow-legacy-clients --auto-register-pending

# Public mode
./target/release/cloudcookie-server --allow-legacy-clients --public-mode
```

Data is stored in `/var/lib/cloudcookie` by default, which can be changed by `--data-dir` flag or `CLOUDCOOKIE_DATA_DIR` env.

A configured admin token is required in managed mode. Legacy mode retains upstream behavior.

Once running:

- **Sync endpoint**: `POST /`
- **Health check**: `GET /health`
- **Admin Web UI**: `GET /admin.html` (authenticate with your admin bearer token)

> **Production Note**: Deploy behind a TLS-terminating reverse proxy (HTTPS) so metadata and signed requests within `auth_window_secs` are protected in transit.

### Build and Load the Browser Extension

Requires Node.js and npm.

```sh
cd ext
npm install
npm run build
```

- For Firefox: `npm run build:firefox`
- For development with hot reload: `npm run dev` (or `npm run dev:firefox`)

To load in Chrome/Chromium:

1. Open `chrome://extensions` and enable **Developer mode**.
2. Click **Load unpacked** and select `ext/dist/chrome-mv3`.
3. Open the BrowserSync popup, enter your self-hosted server URL and generate or paste the 64-character hex root key. Register the displayed public Client ID and Browser Device ID via the managed account API above, then connect. The upstream public demo is available only through the explicit legacy preset.

### Server Tests

```sh
cd server
cargo test
```

### Extension Type-Check and Tests

```sh
cd ext
npm run compile
npm test
```

### Build and Test MCP Server

```sh
cd mcp
go test ./...
go build -o cloudcookie-mcp .
```

See [`mcp/README.md`](mcp/README.md) for configuration and MCP protocol details.

---

## License

This project is licensed under the [MIT License](LICENSE).

[CloudCookie]: https://github.com/sagan/CloudCookie
[CookieCloud]: https://github.com/easychen/CookieCloud
