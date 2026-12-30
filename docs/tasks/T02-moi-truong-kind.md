# T02. Môi trường thử trên kind

Mốc: M0. Phụ thuộc: [T01](T01-khung-du-an.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Một lệnh dựng được cluster giống thật để thử lỗi.

## Phạm vi

- Script dựng kind (Kubernetes 1.30 trở lên) cùng Prometheus, Alertmanager, Loki, Grafana.
- Ứng dụng mẫu gồm 3 service gọi nhau và một StatefulSet, có tạo traffic đều.
- Script gây lỗi: OOM, image sai, crash sau deploy, CPU cao, service phụ thuộc chết, log lỗi lạ.
- Mỗi script có lệnh dọn về trạng thái ban đầu.
- Lấy khoảng 15 kịch bản Kubernetes, Prometheus và Loki từ [bộ test của HolmesGPT](https://github.com/HolmesGPT/holmesgpt/tree/master/tests/llm/fixtures/test_ask_holmes) (Apache 2.0, giữ ghi công), viết thêm ca cần rollback và ca log chứa chỉ thị cài cắm.
- Chạy trên GitHub Actions hoặc máy của bạn. Phiên Claude Code trên web không tạo được Pod (máy ảo chặn `oom_score_adj` âm), chỉ chạy được test cần mỗi API server.

## Không làm ở đây

- Không cài agent, chỉ dựng sân thử.

## Xong khi

- [ ] Dựng xong từ máy trắng bằng một lệnh.
- [ ] Mỗi script lỗi làm bật đúng alert hoặc event mong đợi trong 5 phút.
