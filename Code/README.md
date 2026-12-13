# chat-p2p — Code

Thư mục này là root của project **chat-p2p** (Go + Wails + React). Thông tin nhóm và repo xem tại [README của repo](../README.md).

## Kiến trúc

- `main.go`, `app.go` — điểm khởi động ứng dụng Wails; hiện là stub.
- `backend/bootstrap/` — lắp ráp (wire) config, infrastructure và modules; TODO.
- `backend/modules/` — nghiệp vụ theo miền: auth, user, peer, chat, message, group, file, notification.
- `backend/infrastructure/` — networking (P2P), database, storage, crypto.
- `backend/shared/` — config, logger, errors, events dùng chung.
- `frontend/src/` — React: components, hooks, stores, types và các module auth/chat/contacts/groups/files/settings.
- `.github/workflows/` — khung CI/release. Lưu ý: GitHub Actions chỉ đọc `.github/workflows` ở root repo, nên các file trong `Code/.github` hiện chưa được GitHub chạy.

## Tooling

- `package.json` + `package-lock.json` — ESLint/commitlint dev tooling.
- `eslint.config.js`, `commitlint.config.js`, `.golangci.yml` — cấu hình lint.
- Husky hook nằm ở `../.husky` (root repo) và chạy commitlint từ `Code/`.

## TODO

- [ ] Khởi tạo frontend React (package.json, script build/dev) trong `frontend/`.
- [ ] Tích hợp Wails runtime và binding trong `main.go`, `app.go`, `backend/bootstrap`.
- [ ] Triển khai các backend module và hạ tầng mạng P2P.
- [ ] Hoàn thiện CI/release (cân nhắc di chuyển workflow lên root repo nếu muốn GitHub chạy).
