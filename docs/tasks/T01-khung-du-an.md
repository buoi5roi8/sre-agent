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

- [x] CI xanh ([lần chạy ngày 2026-12-30](https://github.com/buoi5roi8/sre-agent/actions/runs/52733008807), chạy khi push vì chưa mở pull request).
- [x] Chạy image với `controller --help` và `analyst --help` ra đúng nội dung.
- [x] Image chuẩn dưới 100 MB (đo được 16 MB).
