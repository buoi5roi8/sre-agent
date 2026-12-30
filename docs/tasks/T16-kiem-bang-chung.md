# T16. Kiểm lại bằng chứng

Mốc: M2. Phụ thuộc: [T05](T05-luu-tru-may-trang-thai.md), [T15](T15-subagent.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Kết luận không chứng minh được thì bị huỷ, không có ngoại lệ.

## Phạm vi

- Controller chạy lại từng query qua cổng MCP và so với điều kiện mong đợi.
- Huỷ nhận định không đạt; nhận định cốt lõi bị huỷ thì huỷ cả kết luận.
- Đếm số nguồn độc lập theo bảng trong policy, kiểm thứ tự thời gian.
- Lưu ảnh chụp kết quả để post-mortem dùng được khi dữ liệu gốc đã hết hạn.

## Không làm ở đây

- Không dùng AI ở bước này.

## Xong khi

- [ ] Query bịa, sai số, sai khoảng thời gian, không có dữ liệu đều bị huỷ.
- [ ] kube-state-metrics cộng API server chỉ được tính là một nguồn.
- [ ] Tin Telegram hiển thị query và số do controller đo được.
