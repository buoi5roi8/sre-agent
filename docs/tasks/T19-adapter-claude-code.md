# T19. Adapter Claude Code dùng OAuth

Mốc: M2. Phụ thuộc: [T14](T14-lop-ai-claude-api.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Dùng được hạn mức của gói Claude qua OAuth token.

## Phạm vi

- Image riêng có kèm file `claude` nguyên bản, ghim phiên bản.
- Gọi `claude -p` với công cụ có sẵn bị tắt hết, chỉ nạp cổng MCP, đầu ra theo JSON schema, có trần số lượt và chi phí.
- Token `CLAUDE_CODE_OAUTH_TOKEN` lấy từ Secret. Báo trước khi token sắp hết hạn 1 năm.
- Giới hạn số tiến trình chạy song song vì mỗi tiến trình tốn nhiều RAM.
- Tham khảo [driver Claude Code của kagent](https://github.com/kagent-dev/kagent/tree/main/go/harness/claude/internal/driver) (Go, Apache 2.0): gửi prompt qua stdin, đọc `stream-json`, giới hạn đầu ra, dừng cả nhóm tiến trình. Không dùng cờ `--dangerously-skip-permissions` như họ.

## Không làm ở đây

- Không sửa file `claude`, không cho người khác đăng nhập qua agent.

## Xong khi

- [ ] Cùng bộ test của T14 chạy đạt.
- [ ] Test xác nhận không có công cụ nào ngoài cổng MCP được dùng.
- [ ] Hết hạn mức thì chuyển sang bên kế tiếp.
- [ ] Trước khi dùng cho prod: chủ dự án đã xác nhận điều khoản với Anthropic.
