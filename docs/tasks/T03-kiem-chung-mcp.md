# T03. Kiểm chứng hai MCP server có sẵn

Mốc: M0. Phụ thuộc: [T02](T02-moi-truong-kind.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Biết chắc hai MCP server đủ dùng ở chế độ chỉ đọc trước khi xây phần còn lại lên trên.

## Phạm vi

- Chạy `kubernetes-mcp-server` với `read_only = true`, chỉ nhóm công cụ `core`, bằng ServiceAccount `sre-reader`.
- Chạy `mcp-grafana` với `--disable-write` và service account Grafana quyền Viewer.
- Lập bảng công cụ thực tế: dùng, chặn, hoặc không chạy được vì thiếu quyền.
- Thử đọc Secret, exec, xoá pod và ghi lại kết quả.
- Ghim phiên bản bằng digest vào tài liệu kiến trúc.

## Không làm ở đây

- Chưa viết cổng MCP (T13).

## Xong khi

- [ ] Bảng công cụ nằm trong `docs/mcp-tools.md`.
- [ ] Đọc Secret, exec và xoá pod đều bị từ chối bởi RBAC, không chỉ bởi cờ của MCP server.
- [ ] Nếu một server không đạt: ghi rõ lý do và phương án thay thế.
