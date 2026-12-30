# T09. Telegram: báo tin và lệnh cơ bản

Mốc: M1. Phụ thuộc: [T05](T05-luu-tru-may-trang-thai.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Bạn thấy được agent đang làm gì, và chỉ mình bạn ra lệnh được cho nó.

## Phạm vi

- Long polling, chỉ nhận đúng một user ID trong chat riêng.
- Một sự cố một tin, cập nhật tại chỗ thay vì gửi liên tục.
- Lệnh `/status`, `/incidents`, `/pause`, `/resume`.
- Che secret trước khi gửi. Telegram lỗi thì xếp hàng gửi lại.

## Không làm ở đây

- Chưa có nút duyệt (T24).

## Xong khi

- [ ] Tài khoản khác nhắn lệnh thì không có tác dụng và có dòng nhật ký.
- [ ] `/pause` có hiệu lực ngay và còn nguyên sau khi khởi động lại.
