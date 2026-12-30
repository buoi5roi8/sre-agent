# Các quyết định

Chốt ngày 2026-12-30. Khi đổi một quyết định, sửa ngay dòng tương ứng và ghi ngày đổi.

## Đã chốt với chủ dự án

| # | Chủ đề | Quyết định | Hệ quả |
|---|---|---|---|
| D01 | Quyền tự chạy | Danh sách hành động chia 2 nhóm: nhóm A tự chạy, nhóm B phải duyệt | Xem [policy](policy.md#danh-sách-hành-động) |
| D02 | Hành động tự chạy | Xoá 1 pod lỗi, rollout restart Deployment, scale up trong giới hạn, rollback bản deploy vừa lên | Rollback được tự chạy nên điều kiện của nó chặt nhất |
| D03 | Ngoài danh sách | Agent chạy sau khi được duyệt, chỉ trên một số loại tài nguyên | Người duyệt duyệt đúng một patch cụ thể; patch đổi thì phải duyệt lại |
| D04 | Phạm vi ghi | Mọi namespace trừ namespace hệ thống | RBAC không có luật cấm, nên cần thêm ValidatingAdmissionPolicy |
| D05 | Workload có dữ liệu | StatefulSet được ghi khi đã duyệt, không bao giờ tự chạy | PVC và Secret vẫn cấm hoàn toàn |
| D06 | Database migration | Migration luôn tương thích ngược, không cần CI đánh dấu | Nếu quy trình này thay đổi, phải chuyển rollback sang nhóm B |
| D07 | Cách deploy | CI chạy Helm hoặc kubectl | Lần deploy sau sẽ ghi đè thay đổi của agent, nên mọi báo cáo phải nhắc sửa trong repo |
| D08 | Cluster | Kubernetes 1.30 trở lên | ValidatingAdmissionPolicy đã ổn định từ 1.30, không cần cài thêm Kyverno hay Gatekeeper |
| D09 | Giám sát hiện có | Prometheus, Alertmanager, Loki, Grafana. Chưa có traces | Bản đầu không có subagent traces, chỉ để sẵn chỗ cắm |
| D10 | Nguồn Detect | Alertmanager, Kubernetes events, và log bất thường | Phần log phải học trước, rồi chạy im lặng, sau đó mới mở sự cố |
| D11 | Nguồn deploy | Chỉ xem trên cluster (so các revision của workload) | Không cần token Git, code không gửi cho AI |
| D12 | Chuẩn bằng chứng | Code chạy lại từng query, cộng 2 nguồn độc lập, cộng AI phản biện | Thiếu một điều thì không được tự chạy |
| D13 | MCP | Dùng MCP server có sẵn ở chế độ chỉ đọc | Ghim phiên bản, và đặt cổng MCP của mình phía trước |
| D14 | Người duyệt | Chỉ chủ dự án, qua chat riêng Telegram | Khi chủ dự án vắng thì không ai khác duyệt được |
| D15 | Không ai duyệt | Nhắc mỗi 5 phút, hết hạn sau 30 phút, sự cố vẫn mở | Có nút phân tích lại để nhận đề xuất mới |
| D16 | Khi nào rollback | Triệu chứng cũ chưa hết, hoặc có sự cố mới liên quan | Sự cố không liên quan thì mở riêng |
| D17 | Sau khi validate thất bại | Phân tích lại, mọi hành động tiếp theo của sự cố đó phải duyệt | Sai một lần là mất quyền tự chạy trong sự cố đó |
| D18 | Model AI | Hỗ trợ nhiều bên: Claude và OpenRouter | Cần một lớp chung cho các adapter |
| D19 | Dùng gói Claude | Làm cả hai cách, chọn bằng cấu hình: API key trả bằng credit của gói, và OAuth token qua Claude Code | Xem [so sánh bên dưới](#hai-cách-dùng-gói-claude) |
| D20 | Ngôn ngữ | Go | Một file chạy duy nhất, image nhỏ |
| D21 | Lưu trữ | SQLite trên PVC | Controller chỉ chạy 1 bản |
| D22 | Post-mortem | Lưu trong agent, gửi file Markdown qua Telegram | Không cần token Notion hay Git |
| D23 | Lên prod | 4 nấc: Observe, Shadow, Approve, Auto | Xem [policy](policy.md#bốn-nấc-vận-hành) |
| D24 | Nơi diễn tập | kind, sau đó là cluster staging | |
| D25 | Theo dõi việc | File trong repo | Bảng tiến độ ở [plan.md](plan.md) |
| D26 | Hướng làm | Tự xây như kế hoạch, đo HolmesGPT làm mốc trước khi viết phần Analysis | Thêm T32. Kết quả có thể đổi cách làm T14 và T15 |

## Mặc định tôi đặt, chờ bạn xác nhận

Các giá trị này chưa được hỏi trực tiếp. Tất cả đều là cấu hình, đổi được mà không phải sửa code.

| # | Mặc định | Vì sao |
|---|---|---|
| M01 | Trần chi phí AI: 90 USD/tháng, 10 USD/ngày, 1,5 USD/sự cố | Nằm trong 100 USD credit của gói Max. Mức mỗi sự cố là ước tính, sẽ chỉnh sau khi có số liệu ở nấc Observe |
| M02 | Sự cố chỉ dựa trên log bất thường thì không bao giờ được tự chạy hành động | Log lạ chưa chắc là lỗi |
| M03 | Namespace hệ thống: `kube-system`, `kube-public`, `kube-node-lease`, `sre-agent`, namespace của monitoring, ingress và cert-manager | Hỏng các chỗ này thì ảnh hưởng cả cluster hoặc agent bị mù |
| M04 | Tối đa 1 thao tác ghi cùng lúc, 3 lần tự chạy mỗi giờ, 1 lần mỗi sự cố, nghỉ 60 phút trên cùng workload | Chặn vòng lặp sửa đi sửa lại |
| M05 | Từ 5 workload trở lên cùng lỗi trong 5 phút thì tắt tự chạy | Lỗi diện rộng thường do hạ tầng, sửa từng workload là sai chỗ |
| M06 | Scale up tối đa gấp đôi và không quá 10 pod | |
| M07 | Chỉ tự rollback khi lỗi bắt đầu trong vòng 60 phút sau deploy, và bản cũ từng chạy ổn ít nhất 1 giờ | |
| M08 | 10 phút theo dõi tính từ lúc rollout xong. Không có traffic thì kéo dài thêm một lần 10 phút, rồi giao cho người | Không có traffic thì không chứng minh được đã hết lỗi |
| M09 | Tối đa 2 vòng phân tích mỗi sự cố | |
| M10 | Báo cáo bằng tiếng Việt | |
| M11 | Agent chính và AI phản biện dùng model mạnh; các subagent đọc dữ liệu dùng model rẻ hơn | Phần đọc dữ liệu tốn token nhiều nhất nhưng dễ hơn |
| M12 | Không cài HolmesGPT hay kagent vào prod, chỉ lấy ý tưởng và bộ test | Xem [phần dưới](#học-gì-từ-holmesgpt-và-kagent) |

## Hai cách dùng gói Claude

Kiểm tra tài liệu của Anthropic ngày 2026-12-30.

| | API key trả bằng credit của gói | OAuth token (`claude setup-token`) |
|---|---|---|
| Chi phí | Credit mỗi tháng: Max 100 USD, Ultra 200 USD, Team 20 USD (Standard) hoặc 100 USD (Premium) mỗi seat, gộp chung tối đa 500 USD. Không cộng dồn sang tháng sau | Trừ vào hạn mức sử dụng của gói |
| Gói áp dụng | Max, Ultra, Team | Mọi gói trả phí |
| Cách gọi | Agent gọi thẳng API | Chạy file `claude` gốc, thêm khoảng 320 MB vào image |
| Khi hết | API dừng tới tháng sau, trừ khi đã mua thêm credit | Dùng chung hạn mức với chủ tài khoản, có thể hết giữa đêm |
| Hạn của khoá | Không tự hết hạn | 1 năm, phải tạo lại |
| Điều khoản | Anthropic yêu cầu sản phẩm và dịch vụ dùng cách này | Hạn mức được mô tả là cho "ordinary, individual usage". Chạy trực 24/7 cho prod của công ty là vùng xám, nên hỏi Anthropic trước |

Nguồn:
- https://support.claude.com/en/articles/17154008-monthly-api-credits-for-max-ultra-and-team-plans
- https://support.claude.com/en/articles/15036540-use-the-claude-agent-sdk-with-your-claude-plan
- https://code.claude.com/docs/en/legal-and-compliance
- https://code.claude.com/docs/en/authentication

## Khác gì so với Versus

Theo sách và [README của Versus](https://github.com/VersusControl/versus-incident) ngày 2026-12-30.

| | Versus | sre-agent |
|---|---|---|
| Detect | Log bất thường, webhook (có Alertmanager), bản đồ Kubernetes chỉ đọc | Alertmanager và Kubernetes events là chính, log bất thường bổ sung |
| Analysis | Theo sách: một lần gọi AI trên mẫu log. Nguồn metrics và traces chỉ có ở bản Enterprise | Nhiều subagent đọc metrics, logs, trạng thái Kubernetes và lịch sử deploy |
| Resolve | Không có. README ghi "It never changes anything in the cluster" | Có, trong danh sách hành động và lớp chặn của Kubernetes |
| Validate | README không nhắc tới | Theo dõi 10 phút, rollback nếu xấu đi |
| Hạ tầng | File hoặc PostgreSQL, web UI | SQLite, Telegram |

## Học gì từ HolmesGPT và kagent

Đọc mã nguồn ngày 2026-12-30: HolmesGPT `0df5364`, kagent `4eee234`, kagent-tools bản `main`. Cả ba dùng giấy phép Apache 2.0, nên phần nào chép về phải giữ ghi công. HolmesGPT đã được chạy thử với API server, Prometheus và Loki thật, nhưng **AI là bản giả lập**, nên chưa biết gì về chất lượng phân tích. kagent chỉ đọc mã, chưa chạy.

**Vì sao không dùng thẳng**

| | HolmesGPT | kagent |
|---|---|---|
| Hợp ở chỗ | Trả về mọi lời gọi công cụ kèm tham số và kết quả. Chạy lại thử một query PromQL và một query LogQL ra đúng kết quả cũ | Viết bằng Go, có bước duyệt cho từng công cụ |
| Vướng ở chỗ | Gửi nguyên văn mật khẩu trong `env` và trong log cho AI. Không thấy trần chi phí theo sự cố, chỉ có trần số bước. Thêm một dịch vụ Python, chart mặc định xin 2 GB RAM | Bản 1.x bắt buộc có Substrate, PostgreSQL và kho snapshot. Chart kagent-tools mặc định cấp toàn quyền trên cluster (`rbac.readOnly: false`) |
| OAuth của gói Claude | Tài liệu không hướng dẫn, chưa thử | Harness Claude Code chỉ nhận API key hoặc Bedrock |

**Lấy về**

| Ý tưởng | Nguồn | Dùng ở |
|---|---|---|
| Kịch bản lỗi có đáp án (293 ca, 108 ca gắn nhãn `kubernetes`) | HolmesGPT | T02, T20, T32 |
| Chia đối tượng thành bị ảnh hưởng, đã kiểm và khoẻ, thay đổi vì lý do khác, chưa kiểm | HolmesGPT | T15 |
| Không chạy lại lời gọi công cụ giống hệt | HolmesGPT | T14 |
| Một agent có đủ công cụ, không có subagent, làm mốc so sánh | HolmesGPT | T15, T20 |
| Cách điều khiển Claude Code từ Go | kagent | T19 |

Bảng đo của chính HolmesGPT ([2026-11-04](https://github.com/HolmesGPT/holmesgpt/blob/master/docs/development/evaluations/history/results_20261104_150441.md), 22 ca, mỗi ca chạy một lần): model tốt nhất đúng 22/22. Trong nhóm model Claude, bản đạt cao nhất đúng 21/22, tốn trung bình 0,20 USD và cao nhất 0,45 USD mỗi ca. Vì vậy trần 1,5 USD mỗi sự cố ở M01 có vẻ đủ cho bốn subagent, nhưng cần đo lại.
