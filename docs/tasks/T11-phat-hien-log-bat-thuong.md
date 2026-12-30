# T11. Phát hiện log bất thường

Mốc: M1. Phụ thuộc: [T08](T08-gom-su-co.md), [T09](T09-telegram-co-ban.md), [T10](T10-hoc-mau-log.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Bắt được lỗi chưa ai đoán trước, mà không làm phiền bạn vì những thứ vô hại.

## Phạm vi

- Mẫu lỗi mới, và mẫu quen tăng vọt so với mức thường (mặc định 3 độ lệch chuẩn, có sàn số dòng tối thiểu).
- Ba chế độ riêng cho phần log: học, im lặng, mở sự cố.
- Thời gian ân hạn 30 phút cho workload mới.
- Nút "Bình thường" trên Telegram để đánh dấu mẫu vô hại.

## Không làm ở đây

- Sự cố chỉ dựa trên log không bao giờ được tự chạy hành động.

## Xong khi

- [ ] Kịch bản log lạ trong T02 được phát hiện; deploy đổi định dạng log không gây bão tin.
- [ ] Mẫu đã đánh dấu bình thường không báo lại.
