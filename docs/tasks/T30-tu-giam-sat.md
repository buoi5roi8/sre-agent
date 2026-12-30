# T30. Agent tự giám sát

Mốc: M5. Phụ thuộc: [T12](T12-helm-chi-doc.md), [T16](T16-kiem-bang-chung.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Agent hỏng thì có người biết.

## Phạm vi

- Metrics: sự cố, thời gian từng chặng, tỉ lệ bằng chứng bị huỷ, chi phí, hành động, hàng đợi Telegram.
- Alert: agent ngừng, chi phí gần trần, token sắp hết hạn, không đọc được Loki hay Prometheus.
- Một dashboard Grafana.

## Không làm ở đây

- Không theo dõi ứng dụng của bạn, việc đó đã có Prometheus.

## Xong khi

- [ ] Tắt agent thì alert tới Telegram bằng đường không qua agent.
- [ ] Mỗi alert có một dòng hướng dẫn xử lý.
