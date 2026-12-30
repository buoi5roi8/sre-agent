# T23. RBAC ghi và admission policy bản chính thức

Mốc: M3. Phụ thuộc: [T04](T04-kiem-chung-lop-chan.md), [T12](T12-helm-chi-doc.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Quyền ghi được cài riêng, bật có chủ đích, và tự kiểm tra được.

## Phạm vi

- Đưa kết quả T04 vào chart, tắt theo mặc định.
- Tự kiểm khi khởi động: thử ghi dry-run vào namespace hệ thống, không bị chặn thì khoá ở Shadow.
- Danh sách namespace hệ thống và trần số pod là cấu hình.

## Không làm ở đây

- Không cấp thêm quyền ngoài bảng trong policy.

## Xong khi

- [ ] Bộ test của T04 chạy lại trên bản cài bằng Helm.
- [ ] Gỡ admission policy khi đang chạy: agent phát hiện và ngừng ghi.
