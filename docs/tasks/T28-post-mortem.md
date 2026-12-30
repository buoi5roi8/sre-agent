# T28. Post-mortem

Mốc: M4. Phụ thuộc: [T16](T16-kiem-bang-chung.md), [T26](T26-theo-doi-10-phut.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Mỗi sự cố đã xử lý để lại một bản ghi đọc được và kiểm lại được.

## Phạm vi

- Mẫu theo tài liệu kiến trúc, tiếng Việt, xuất Markdown.
- Dòng thời gian, bằng chứng, hành động do code điền; AI chỉ viết phần diễn giải.
- Mục nhắc sửa trong repo, kèm giá trị cụ thể cần đổi.
- Gửi tóm tắt và file qua Telegram, xem lại bằng `/incidents`.

## Không làm ở đây

- Không đẩy sang Notion hay Git.

## Xong khi

- [ ] Số liệu trong bản ghi khớp với SQLite.
- [ ] AI lỗi thì vẫn ra bản ghi chỉ có phần dữ liệu.
