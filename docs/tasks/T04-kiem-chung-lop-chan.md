# T04. Kiểm chứng lớp chặn của Kubernetes

Mốc: M0. Phụ thuộc: [T02](T02-moi-truong-kind.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Chứng minh RBAC cộng ValidatingAdmissionPolicy chặn được đúng những gì policy hứa. Đây là giả định quan trọng nhất của cả thiết kế.

## Phạm vi

- Bản nháp ClusterRole cho `sre-controller` theo bảng quyền trong policy.
- Bản nháp admission policy: namespace hệ thống, trường nhạy cảm trong pod template, trần số pod, nhãn chỉ đọc, node chỉ được đổi `unschedulable`.
- Kiểm riêng hai đường dễ lọt: eviction và subresource `scale`, nơi API server không thấy nhãn của workload.
- Bộ test gọi API bằng chính danh tính `sre-controller`.

## Không làm ở đây

- Chưa đóng gói vào Helm (T23).

## Xong khi

- [ ] Mỗi mục trong nhóm D của policy có ít nhất một test bị từ chối.
- [ ] Mỗi hành động A1 đến B6 có một test được phép.
- [ ] Mục nào không chặn được bằng Kubernetes thì được ghi thẳng vào policy là chỉ có code giữ.
