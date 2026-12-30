# T17. AI phản biện

Mốc: M2. Phụ thuộc: [T16](T16-kiem-bang-chung.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Có một lượt tìm cách bác bỏ kết luận trước khi agent được phép tự chạy.

## Phạm vi

- Vai riêng, không thấy phần lập luận của agent chính, chỉ thấy kết luận và bằng chứng.
- Có quyền query để tìm bằng chứng ngược.
- Muốn bác bỏ cũng phải kèm bằng chứng, và bằng chứng đó cũng bị kiểm lại.
- Chỉ chạy khi đề xuất thuộc nhóm A, để tiết kiệm.

## Không làm ở đây

- Không tự sửa kết luận, chỉ bác bỏ hoặc không.

## Xong khi

- [ ] Kết luận sai được cài sẵn trong bộ test bị bác bỏ.
- [ ] Bác bỏ không kèm bằng chứng thì không có hiệu lực, nhưng sự cố phải chuyển sang xin duyệt.
