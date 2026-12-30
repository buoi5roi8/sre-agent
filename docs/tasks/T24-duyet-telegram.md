# T24. Duyệt trên Telegram

Mốc: M3. Phụ thuộc: [T09](T09-telegram-co-ban.md), [T22](T22-cong-quyet-dinh.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Bạn duyệt đúng thứ mình nhìn thấy, và chỉ đúng một lần.

## Phạm vi

- Tin xin duyệt theo mẫu trong policy, nút Duyệt, Từ chối, Phân tích lại.
- Nhắc mỗi 5 phút, hết hạn sau 30 phút.
- Phiếu gắn với mã băm hành động và phiên bản đối tượng.
- Kiểm lại điều kiện ngay trước khi chạy.

## Không làm ở đây

- Chưa có patch tự do (T25).

## Xong khi

- [ ] Bấm hai lần chỉ chạy một lần. Bấm nút cũ sau 30 phút không có tác dụng.
- [ ] Đối tượng đổi giữa lúc chờ thì phiếu bị huỷ và có tin giải thích.
- [ ] Khởi động lại agent khi đang chờ duyệt: phiếu vẫn đúng hạn cũ.
