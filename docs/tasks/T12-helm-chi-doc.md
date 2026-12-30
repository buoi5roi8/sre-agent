# T12. Helm chart bản chỉ đọc, cài lên staging

Mốc: M1. Phụ thuộc: [T08](T08-gom-su-co.md), [T09](T09-telegram-co-ban.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Có bản chạy thật sớm trên staging, chưa có rủi ro gì.

## Phạm vi

- Chart cài controller, PVC, `sre-reader`, NetworkPolicy. **Không có ClusterRole ghi.**
- Bí mật lấy từ Secret bạn tạo sẵn, chart không chứa giá trị.
- Mẫu cấu hình Alertmanager: gửi webhook cho agent, và gửi thẳng alert critical tới Telegram bằng receiver riêng.
- Hướng dẫn cài và gỡ.

## Không làm ở đây

- Chưa có phân tích bằng AI.

## Xong khi

- [ ] Cài và gỡ sạch trên kind và staging.
- [ ] Tắt agent thì alert critical vẫn tới Telegram.
- [ ] `kubectl auth can-i` xác nhận agent không ghi được gì.
