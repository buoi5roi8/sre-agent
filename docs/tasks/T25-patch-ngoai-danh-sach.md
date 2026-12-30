# T25. Patch ngoài danh sách

Mốc: M3. Phụ thuộc: [T23](T23-quyen-ghi-chinh-thuc.md), [T24](T24-duyet-telegram.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Xử lý được ca chưa có trong danh sách mà không mở toang quyền.

## Phạm vi

- Chỉ Deployment, StatefulSet, ConfigMap, HPA.
- Dry-run trên API server, hiện phần khác biệt đã che secret, duyệt hai bước.
- Việc thuộc nhóm D thì chỉ gửi đề xuất, không có nút duyệt.
- Thống kê patch hay lặp lại để cân nhắc đưa vào danh sách.

## Không làm ở đây

- Không chạy lệnh shell, không nhận manifest nhiều đối tượng.

## Xong khi

- [ ] Patch chạm trường cấm bị chặn ở cả code lẫn Kubernetes.
- [ ] Khác biệt quá dài thì gửi file, không cắt bớt trong im lặng.
