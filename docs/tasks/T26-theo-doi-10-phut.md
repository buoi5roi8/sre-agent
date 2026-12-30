# T26. Theo dõi 10 phút sau khi sửa

Mốc: M4. Phụ thuộc: [T08](T08-gom-su-co.md), [T21](T21-danh-sach-hanh-dong.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Biết chắc sửa xong là khỏi, không phải chỉ là im lặng.

## Phạm vi

- Chụp chỉ số trước khi sửa, đo mỗi 30 giây sau khi rollout xong.
- Ba kết quả: đạt, thất bại, không kết luận được.
- Phân biệt sự cố liên quan và không liên quan theo policy.
- Hiện tiến trình trên cùng một tin Telegram.

## Không làm ở đây

- Không tự rollback (T27).

## Xong khi

- [ ] Không có traffic hoặc mất Prometheus không bao giờ ra kết quả đạt.
- [ ] Lỗi ở service không liên quan không làm trượt.
- [ ] Khởi động lại agent ở phút thứ 5 thì theo dõi tiếp, không tính lại từ đầu.
