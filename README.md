# sre-agent

Agent trực on-call cho một cluster Kubernetes. Agent gom alert, tìm nguyên nhân kèm bằng chứng kiểm lại được, sửa trong phạm vi được phép, theo dõi 10 phút sau khi sửa, rồi viết post-mortem hoặc rollback.

Lấy ý tưởng từ Versus SRE Agent (code thường lọc trước, AI chỉ vào cuộc ở bước cuối), nhưng gọn hơn và có thêm hai chặng Resolve và Validate.

**Trạng thái:** đang ở bước lập kế hoạch, chưa có code.

## Đọc theo thứ tự

1. [Kế hoạch và bảng tiến độ](docs/plan.md): 31 việc nhỏ, chia 6 mốc.
2. [Policy và quyền hạn](docs/policy.md): agent được làm gì, khi nào phải hỏi, cái gì không bao giờ được làm.
3. [Kiến trúc](docs/architecture.md): các thành phần, vòng đời sự cố, cách kiểm bằng chứng.
4. [Các quyết định](docs/decisions.md): điều đã chốt, lý do, và các mặc định còn chờ xác nhận.
