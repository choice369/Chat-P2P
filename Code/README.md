# chat-p2p — Code

Thư mục này là root của project **chat-p2p** (Go + Wails + React). Thông tin nhóm và repo xem tại [README của repo](../README.md).

## Kiến trúc

- `main.go` — điểm khởi động: nhúng `frontend/dist`, gọi `bootstrap.New()` rồi `bootstrap.Run(...)`.
- `app.go` — `App` struct bind với Wails, callback vòng đời (`startup`, `shutdown`, `beforeClose`) và forward mọi event từ `shared/events` ra frontend qua `runtime.EventsEmit`.
- `backend/bootstrap/` — lắp ráp config, shared services rồi khởi chạy Wails; là nơi wire database, storage, crypto, networking và các module khi các nhánh khác merge.
- `backend/shared/` — dùng chung:
  - `config` — nạp cấu hình từ default, file JSON và biến môi trường; validate port, log level, địa chỉ bootstrap peer.
  - `logger` — khởi tạo `log/slog` theo level, helper `WithComponent`.
  - `errors` — `AppError{Code, Message, Err}` với bộ mã lỗi (`NOT_FOUND`, `INVALID_INPUT`, `UNAUTHORIZED`, `CONFLICT`, `PEER_OFFLINE`, `TIMEOUT`, `IO`, `CHECKSUM_MISMATCH`, `CANCELED`, `INTERNAL`), helper `New/Newf/Wrap/Wrapf/CodeOf/Is`.
  - `events` — `EventBus` thread-safe (`Subscribe`, `SubscribeAll`, `Publish`), hằng số topic và payload struct camelCase (`peer.*`, `auth.*`, `chat.updated`, `message.*`, `group.updated`, `file.*`, `notification.created`).
- `backend/modules/` — nghiệp vụ theo miền: auth, user, peer, chat, message, group, file, notification.
- `backend/infrastructure/` — networking (P2P), database, storage, crypto.
- `frontend/src/` — React: components, hooks, stores, types và các module auth/chat/contacts/groups/files/settings.
  `frontend/dist/index.html` hiện là placeholder được nhúng để build được; sẽ được thay bằng build thật khi nhánh `feature/frontend-app` merge.
- `.github/workflows/` (ở root repo) — CI và release; GitHub chỉ đọc workflow tại root nên đã chuyển từ `Code/.github/workflows/`.

## Cấu hình

Thứ tự ưu tiên: **default < file JSON < biến môi trường**. File cấu hình lấy theo thứ tự: tham số `path` truyền vào `config.Load(path)` → `CHAT_P2P_CONFIG` → `<DataDir>/config.json` (bỏ qua nếu không tồn tại).

| Biến môi trường | Mặc định | Mô tả |
| --- | --- | --- |
| `CHAT_P2P_CONFIG` | — | Đường dẫn file cấu hình JSON |
| `CHAT_P2P_LISTEN_PORT` | `9000` | Cổng TCP lắng nghe kết nối P2P |
| `CHAT_P2P_DISCOVERY_PORT` | `9999` | Cổng UDP quảng bá tìm peer trong LAN |
| `CHAT_P2P_DATA_DIR` | `<UserConfigDir>/chat-p2p` | Thư mục dữ liệu ứng dụng |
| `CHAT_P2P_LOG_LEVEL` | `info` | `debug` \| `info` \| `warn` \| `error` |
| `CHAT_P2P_BOOTSTRAP_PEERS` | trống | Danh sách `host:port` cách nhau bởi dấu phẩy |
| `CHAT_P2P_AUTO_ACCEPT_FILES` | `false` | Tự động nhận file |

File cấu hình JSON dùng khóa camelCase: `listenPort`, `discoveryPort`, `dataDir`, `logLevel`, `bootstrapPeers`, `autoAcceptFiles`.

## Yêu cầu môi trường

- Go `1.27.1` (theo `go.mod`), Wails CLI v2 (`go.mod` đang dùng `github.com/wailsapp/wails/v2` v2.17.1).
- Node.js 22+ và npm (khi làm việc với frontend / tooling ESLint).
- Linux cần `libgtk-3-dev` và `libwebkit2gtk-4.0-dev` để build Wails.

## Chạy & kiểm thử

```bash
cd Code

# Backend
go mod download
go vet ./...
go test ./...
go build ./...

# Build shell Wails (khi chưa có frontend thật)
wails build -s -skipbindings

# Sau khi nhánh frontend-app merge: build đầy đủ và chạy dev
wails build
wails dev

# Lint
golangci-lint run          # cấu hình ở .golangci.yml
npm ci && npm run lint:js  # ESLint cho tooling JS
```

## CI/CD

- `.github/workflows/ci.yml` (root repo): chạy khi push `main`/mở PR — Go vet + test, golangci-lint, ESLint + build frontend (nếu có `frontend/package.json`), cuối cùng build Wails trên Linux.
- `.github/workflows/release.yml`: chạy khi push tag `v*` hoặc thủ công — build Windows/Linux, upload artifact và đính kèm GitHub Release.

## TODO

- [x] Shared packages (config, logger, errors, events) + unit test.
- [x] Tích hợp Wails runtime, vòng đời `App` và `bootstrap.Run`.
- [x] Chuyển và hoàn thiện CI/release workflow ở root repo.
- [ ] Khởi tạo frontend React (nhánh `feature/frontend-app`) và thay placeholder `frontend/dist`.
- [ ] Triển khai các backend module và hạ tầng mạng P2P (các nhánh còn lại).
