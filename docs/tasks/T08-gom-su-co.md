# T08. Khử trùng lặp và gom thành sự cố

Mốc: M1. Phụ thuộc: [T06](T06-nhan-alertmanager.md), [T07](T07-theo-doi-event.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Một sự cố thật ra một tin báo, không phải hai mươi.

## Phạm vi

- Dấu vân tay tín hiệu, cửa sổ chờ 60 giây, gộp theo workload, node, namespace trong 5 phút.
- Phát hiện lỗi diện rộng và gộp thành sự cố cấp cluster.
- Tín hiệu mới của sự cố đang mở thì gắn thêm vào, không mở mới.
- Alert tự tắt thì đóng sự cố.

## Không làm ở đây

- Không dùng AI để gom.

## Xong khi

- [ ] Kịch bản OOM sinh cả alert lẫn event nhưng chỉ ra một sự cố.
- [ ] Hai lỗi độc lập ở hai namespace ra hai sự cố.
- [ ] Tắt một node ra một sự cố cấp cluster.
