# Chat-P2P

## Thông tin đề tài

| Mục | Giá trị |
| --- | --- |
| Tên đề tài | **Chat-P2P** — Ứng dụng trò chuyện ngang hàng (P2P) mã hóa |
| Mã đề tài (Project Code) | `UDM_09` |
| Mã nhóm (Group Code) | `NET_262702309_12` |
| Repo GitHub | <https://github.com/choice369/Chat-P2P.git> |
| Công nghệ | Golang, Wails v2, React + TypeScript, SQLite (dự kiến) |

Chat-P2P là ứng dụng desktop nhắn tin trực tiếp giữa các máy (peer-to-peer, không cần server trung tâm): tự phát hiện peer trong mạng LAN, kết nối mã hóa, nhắn tin trực tiếp/nhóm, gửi nhận file và thông báo.

## Thành viên nhóm

| STT | Họ và tên | GitHub username | Vai trò / nhánh phụ trách |
| --- | --- | --- | --- |
| 1 | Cao Hoàng Phúc | [choice369](https://github.com/choice369) | Tech lead — core platform (`feature/core-platform`) |
| 2 | Lưu Hoàng Ngọc Tú | [tulhn9496-dev](https://github.com/tulhn9496-dev) | P2P networking (`feature/p2p-networking`) |
| 3 | Lê Nguyễn Minh Thư | [thulnm0018-code](https://github.com/thulnm0018-code) | Auth & user (`feature/auth-user`) |
| 4 | Võ Thái Bảo | [Vothaibao06](https://github.com/Vothaibao06) | Chat, message & group (`feature/chat-message-group`) |
| 5 | Phan Thị Phương Linh | [Phanlinh10](https://github.com/Phanlinh10) | Frontend app (`feature/frontend-app`) |
| 6 | Trần Quang Trung | [QuangTrung0710](https://github.com/QuangTrung0710) | File, notification & UI (`feature/file-notification`) |

Phân công chi tiết, hợp đồng tích hợp và thứ tự merge xem tại [`Extra/PHAN_CONG_NHIEM_VU.md`](Extra/PHAN_CONG_NHIEM_VU.md).

## Kiến trúc

Ứng dụng desktop **một binary** dùng Wails v2: backend Go và frontend React/TypeScript được đóng gói chung.

```
React + TypeScript (Code/frontend)
        │  Wails bindings (gọi hàm Go) / Wails events (đẩy sự kiện realtime)
        ▼
Go App + bootstrap (Code/main.go, Code/app.go, Code/backend/bootstrap)
        ├── shared/          config, logger, errors, events (EventBus)
        ├── modules/         auth, user, peer, chat, message, group, file, notification
        └── infrastructure/  crypto, networking (TCP/UDP P2P), database (SQLite), storage
```

- **Frontend** (`Code/frontend`): React + TypeScript, gọi backend qua binding sinh tự động trong `Code/frontend/wailsjs`. Build output được nhúng vào binary qua `//go:embed all:frontend/dist`.
- **Entry point** (`Code/main.go`): nhúng `frontend/dist`, khởi tạo `bootstrap.New()` rồi `bootstrap.Run(...)`.
- **App** (`Code/app.go`): struct `App` bind với Wails, xử lý vòng đời (`startup`, `shutdown`, `beforeClose`), forward mọi event từ `EventBus` ra frontend qua `runtime.EventsEmit`.
- **Bootstrap** (`Code/backend/bootstrap`): lắp ráp config, logger, shared services và khởi chạy Wails; là nơi wire database, storage, crypto, networking và các module khi các nhánh khác merge.
- **Shared** (`Code/backend/shared`):
  - `config` — nạp cấu hình (default → file JSON → biến môi trường) và validate.
  - `logger` — `log/slog` theo level, helper `WithComponent`.
  - `errors` — `AppError{Code, Message, Err}` cùng bộ mã lỗi và helper `New/Newf/Wrap/Wrapf/CodeOf/Is`.
  - `events` — `EventBus` thread-safe (`Subscribe`, `SubscribeAll`, `Publish`), hằng topic và payload camelCase.
- **Modules** (`Code/backend/modules`) — nghiệp vụ theo miền: auth, user, peer, chat, message, group, file, notification.
- **Infrastructure** (`Code/backend/infrastructure`) — crypto (Ed25519/X25519, AES-256-GCM), networking (TCP frame + UDP discovery), database (SQLite migration), storage (file layout an toàn).
- **Giao thức P2P** (dự kiến): TCP với frame `[4-byte length][JSON envelope]`; `peerId` = SHA-256 hex của khóa công khai; các loại bản tin `chat.*`, `group.*`, `file.*`, `handshake/ping/pong`.
- **Dữ liệu** (dự kiến): SQLite các bảng `users`, `peers`, `chats`, `messages`, `groups`, `group_members`, `file_transfers`, `notifications`, `settings`, `schema_migrations`.

**Trạng thái hiện tại (nhánh `feature/core-platform`):** shared packages, tích hợp Wails, bootstrap và CI/CD đã hoàn thành; `frontend/dist/index.html` đang là placeholder; frontend React thật và các module/hạ tầng còn lại sẽ được bổ sung khi các nhánh `feature/*` tương ứng merge.

### Cấu trúc thư mục

- `Code/` — mã nguồn chính (Go module + Wails project)
  - `main.go`, `app.go`, `wails.json` — entry point, App binding và cấu hình Wails
  - `backend/bootstrap/` — lắp ráp và khởi chạy ứng dụng
  - `backend/shared/` — `config`, `logger`, `errors`, `events`
  - `backend/modules/` — nghiệp vụ theo miền
  - `backend/infrastructure/` — crypto, networking, database, storage
  - `frontend/src/` — React/TypeScript (components, hooks, stores, modules)
  - `frontend/wailsjs/` — binding/event runtime do Wails sinh (commit kèm)
  - `frontend/dist/` — build frontend được nhúng vào binary
  - `README.md` — tài liệu chi tiết cho lập trình viên
- `.github/workflows/` — CI (`ci.yml`) và release (`release.yml`); GitHub chỉ đọc workflow ở root repo
- `DOCX/` — báo cáo đồ án (Word `.doc` / `.docx`)
- `PPTX/` — slide thuyết trình (PowerPoint `.ppt` / `.pptx`)
- `Extra/` — tài liệu bổ sung, phân công nhiệm vụ, minh chứng

## Yêu cầu môi trường

| Thành phần | Yêu cầu | Ghi chú |
| --- | --- | --- |
| Go | `1.27.1` | Đúng phiên bản trong `Code/go.mod` |
| Wails CLI | v2 (`v2.17.1`) | Khớp `github.com/wailsapp/wails/v2 v2.17.1` |
| Node.js + npm | Node.js 22+ | Cần khi làm việc với frontend / ESLint tooling |
| Git | Mới | Clone repo, quản lý nhánh |
| golangci-lint | v2.x | Tùy chọn — chạy lint Go theo `Code/.golangci.yml` |

- **Windows:** cần WebView2 Runtime (có sẵn trên Windows 10/11).
- **Linux:** cài thêm thư viện build của Wails:
  ```bash
  sudo apt-get install -y libgtk-3-dev libwebkit2gtk-4.0-dev
  ```
- Cài Wails CLI:
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
  ```

## Cấu hình

Thứ tự ưu tiên: **default < file JSON < biến môi trường**.

File cấu hình JSON được lấy theo thứ tự:
1. Đường dẫn truyền vào `config.Load(path)` (khi gọi từ code).
2. Biến môi trường `CHAT_P2P_CONFIG`.
3. `<DataDir>/config.json` — bỏ qua nếu file không tồn tại.

Khóa trong file JSON dùng **camelCase**: `listenPort`, `discoveryPort`, `dataDir`, `logLevel`, `bootstrapPeers`, `autoAcceptFiles`.

| Biến môi trường | Mặc định | Mô tả |
| --- | --- | --- |
| `CHAT_P2P_CONFIG` | — | Đường dẫn file cấu hình JSON |
| `CHAT_P2P_LISTEN_PORT` | `9000` | Cổng TCP lắng nghe kết nối P2P |
| `CHAT_P2P_DISCOVERY_PORT` | `9999` | Cổng UDP quảng bá tìm peer trong LAN |
| `CHAT_P2P_DATA_DIR` | `<UserConfigDir>/chat-p2p` | Thư mục dữ liệu ứng dụng (Windows: `%AppData%\chat-p2p`, Linux: `~/.config/chat-p2p`) |
| `CHAT_P2P_LOG_LEVEL` | `info` | `debug` \| `info` \| `warn` \| `error` |
| `CHAT_P2P_BOOTSTRAP_PEERS` | trống | Danh sách `host:port` cách nhau bởi dấu phẩy |
| `CHAT_P2P_AUTO_ACCEPT_FILES` | `false` | Tự động nhận file |

Ví dụ `config.json`:

```json
{
  "listenPort": 9000,
  "discoveryPort": 9999,
  "dataDir": "C:/Users/your-user/AppData/Roaming/chat-p2p",
  "logLevel": "info",
  "bootstrapPeers": ["192.168.1.10:9000"],
  "autoAcceptFiles": false
}
```

Lưu ý: backend đọc biến môi trường trực tiếp hoặc file JSON ở trên (không tự nạp file `.env`); các file `.env*` đã được đưa vào `.gitignore` để tránh commit nhầm secrets.

## Hướng dẫn chạy

Mọi lệnh Go/Wails/npm chạy trong thư mục `Code/`.

```bash
git clone https://github.com/choice369/Chat-P2P.git
cd Chat-P2P/Code

# 1. Tải dependency và kiểm tra backend
go mod download
go vet ./...
go test ./...

# 2. Build ứng dụng desktop
#    - Hiện frontend còn là placeholder nên dùng -s -skipbindings để bỏ qua bước build frontend và sinh lại binding
wails build -s -skipbindings

# 3. Chạy bản vừa build
#    Windows:
.\build\bin\chat-p2p.exe
#    Linux/macOS (nếu build trên nền tảng đó):
./build/bin/chat-p2p
```

Khi nhánh `feature/frontend-app` đã merge (có `Code/frontend/package.json` và frontend React thật):

```bash
cd Chat-P2P/Code

wails dev      # chạy chế độ phát triển, hot reload frontend
wails build    # build đầy đủ cả frontend + backend
```

Lint và kiểm tra bổ sung:

```bash
cd Chat-P2P/Code

golangci-lint run            # lint Go (cấu hình ở Code/.golangci.yml)
npm ci                       # cài tooling JS (ESLint, commitlint, husky)
npm run lint:js              # lint JS/TS
```

- **CI/CD:** `.github/workflows/ci.yml` chạy tự động khi push lên `main` hoặc mở Pull Request (Go vet/test, golangci-lint, ESLint, build frontend nếu có, build Wails trên Linux); `.github/workflows/release.yml` build Windows/Linux và tạo GitHub Release khi push tag `v*` hoặc chạy thủ công.
- **Commit convention:** Conventional Commits (được kiểm tra bởi Husky + commitlint).
- **Quy trình nhánh:** mỗi thành viên làm trên nhánh `feature/*` riêng, tích hợp vào `main` qua Pull Request; chi tiết trong [`Extra/PHAN_CONG_NHIEM_VU.md`](Extra/PHAN_CONG_NHIEM_VU.md).
