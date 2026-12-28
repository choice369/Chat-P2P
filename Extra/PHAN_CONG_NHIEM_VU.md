# Phân công nhiệm vụ phát triển 6 nhánh

> Tài liệu nội bộ nhóm **NET_262702309_12** — dự án **Chat-P2P** (`UDM_09`).
> Mỗi thành viên làm việc trên **một nhánh riêng** tách từ `main`, push lên `origin` và mở Pull Request khi hoàn thành từng cụm tính năng.

## 1. Phân công tổng quan

| # | Nhánh | Thành viên | GitHub | Vai trò | Phạm vi chính |
|---|-------|-----------|--------|---------|---------------|
| 1 | `feature/core-platform` | Cao Hoàng Phúc | `choice369` | Tech lead, tích hợp | Wails, `bootstrap`, `shared`, CI/CD |
| 2 | `feature/p2p-networking` | Lưu Hoàng Ngọc Tú | `tulhn9496-dev` | Backend – mạng P2P | `infrastructure/crypto`, `infrastructure/networking`, `modules/peer` |
| 3 | `feature/auth-user` | Lê Nguyễn Minh Thư | `thulnm0018-code` | Backend – dữ liệu & tài khoản | `infrastructure/database`, `modules/auth`, `modules/user` |
| 4 | `feature/chat-message-group` | Võ Thái Bảo | `Vothaibao06` | Backend – chat & nhóm | `modules/chat`, `modules/message`, `modules/group` |
| 5 | `feature/frontend-app` | Phan Thị Phương Linh | `Phanlinh10` | Frontend – nền tảng & chat | khung React/TS, auth, contacts, chat UI |
| 6 | `feature/file-notification` | Trần Quang Trung | `QuangTrung0710` | Fullstack – file, thông báo, nhóm & cài đặt | storage, file, notification (BE) + groups/files/settings UI |

## 2. Quy trình làm việc trên nhánh

### 2.1 Thiết lập & cập nhật

```bash
git fetch origin
git switch feature/<ten-nhanh>
git pull --ff-only origin feature/<ten-nhanh>

# Đồng bộ main định kỳ (mỗi tuần ít nhất 1 lần)
git merge origin/main
```

- Nhánh đã được tạo sẵn trên `origin`; mỗi người **chỉ push vào nhánh của mình**.
- Không commit trực tiếp lên `main`; mọi thay đổi đi qua Pull Request `feature/* → main`, cần ít nhất 1 thành viên khác review.
- Không `push --force` lên nhánh dùng chung; commit nhỏ, thường xuyên, mỗi commit làm một việc.
- Không xóa nhánh sau khi merge (giữ lại làm minh chứng báo cáo).

### 2.2 Quy ước commit (commitlint đang bật)

Định dạng: `<type>(<scope>): <subject>` — ví dụ:

- `feat(peer): add UDP broadcast discovery`
- `fix(message): retry offline outbox on peer reconnect`
- `test(auth): cover wrong password attempts`
- `docs(readme): describe local build steps`

`type` hợp lệ: `feat`, `fix`, `refactor`, `test`, `docs`, `chore`, `ci`, `style`, `perf`, `build`.

### 2.3 Sở hữu thư mục — tránh conflict

| Thư mục / file | Người phụ trách |
|----------------|-----------------|
| `Code/main.go`, `Code/app.go`, `Code/backend/bootstrap/`, `Code/backend/shared/`, `.github/workflows/`, `Code/.golangci.yml`, `Code/wails.json` | Phúc |
| `Code/backend/infrastructure/{networking,crypto}/`, `Code/backend/modules/peer/` | Tú |
| `Code/backend/infrastructure/database/`, `Code/backend/modules/{auth,user}/` | Thư |
| `Code/backend/modules/{chat,message,group}/` | Bảo |
| `Code/frontend/` (khung dự án, config), `Code/frontend/src/{components,hooks,stores,types}/`, `src/modules/{auth,contacts,chat}/`, `Code/package.json`, `Code/package-lock.json`, `Code/eslint.config.js` | Linh |
| `Code/backend/infrastructure/storage/`, `Code/backend/modules/{file,notification}/`, `Code/frontend/src/modules/{groups,files,settings}/` | Trung |
| `go.mod`, `go.sum` | Dùng chung: ai thêm dependency thì ghi rõ trong PR; khi conflict resolve bằng `go mod tidy` sau merge |
| `DOCX/`, `PPTX/`, `Extra/` | Cả nhóm (chủ yếu giai đoạn cuối) |

- Không sửa file ngoài phạm vi khi chưa trao đổi với chủ sở hữu. Cần đổi contract/shared → nhắn nhóm hoặc mở PR nhỏ nhờ chủ sở hữu cập nhật.
- File build/sinh tự động (`frontend/dist`, `build/`, `node_modules/`, file DB, khóa cá nhân) không commit.

### 2.4 Definition of Done (DoD)

- [ ] Build được: `go build ./...` (trong `Code/`) và `npm run build` (trong `Code/frontend/` khi đã có frontend).
- [ ] Lint pass: `golangci-lint run`, `npm run lint:js` / `npm run lint`.
- [ ] Unit test cho logic chính, `go test ./...` pass.
- [ ] PR ghi rõ: thay đổi gì, cách kiểm tra, ảnh hưởng contract nào.
- [ ] Không commit secret/khóa/dữ liệu cá nhân; cập nhật tài liệu khi thay đổi contract.

## 3. Hợp đồng tích hợp (chốt ở tuần 1)

### 3.1 Shared packages (nhánh `core-platform` cung cấp)

- **`shared/config.Config`**: `ListenPort` (mặc định `9000`), `DiscoveryPort` (mặc định `9999` UDP), `DataDir`, `LogLevel` (`debug|info|warn|error`), `BootstrapPeers []string` (`host:port`), `AutoAcceptFiles bool`.
- **`shared/logger`**: khởi tạo `log/slog`, helper logger theo component.
- **`shared/errors`**: `AppError{Code, Message, Err}`; mã lỗi: `NOT_FOUND`, `INVALID_INPUT`, `UNAUTHORIZED`, `CONFLICT`, `PEER_OFFLINE`, `TIMEOUT`, `IO`, `CHECKSUM_MISMATCH`, `CANCELED`, `INTERNAL`.
- **`shared/events`**: `EventBus` thread-safe với `Publish(topic, payload)` / `Subscribe(topic, handler) (unsubscribe)`; mọi event backend được forward ra frontend qua Wails với **đúng tên topic**.

### 3.2 Event topics

| Topic | Payload (camelCase) | Phát bởi |
|-------|---------------------|----------|
| `peer.discovered` | `{peerId, alias, address}` | peer / networking |
| `peer.connected` / `peer.disconnected` | `{peerId}` | peer / networking |
| `auth.logged_in` / `auth.logged_out` | `{userId}` | auth |
| `chat.updated` | `{chatId}` | chat |
| `message.received` | `Message` | message |
| `message.updated` | `{messageId, chatId, status}` | message |
| `group.updated` | `{groupId, action}` | group |
| `file.progress` | `{transferId, direction, bytesTransferred, totalBytes, percent, status}` (throttle ≤ 10/giây) | file |
| `file.completed` / `file.failed` | `{transferId, status, localPath?, error?}` | file |
| `notification.created` | `Notification` | notification |

### 3.3 Giao thức transport (nhánh `p2p-networking`)

- TCP, frame: `[4-byte big-endian length][JSON envelope]`, kích thước tối đa 1 MiB.
- Envelope:

```json
{
  "kind": "chat.message",
  "id": "uuid",
  "from": "<peerId>",
  "to": "<peerId>",
  "ts": 1700000000,
  "payload": {}
}
```

- `peerId` = chuỗi hex thường của SHA-256(khóa công khai định danh), dùng làm ID xuyên suốt.
- Các `kind` nghiệp vụ: `chat.message`, `chat.ack`, `chat.read`, `group.update`, `group.sync`, `file.offer`, `file.accept`, `file.reject`, `file.chunk`, `file.complete`, `file.cancel`.
- `kind` nội bộ tầng session (không đi qua module nghiệp vụ): `handshake`, `handshake_ack`, `ping`, `pong`.
- Các module nghiệp vụ gọi qua interface `Transport` (do phía consumer tự định nghĩa) và được adapter nối với `networking.Manager` khi tích hợp.

### 3.4 Lược đồ dữ liệu SQLite (nhánh `auth-user` khởi tạo & quản lý migration)

- `users`: tài khoản local + profile (id, username UNIQUE, password_hash, display_name, avatar_path, bio, created_at, updated_at).
- `peers`: peer đã biết (peer_id PK, alias, public_key, last_address, trusted, last_seen_at, created_at).
- `chats`: hội thoại (id PK, type `direct|group`, peer_id, group_id, last_message_id, last_message_preview, last_message_at, unread_count, created_at, updated_at).
- `messages`: tin nhắn (id PK, chat_id, sender_id, sender_name, type `text|file|system`, content, file_id, reply_to_id, status `pending|sent|delivered|read|failed`, created_at, updated_at) — index `(chat_id, created_at)`.
- `groups`: nhóm (id PK, name, avatar_path, owner_id, created_at, updated_at).
- `group_members`: thành viên nhóm (group_id, peer_id, display_name, role `owner|admin|member`, joined_at, PK `(group_id, peer_id)`).
- `file_transfers`: lượt truyền file (id PK, message_id, chat_id, peer_id, direction `send|recv`, file_name, size_bytes, mime_type, checksum_sha256, local_path, status, bytes_transferred, error, created_at, updated_at, completed_at).
- `notifications`: thông báo (id PK, type, title, body, ref_id, is_read, created_at).
- `settings`: key-value (key PK, value TEXT/JSON).
- `schema_migrations`: version PK, applied_at.
- Chỉ Thư sửa migration; module khác cần thêm/sửa cột thì gửi yêu cầu để Thư bổ sung migration mới.

### 3.5 Quy ước API & frontend

- JSON trao đổi giữa Go ↔ React dùng **camelCase** (Go struct tag `json:"peerId"` …), khớp với envelope và event payload.
- Frontend gọi backend qua bridge typed bọc binding Wails; khi chạy `npm run dev` độc lập thì dùng mock adapter (kiểm tra `window.go` có tồn tại hay không).
- Các route chính: `/login`, `/register`, `/chat`, `/chat/:chatId`, `/contacts`, `/groups`, `/files`, `/settings`.

## 4. Nhiệm vụ chi tiết từng thành viên

### 4.1 `feature/core-platform` — Cao Hoàng Phúc (`choice369`)

**Mục tiêu:** nền móng chạy được end-to-end, chốt shared contract, CI/CD và điều phối merge.

- [ ] `shared/config`: struct + loader (file JSON, biến môi trường ghi đè, default), validate, unit test.
- [ ] `shared/logger`: khởi tạo `slog` theo level, helper theo component.
- [ ] `shared/errors`: `AppError`, bộ mã lỗi, helper `New/Wrap/CodeOf/Is`.
- [ ] `shared/events`: `EventBus` thread-safe + hằng số topic + payload struct theo §3.2.
- [ ] Tích hợp Wails v2: dependency, `wails.json`, `//go:embed all:frontend/dist`, `App` với `OnStartup/OnShutdown/OnBeforeClose`, context hủy khi thoát.
- [ ] `bootstrap.Run()`: config → logger → DB → storage → crypto → networking → services (auth, user, peer, chat, message, group, file, notification) → bind vào `App` → `wails.Run`. Khi nhánh khác chưa merge: dùng interface + stub để `main` luôn build được.
- [ ] Chuyển workflow từ `Code/.github/workflows/` ra `.github/workflows/` ở root repo (GitHub chỉ đọc ở root) và hoàn thiện:
  - CI (push `main`, pull_request): Go 1.27.x, Node 22, `npm ci`, `golangci-lint` v2.x (config `.golangci.yml` theo format v2), lint JS/TS, `go test ./...`, build frontend, `wails build` (cài `libgtk-3-dev`, `libwebkit2gtk-4.0-dev` trên ubuntu).
  - Release (tag `v*`, `workflow_dispatch`): build artifact Windows/Linux, đính kèm GitHub Release.
- [ ] Điều phối merge theo thứ tự phụ thuộc (§6), review PR, giữ `main` luôn xanh, hỗ trợ resolve conflict `go.mod/go.sum`.
- [ ] Cập nhật `Code/README.md` khi kiến trúc/cách chạy thay đổi.

**Nghiệm thu:** `wails dev` mở được cửa sổ với frontend; shared packages có test; CI chạy trên PR và xanh.

### 4.2 `feature/p2p-networking` — Lưu Hoàng Ngọc Tú (`tulhn9496-dev`)

**Mục tiêu:** giao tiếp P2P có mã hóa giữa các node và phát hiện peer trong LAN.

- [ ] `infrastructure/crypto`:
  - Sinh/đọc/ghi khóa định danh (Ed25519 ký + X25519 trao đổi khóa) trong `DataDir`, quyền file `0600`.
  - Fingerprint `peerId` theo §3.3; ECDH + HKDF → khóa AES-256-GCM; encrypt/decrypt, phát hiện dữ liệu bị sửa.
- [ ] `infrastructure/networking/framing`: encode/decode frame length-prefix + envelope JSON (§3.3), chặn frame rỗng/quá lớn, test partial read.
- [ ] `infrastructure/networking/server`: TCP listen `0.0.0.0:ListenPort`, accept loop, đọc/ghi tuần tự mỗi connection có khóa, context hủy, timeout.
- [ ] `infrastructure/networking/dialer` + `session`: dial `ip:port` có timeout; handshake 2 chiều (trao đổi khóa công khai, xác thực chữ ký, dẫn xuất khóa phiên); heartbeat `ping/pong` phát hiện rớt kết nối; đóng connection giải phóng goroutine.
- [ ] `infrastructure/networking/discovery`: UDP broadcast/multicast định kỳ (~3s) quảng bá `{peerId, port}`, lắng nghe + dedupe + hết hạn theo TTL; hỗ trợ `BootstrapPeers` kết nối thủ công.
- [ ] `infrastructure/networking/manager`: pool kết nối theo `peerId`; API `Send(ctx, peerId, envelope) error`, `Broadcast`, `RegisterHandler(kind, fn)`, `Connect(address)`, `Disconnect(peerId)`, `Close()`; phát event `peer.discovered/connected/disconnected`.
- [ ] `modules/peer`: model Peer + service `List`, `Connect(address)`, `Disconnect`, `Rename`, `SetTrusted`; repository interface + in-memory impl (adapter SQLite nối sau với DB của Thư); phát event tương ứng.
- [ ] Test: handshake + mã hóa giữa 2 node localhost, nhiều session đồng thời, discovery loopback, tamper detection, không leak goroutine khi `Close()`.

**Phụ thuộc:** `shared/config`, `shared/events`, `shared/errors` (Phúc). Có thể làm crypto + framing ngay từ tuần 1.
**Nghiệm thu:** 2 instance trên cùng máy/LAN phát hiện nhau, handshake thành công, gửi/nhận envelope mã hóa qua lại; test pass.

### 4.3 `feature/auth-user` — Lê Nguyễn Minh Thư (`thulnm0018-code`)

**Mục tiêu:** database SQLite + tài khoản/phiên đăng nhập local + hồ sơ người dùng.

- [ ] `infrastructure/database`:
  - Dùng `modernc.org/sqlite` (pure Go, tránh CGO); `Open(cfg)` với PRAGMA (WAL, `foreign_keys=ON`, `busy_timeout`).
  - Migration runner nhúng SQL, bảng `schema_migrations`, migration `0001_init.sql` đầy đủ bảng + index theo §3.4.
  - Test: migrate trên data dir mới, chạy lại idempotent không lỗi, kết nối/đóng sạch.
- [ ] `modules/user`: model User, validation (độ dài, ký tự), repository SQLite (`Get/Update/Upsert`), service `GetProfile/UpdateProfile/ChangeAvatar` (lưu `avatar_path`; phối hợp storage của Trung khi tích hợp), test CRUD.
- [ ] `modules/auth`:
  - Đăng ký/đăng nhập local: username 3–32 ký tự, password ≥ 8 ký tự; hash bằng bcrypt hoặc argon2id (có salt), tuyệt đối không lưu plaintext.
  - Session token ngẫu nhiên (`crypto/rand`), `CurrentSession`, `Logout`, đổi mật khẩu; khóa tạm sau 5 lần sai liên tiếp (in-memory).
  - Liên kết tài khoản với `peerId` (identity từ crypto — dùng interface + stub nếu nhánh Tú chưa merge); phát `auth.logged_in/logged_out`.
- [ ] Test: register/login/logout, sai mật khẩu, trùng username, đổi mật khẩu, hash không lộ plaintext.

**Phụ thuộc:** `shared/*` (Phúc). Có thể làm schema + migration độc lập ngay tuần 1.
**Nghiệm thu:** khởi tạo DB đúng, đăng ký/đăng nhập/hồ sơ hoạt động; test pass.

### 4.4 `feature/chat-message-group` — Võ Thái Bảo (`Vothaibao06`)

**Mục tiêu:** nghiệp vụ hội thoại trực tiếp, tin nhắn (kể cả offline) và nhóm.

- [ ] Model + repository interface cho Chat, Message, Group, GroupMember; SQLite impl theo schema §3.4 (giai đoạn đầu dùng in-memory để test trước khi DB merge).
- [ ] `modules/chat`: tạo/mở chat direct theo `peerId`; danh sách chat sort theo `updatedAt`; unread count; `MarkRead`; xóa chat local; phát `chat.updated`.
- [ ] `modules/message`:
  - State machine `pending → sent → delivered → read`, có `failed`; outbox lưu DB, worker retry backoff khi peer offline, flush khi có event `peer.connected`.
  - Nhận tin: dedupe theo `id`, lưu DB, cập nhật chat/unread, gửi ACK, phát `message.received`.
  - Lịch sử phân trang theo cursor (`before`, `limit`); đánh dấu đã đọc gửi `chat.read`; tìm kiếm cơ bản (LIKE) nếu còn thời gian.
  - Payload kinds `chat.message`, `chat.ack`, `chat.read` theo §3.3; tự định nghĩa interface `Transport` (`SendToPeer`) + fake transport để test.
- [ ] `modules/group`:
  - Tạo nhóm (owner + members), đổi tên, thêm/xóa thành viên (owner/admin), rời nhóm, chuyển quyền, xóa nhóm.
  - Đồng bộ thành viên bằng `group.update`; gửi tin nhóm fan-out tới từng thành viên (trừ mình), lưu tin local.
  - (Mở rộng nếu còn thời gian) `group.sync` để bù tin nhắn lỡ khi offline.
- [ ] Test: state transition, offline queue/retry, dedupe, phân trang, permission nhóm.

**Phụ thuộc:** shared events/errors (Phúc), DB schema (Thư), transport (Tú) — code trước với interface + memory repo/fake transport.
**Nghiệm thu:** 2 peer nhắn tin direct qua transport; tin gửi khi peer offline tự gửi lại khi online; group fan-out hoạt động; test pass.

### 4.5 `feature/frontend-app` — Phan Thị Phương Linh (`Phanlinh10`)

**Mục tiêu:** khung ứng dụng React/TypeScript, bridge Wails, auth UI, danh bạ và giao diện chat.

- [ ] Khởi tạo `Code/frontend/`: Vite + React + TypeScript; script `dev/build/preview/lint`; cập nhật ESLint hỗ trợ `*.ts, *.tsx` (typescript-eslint, react-hooks); giữ `lint:js` hoạt động.
- [ ] `src/types`: User, Peer, Chat, Message, Group, GroupMember, FileTransfer, Notification, AuthSession… (camelCase khớp Go JSON).
- [ ] `src/services/bridge.ts`: wrapper typed cho Wails bindings + `EventsOn` có cleanup; mock adapter khi không có `window.go` để chạy `npm run dev` độc lập.
- [ ] `src/stores` (Zustand): `authStore`, `peersStore`, `chatsStore`, `messagesStore`, `uiStore`; có loading/error; subscribe event Wails để cập nhật realtime.
- [ ] Layout + routing (`react-router-dom`) các route theo §3.5; shell sidebar + vùng nội dung; CSS variables + CSS Modules, responsive tối thiểu; để placeholder cho module của Trung và nối khi merge.
- [ ] `modules/auth`: form đăng nhập/đăng ký, validate, hiển thị lỗi, auto-login, đăng xuất.
- [ ] `modules/contacts`: danh sách peer online/offline, tìm kiếm, thêm peer thủ công (`ip:port`), đổi alias, hiện fingerprint, nút kết nối/ngắt; cập nhật realtime từ event `peer.*`.
- [ ] `modules/chat`: danh sách hội thoại (last message, thời gian, badge unread); cửa sổ chat (bubble, thời gian, tên người gửi trong nhóm, trạng thái gửi); input Enter gửi / Shift+Enter xuống dòng; cuộn lên tải tin cũ; auto-scroll; empty/loading/error state; nút đính kèm file (slot cho module files của Trung).
- [ ] Test (Vitest + React Testing Library) cho store chính và component chat input/message list; đảm bảo `npm run build` + lint pass.

**Nghiệm thu:** mock mode chạy trọn luồng login → contacts → chat; khi nối backend thật hoạt động end-to-end; không lỗi TypeScript/lint.

### 4.6 `feature/file-notification` — Trần Quang Trung (`QuangTrung0710`)

**Mục tiêu:** truyền file P2P, thông báo, và giao diện groups/files/settings.

**Backend**
- [ ] `infrastructure/storage`: quản lý layout `<DataDir>/{files,avatars,downloads,tmp}`; `Save/Open/Delete/Exists`, chống path traversal, ghi atomic (temp + rename), SHA-256; giới hạn kích thước; dọn file tạm rác khi khởi động; test.
- [ ] `modules/file`:
  - Model FileTransfer (bảng `file_transfers`) + state machine `pending → transferring → completed | failed | canceled`.
  - Gửi: `file.offer` (transferId, tên, size, mime, sha256) → chờ `file.accept` → chia chunk 32–64 KiB (`file.chunk`), flow control stop-and-wait ACK hoặc window nhỏ, timeout/retry, `file.cancel`.
  - Nhận: validate offer, ghi file tạm, kiểm tra size + checksum, move sang `downloads`, hủy thì xóa file tạm.
  - Nhiều transfer song song an toàn; throttle event `file.progress` (≤ 10/giây); phát `file.completed/file.failed`.
  - Repository SQLite (in-memory trước nếu DB chưa merge) + test với fake transport.
- [ ] `modules/notification`: model Notification + service `List` (phân trang), unread count, `MarkRead`, `MarkAllRead`, `Clear`; tạo thông báo từ event (message/group/file); gửi desktop notification qua Wails runtime khi cửa sổ không focus; lưu preference `notifications.enabled` vào bảng `settings`; test.

**Frontend**
- [ ] `modules/files`: `FileBubble` trong chat (tên, size, icon, progress bar, trạng thái, nút hủy/thử lại/mở thư mục); nút đính kèm (dùng dialog Wails hoặc input fallback); trang `/files` lịch sử truyền file; store/hook subscribe `file.*`.
- [ ] `modules/groups`: trang `/groups`; modal tạo nhóm (tên + chọn peer); panel thông tin nhóm (thành viên, vai trò, thêm/xóa/thăng cấp, đổi tên, rời/xóa); subscribe `group.updated`.
- [ ] `modules/settings`: trang `/settings`: sửa profile (display name, bio, avatar), bật/tắt thông báo, thông tin ứng dụng, đăng xuất.
- [ ] Phối hợp với Linh: sau khi `frontend-app` merge thì tái dùng components/hooks/store pattern; trước đó dựng component độc lập trong module, nối router khi merge.

**Nghiệm thu:** gửi/nhận file 2 chiều giữa 2 peer, checksum khớp, progress mượt, hủy không để lại file rác; thông báo in-app + desktop; UI groups/files/settings hoạt động.

## 5. Lộ trình 6 tuần

| Tuần | Mốc chính | Công việc trọng tâm |
|------|-----------|---------------------|
| 1 | Nền móng & chốt hợp đồng | Phúc: shared + Wails skeleton + CI; Thư: DB migration; Tú: crypto + framing; Bảo: models + fake transport; Linh: khởi tạo frontend + types + mock bridge; Trung: storage + thiết kế luồng file |
| 2 | MVP backend | Auth/user hoàn chỉnh; peer discovery + handshake; chat/message direct + outbox; UI auth/contacts/chat trên mock data; file transfer bản chạy được |
| 3 | Tích hợp nhắn tin trực tiếp | Merge theo §6: `core-platform` → `auth-user` → `p2p-networking` → `chat-message-group`; nối bridge frontend; test 2 instance nhắn tin qua LAN |
| 4 | Nhóm, file, thông báo | Group backend + frontend groups; hoàn thiện truyền file + UI files; notification in-app/desktop; settings UI |
| 5 | Tích hợp toàn bộ | Merge `frontend-app`, `file-notification`; sửa lỗi liên nhánh; test end-to-end 2–3 instance; rà soát UX |
| 6 | Ổn định & nghiệm thu | Sửa bug, bổ sung test, viết báo cáo `DOCX/`, slide `PPTX/`, README; release tag `v1.0` |

## 6. Thứ tự merge & phối hợp

1. `feature/core-platform` (Phúc) — merge sớm nhất để các nhánh khác dùng `shared/*` và CI.
2. `feature/auth-user` (Thư) — DB + auth/user.
3. `feature/p2p-networking` (Tú) — có thể song song sau `core-platform`; identity/crypto được auth dùng khi tích hợp.
4. `feature/chat-message-group` (Bảo) — phụ thuộc DB + transport.
5. `feature/frontend-app` (Linh) — độc lập, nối dần khi backend hoàn thiện.
6. `feature/file-notification` (Trung) — phụ thuộc networking, DB, storage, và frontend foundation; merge sau `frontend-app` để tái dùng components/stores.

**Nguyên tắc phối hợp:**
- Thay đổi contract (§3) phải thông báo nhóm và cập nhật tài liệu này trước khi merge.
- Chưa có code nhánh khác thì code theo interface + mock để không bị chặn.
- Sync ngắn 2 lần/tuần; PR nên gọn (ưu tiên < ~500 dòng thay đổi/tuần) để review dễ.
- Bị kẹt quá 1 ngày → báo nhóm/tech lead để thống nhất hướng xử lý.
