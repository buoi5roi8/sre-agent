# T01. Khung dự án Go và CI

Mốc: M0. Phụ thuộc: không. Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Có repo Go build, test và đóng image được, để mọi việc sau chỉ cần thêm code.

## Phạm vi

- Một module Go, một file chạy với hai lệnh con `controller` và `analyst`.
- Đọc cấu hình từ file YAML và biến môi trường, báo lỗi rõ khi thiếu.
- Log dạng JSON, có mã sự cố trong mọi dòng liên quan.
- CI trên GitHub Actions: lint, test, quét lỗ hổng, build image đa kiến trúc.
- Image chạy không cần root, hệ thống file chỉ đọc.

## Không làm ở đây

- Chưa có logic nghiệp vụ nào.

## Xong khi

- [ ] CI xanh trên một pull request mẫu.
- [ ] Chạy image với `controller --help` và `analyst --help` ra đúng nội dung.
- [ ] Image chuẩn dưới 100 MB.
