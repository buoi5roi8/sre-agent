# T10. Học mẫu log bình thường từ Loki

Mốc: M1. Phụ thuộc: [T02](T02-moi-truong-kind.md), [T05](T05-luu-tru-may-trang-thai.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Agent biết log bình thường của từng workload trông thế nào.

## Phạm vi

- Thử `/loki/api/v1/patterns` trước. Nếu không đủ (chưa bật, giữ ngắn, mẫu quá thô) thì viết bộ gom mẫu kiểu Drain. Ghi lại quyết định.
- Chỉ đọc dòng có dấu hiệu lỗi hoặc cảnh báo, giới hạn số dòng mỗi lượt.
- Lưu mẫu, tần suất thường, độ dao động, theo từng khung giờ trong ngày.
- Nhớ vị trí đã đọc để khởi động lại không đọc lặp hay bỏ sót.

## Không làm ở đây

- Chưa báo gì ra ngoài.

## Xong khi

- [ ] Sau khi chạy với traffic đều, số mẫu mới giảm về gần 0.
- [ ] Quyết định dùng Loki hay tự viết được ghi vào `docs/decisions.md`.
- [ ] Tải thêm lên Loki được đo và ghi lại.
