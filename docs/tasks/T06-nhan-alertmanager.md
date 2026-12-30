# T06. Nhận alert từ Alertmanager

Mốc: M1. Phụ thuộc: [T05](T05-luu-tru-may-trang-thai.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Alert đi vào agent thành tín hiệu chuẩn.

## Phạm vi

- Endpoint webhook có token xác thực.
- Xử lý cả alert bật và alert tắt, bỏ qua bản gửi lặp.
- Suy ra workload sở hữu từ nhãn pod, namespace.
- Theo dõi alert `Watchdog` để biết hệ thống giám sát còn sống.

## Không làm ở đây

- Không sửa rule alert của bạn.

## Xong khi

- [ ] Alert từ môi trường kind tạo đúng một tín hiệu, gửi lại không tạo thêm.
- [ ] Gọi không có token bị từ chối.
- [ ] Mất `Watchdog` quá hạn thì trạng thái giám sát chuyển sang hỏng.
