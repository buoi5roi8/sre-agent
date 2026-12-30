# T05. Lưu trữ và máy trạng thái

Mốc: M0. Phụ thuộc: [T01](T01-khung-du-an.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Sự cố sống sót qua việc agent khởi động lại, và không bao giờ chạy một hành động hai lần.

## Phạm vi

- Bảng SQLite: sự cố, tín hiệu, bằng chứng, hành động, phiếu duyệt, chi phí AI, nhật ký.
- Máy trạng thái theo sơ đồ trong tài liệu kiến trúc, từ chối bước chuyển không hợp lệ.
- Ghi ý định trước khi hành động, đối chiếu lại khi khởi động.
- Nhật ký chỉ ghi thêm. Dọn dữ liệu cũ theo số ngày cấu hình.

## Không làm ở đây

- Chưa có hành động thật.

## Xong khi

- [ ] Test mọi bước chuyển hợp lệ và không hợp lệ.
- [ ] Tắt đột ngột ở từng trạng thái rồi bật lại: sự cố tiếp tục đúng chỗ, không lặp hành động.
