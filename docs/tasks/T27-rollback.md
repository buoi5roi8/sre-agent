# T27. Rollback và phân tích lại

Mốc: M4. Phụ thuộc: [T22](T22-cong-quyet-dinh.md), [T26](T26-theo-doi-10-phut.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Sửa sai thì trả lại nguyên trạng và mất quyền tự chạy.

## Phạm vi

- Hoàn tác theo từng hành động, chỉ khi đối tượng chưa bị ai khác đổi.
- Theo dõi rút gọn sau rollback để chắc hệ thống về mức trước khi sửa.
- Khoá tự chạy cho sự cố đó, phân tích lại với bằng chứng mới, tối đa 2 vòng.
- Rollback lỗi thì báo khẩn và dừng.

## Không làm ở đây

- Không rollback thay đổi do người hoặc CI làm.

## Xong khi

- [ ] Từng hành động hoàn tác được có test rollback trên kind.
- [ ] CI deploy giữa lúc theo dõi: agent không rollback, có báo.
- [ ] Hành động không hoàn tác được chuyển thẳng sang phân tích lại.
