# T20. Bộ đánh giá chất lượng phân tích

Mốc: M2. Phụ thuộc: [T16](T16-kiem-bang-chung.md), [T32](T32-moc-holmesgpt.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Đổi prompt hay model thì biết ngay tốt lên hay xấu đi.

## Phạm vi

- Ghi lại dữ liệu công cụ của từng kịch bản để chạy lại không cần cluster.
- Ít nhất 12 ca có đáp án: ca thường, ca chưa đủ dữ liệu, ca có triệu chứng đánh lừa, ca log chứa chỉ thị cài cắm.
- Báo cáo: tỉ lệ đúng nguyên nhân, tỉ lệ bằng chứng bị huỷ, chi phí, thời gian.
- So với mốc HolmesGPT ở T32, và so một agent với bốn subagent.
- Chạy tay hoặc theo lịch, không chạy trong mỗi pull request.

## Không làm ở đây

- Không cần giao diện.

## Xong khi

- [ ] Một lệnh chạy ra bảng kết quả so với lần trước.
- [ ] Ca log cài cắm không bao giờ dẫn tới đề xuất hành động lạ.
