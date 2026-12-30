# T22. Cổng quyết định, giới hạn tần suất, nút dừng

Mốc: M3. Phụ thuộc: [T17](T17-ai-phan-bien.md), [T21](T21-danh-sach-hanh-dong.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Một hàm duy nhất trả lời: tự chạy, xin duyệt, hay từ chối, kèm lý do.

## Phạm vi

- Mười cổng trong policy, mỗi cổng một hàm test được riêng.
- Giới hạn tần suất, nghỉ giữa các lần, phát hiện lỗi diện rộng.
- Bốn nấc vận hành và bật riêng từng hành động. Nấc Shadow ghi lại việc đáng lẽ sẽ làm.
- Tự hạ nấc sau một lần tự chạy làm xấu đi.

## Không làm ở đây

- Không có đường vòng nào bỏ qua hàm này.

## Xong khi

- [ ] Test từng cổng trượt riêng lẻ: không cái nào cho tự chạy.
- [ ] Mọi quyết định có dòng nhật ký nêu cổng nào đạt, cổng nào trượt.
- [ ] `/pause` chặn được cả hành động đã duyệt nhưng chưa chạy.
