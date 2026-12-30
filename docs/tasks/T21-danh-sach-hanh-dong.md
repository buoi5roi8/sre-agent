# T21. Danh sách hành động và bộ thực thi

Mốc: M3. Phụ thuộc: [T04](T04-kiem-chung-lop-chan.md), [T05](T05-luu-tru-may-trang-thai.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Mỗi hành động là một đoạn code có điều kiện, giới hạn và cách hoàn tác, không phải lệnh do AI viết.

## Phạm vi

- Cài A1 đến A4 và B1 đến B6. Mỗi hành động có: kiểm điều kiện, chạy thử, chạy thật, chờ xong, hoàn tác.
- Chụp đối tượng trước khi sửa.
- Patch có điều kiện phiên bản để không ghi đè thay đổi của người khác.
- Gắn nhãn cho đối tượng: agent sửa, mã sự cố, thời điểm.

## Không làm ở đây

- Chưa nối với AI.

## Xong khi

- [ ] Mỗi hành động có test trên kind cho: chạy được, sai điều kiện, bị Kubernetes chặn, hoàn tác.
- [ ] A1 bị PodDisruptionBudget từ chối thì dừng, không thử cách khác.
