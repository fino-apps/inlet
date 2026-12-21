# Inlet

English | [简体中文](README.zh-CN.md)

A compact dual-pane file manager and background transfer tool for Synology DSM. Browse local NAS shares alongside WebDAV cloud storage, queue parallel transfers, and run manual one-way syncs from a single shared admin workspace.

![Inlet Demo](docs/assets/demo.gif)

## Features

- **Dual-pane workspace** — Keep WebDAV cloud storage on the left and NAS shared folders on the right. Drag and drop across panes, multi-select (`Shift` / `Ctrl` / `⌘`), rename (`F2`), delete (`Delete`), filter, sort, and view item details.
- **Parallel transfers with separate quotas** — Downloads (`cloud → NAS`) and uploads (`NAS → cloud`) run in separate queues with up to **3 concurrent downloads** and **3 concurrent uploads**, preventing large downloads from blocking uploads. Overlapping target paths are automatically serialized to avoid conflicts.
- **Persistent activity & progress** — Each active item tracks its phase (`scan`, `verify`, `transfer`) and current file progress independently. Queued jobs survive restarts; interrupted jobs can be reviewed and retried. Finished records are pruned after 30 days.
- **Manual one-way sync** — Configure source and target folders and trigger sync on demand. Only missing items are copied (deletions are never propagated). Identical files are skipped via cached strong ETag digests or content hashing; differing same-name files are preserved as conflicts.
- **Safe WebDAV & atomic writes** — Uploads stream to temporary `.inlet-part-*` files and publish with non-overwriting `MOVE` (`Overwrite: F`). Downloads and NAS renames use atomic no-replace renames.
- **Light & dark themes** — Follows your preference with a single-click toggle in the top bar.

## Screenshots

| Dark Theme | Light Theme |
| :---: | :---: |
| ![Dark theme overview](docs/assets/overview-dark.png) | ![Light theme overview](docs/assets/overview-light.png) |

| Parallel Transfers | Sync Tasks |
| :---: | :---: |
| ![Parallel transfer activity](docs/assets/transfers.png) | ![Sync tasks panel](docs/assets/tasks.png) |

## Install & Use on DSM

**Requirements:** x86_64 Synology NAS running DSM `7.2-72806` or later.

1. Open **Package Center → Manual Install** and upload `inlet-<version>-dsm7-x86_64.spk` from the release page (or `.fino/release/` when built locally). Sign in as an administrator over HTTPS and open **Inlet** from the main menu.
2. In **Control Panel → Shared Folder → Edit → Permissions**, switch to **System internal user** and grant `inlet` read/write (or read-only for upload-only sources) access to the target folders. Return to Inlet, re-detect, and add your folders.
3. Add a WebDAV connection with its name, full URL (e.g., `https://cloud.example.com/dav/`), username, and password. Leave the password blank when editing only the name; changing the URL or username requires re-entering it.
4. Select items and drag them to the opposite pane, or use the **Copy** button in the selection bar. Shortcuts: `Enter` / double-click to open, `F2` to rename, `Delete` to confirm deletion, `Esc` to clear selection.
5. Open **Sync Tasks** to create a one-way task and click **Sync Now** whenever needed.

## Operations & Notes

- **Access control** — Served through DSM nginx at `/inlet/` proxying to `127.0.0.1:8082`. Every API request checks the DSM session and `administrators` group; write requests also enforce same-origin.
- **Backups** — Stop the package and back up `/var/packages/inlet/var/`, especially `inlet.db` (SQLite WAL) and `inlet.env` (contains the AES-GCM credential encryption key). Never commit or log the key.
- **Logs** — Check `/var/log/synopkg.log` for installation issues and `sudo journalctl _SYSTEMD_USER_UNIT=pkguser-inlet.service -n 100` for runtime logs.
- **WebDAV compatibility** — Uses Basic auth. If you see redirects, verify the path and enable local proxy mode on AList / OpenList if applicable. Stalled transfers abort after 2 minutes without progress; check for leftover `.inlet-part-*` files if the process was forcefully killed.
- **System exclusions** — `@eaDir`, `#recycle`, `#snapshot`, and temporary transfer files are automatically skipped during browsing and recursive sync.

## Development

**Prerequisites:** Go `1.27.5+`, Fino, `protoc-gen-go`, `protoc-gen-go-grpc`, Node.js `20.19+` (or `22.12+`), `npm`, OpenSSL, and `tar` (plus `zig` for building the SPK).

```sh
fino doctor --output=. --targets=api,service,frontend
fino build --output=. --targets=api,service,frontend
(cd go && go test ./...)
(cd backend && go test ./...)
(cd frontend && npm ci && npm run build)
bash deploy/synology/build.sh
```

Key references: [proto](proto/inlet/v1/inlet.proto), [API docs](docs/), [OpenAPI](openapi/inlet/v1/inlet.yaml), [workspace service](backend/internal/inlet/domain/service/), [WebDAV adapter](backend/internal/inlet/infra/webdav/), [credential vault](backend/internal/inlet/infra/vault/), and [requests.http](requests.http).

### Local Preview

Local mode skips DSM auth and is intended for trusted development machines only.

```sh
cd backend
if [ ! -f .env ]; then
  (umask 077; printf 'INLET_WEBDAV_CREDENTIAL_KEY=%s\n' "$(openssl rand -base64 32)" > .env)
fi
go run ./cmd/inlet-server
```

In another terminal, start the frontend dev server (proxies API requests to `127.0.0.1:31131`):

```sh
cd frontend && npm run dev
```

## License

Licensed under the [Apache License, Version 2.0](LICENSE).
