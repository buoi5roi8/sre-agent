# T07. Theo dõi event của Kubernetes

Mốc: M1. Phụ thuộc: [T05](T05-luu-tru-may-trang-thai.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Bắt được lỗi mà chưa có rule alert nào viết cho nó.

## Phạm vi

- Theo dõi event cảnh báo và trạng thái container: CrashLoopBackOff, OOMKilled, ImagePullBackOff, FailedScheduling, probe lỗi, node NotReady.
- Ngưỡng cho từng loại để một lần probe trượt không thành sự cố.
- Nối lại khi mất kết nối mà không bỏ sót hoặc nhân đôi.

## Không làm ở đây

- Không xử lý log.

## Xong khi

- [ ] Từng kịch bản lỗi trong T02 sinh đúng tín hiệu.
- [ ] Deploy bình thường không sinh tín hiệu nào.
