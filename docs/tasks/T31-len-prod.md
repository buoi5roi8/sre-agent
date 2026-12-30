# T31. Hướng dẫn vận hành và lên prod từng nấc

Mốc: M5. Phụ thuộc: [T29](T29-dien-tap.md), [T30](T30-tu-giam-sat.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Đưa lên prod theo bốn nấc, mỗi nấc có số liệu để quyết định.

## Phạm vi

- Hướng dẫn: cài, nâng cấp, sao lưu SQLite, đổi khoá, dừng khẩn cấp, gỡ quyền ghi.
- Báo cáo tuần: số sự cố, tỉ lệ đúng, chi phí, việc đáng lẽ đã làm ở Shadow.
- Danh sách kiểm cho từng lần lên nấc.

## Không làm ở đây

- Không tự lên nấc.

## Xong khi

- [ ] Dừng khẩn cấp thử được bằng cả Telegram lẫn `kubectl`.
- [ ] Bạn duyệt từng lần lên nấc dựa trên báo cáo.
