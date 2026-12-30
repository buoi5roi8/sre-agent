# T18. Adapter OpenRouter và chuyển dự phòng

Mốc: M2. Phụ thuộc: [T14](T14-lop-ai-claude-api.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Claude hết lượt hoặc lỗi thì agent vẫn phân tích được.

## Phạm vi

- Adapter cho API tương thích OpenAI.
- Thứ tự ưu tiên trong cấu hình, tự chuyển khi lỗi, hết lượt hoặc quá tải.
- Báo cáo ghi rõ nhà cung cấp đã dùng.
- Tính tiền theo bảng giá cấu hình.

## Không làm ở đây

- Không so chất lượng giữa các model (T20).

## Xong khi

- [ ] Ngắt bên chính giữa chừng: sự cố hoàn tất bằng bên dự phòng.
- [ ] Mọi bên đều lỗi: sự cố được báo và chuyển cho người.
