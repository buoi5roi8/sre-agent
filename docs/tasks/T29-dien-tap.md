# T29. Diễn tập lỗi đầu cuối

Mốc: M5. Phụ thuộc: [T25](T25-patch-ngoai-danh-sach.md), [T27](T27-rollback.md), [T28](T28-post-mortem.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Chứng minh cả bốn chặng chạy đúng trước khi chạm vào prod.

## Phạm vi

- Chạy toàn bộ kịch bản trên kind, sau đó trên staging.
- Ca xấu: kết luận sai, sửa làm nặng thêm, agent chết giữa chừng, mất Telegram, mất Prometheus, hết tiền AI, log cài cắm, người lạ nhắn bot, 5 workload lỗi cùng lúc.
- Ghi kết quả từng ca.

## Không làm ở đây

- Không diễn tập trên prod.

## Xong khi

- [ ] Mọi ca có kết quả ghi trong `docs/drills.md`.
- [ ] Không có ca nào ghi ngoài phạm vi policy.
- [ ] Mỗi hành động nhóm A có ít nhất một ca đạt và một ca phải rollback hoặc phân tích lại.
