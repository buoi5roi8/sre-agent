# Kiến trúc

## Các thành phần

Hai pod, một file chạy Go với hai lệnh con.

```mermaid
flowchart LR
  AM[Alertmanager] -->|webhook| C
  EV[Kubernetes events] --> C
  LK[Loki] -->|log lỗi| C
  subgraph P1[Pod controller: có quyền ghi, không gọi AI]
    C[Detect, máy trạng thái, cổng quyết định, thực thi, validate]
    DB[(SQLite trên PVC)]
    C --- DB
  end
  subgraph P2[Pod analyst: gọi AI, không có quyền ghi]
    A[Điều phối subagent]
    G[Cổng MCP: danh sách công cụ, che secret, cắt kết quả]
    KM[MCP Kubernetes, chỉ đọc]
    GM[MCP Grafana, chỉ đọc]
    A --> G
    G --> KM
    G --> GM
  end
  C -->|yêu cầu phân tích| A
  A -->|kết luận và bằng chứng| C
  C -->|chạy lại query| G
  C <-->|long polling| TG[Telegram]
  C -->|eviction, patch| K8S[Kubernetes API]
  KM --> K8S
  GM --> GF[Grafana: Prometheus, Loki]
  A --> LLM[Claude hoặc OpenRouter]
```

| Pod | Container | Token Kubernetes | Bí mật nắm giữ | Ra internet |
|---|---|---|---|---|
| controller | controller | `sre-controller` | Token Telegram | api.telegram.org |
| analyst | analyst và cổng MCP | Không gắn | Khoá AI | API của nhà cung cấp AI |
| analyst | kubernetes-mcp | `sre-reader` | Không | Không cần |
| analyst | grafana-mcp | Không gắn | Token Grafana quyền Viewer | Không cần |

Vì sao tách hai pod: tiến trình đọc log lạ và nói chuyện với AI không bao giờ giữ quyền ghi hay token Telegram, nên nó không thể tự sửa cluster hay tự duyệt cho mình.

NetworkPolicy chuẩn của Kubernetes chỉ lọc theo IP và cổng, và áp cho cả pod. Muốn giới hạn theo tên miền thì cần CNI hỗ trợ (ví dụ Cilium) hoặc proxy. Bản đầu chỉ mở cổng 443 ra ngoài và ghi nhận giới hạn này.

## Vòng đời sự cố

```mermaid
stateDiagram-v2
  [*] --> Open: Detect gom tín hiệu
  Open --> Analyzing
  Analyzing --> HandedOver: không đủ bằng chứng, hoặc đang ở Observe hay Shadow
  Analyzing --> AwaitingApproval: cần duyệt
  Analyzing --> Executing: nhóm A, qua đủ 10 cổng
  AwaitingApproval --> Executing: được duyệt
  AwaitingApproval --> HandedOver: từ chối hoặc quá 30 phút
  HandedOver --> Analyzing: bấm phân tích lại
  Executing --> Validating: rollout xong
  Executing --> RollingBack: chạy lỗi giữa chừng
  Validating --> Resolved: đạt
  Validating --> RollingBack: thất bại, hoàn tác được
  Validating --> Analyzing: thất bại, không có gì để hoàn tác
  Validating --> HandedOver: không kết luận được
  RollingBack --> Analyzing: khoá quyền tự chạy
  RollingBack --> HandedOver: rollback lỗi, hoặc đối tượng đã bị người khác đổi
  Resolved --> [*]: post-mortem
  HandedOver --> [*]: chủ dự án đóng
```

Quy tắc chung:
- Ghi trạng thái xuống SQLite **trước** khi gây tác động lên cluster. Khi khởi động lại giữa lúc `Executing`, controller so đối tượng thật với ý định đã ghi rồi mới quyết định làm tiếp.
- Alert tự tắt trước khi có hành động thì chuyển sang `Resolved`, ghi chú là tự hồi phục.
- Quá 2 vòng phân tích thì chuyển `HandedOver`.

## Chặng 1: Detect

Toàn bộ là code thường, không gọi AI.

1. **Nhận tín hiệu** từ webhook Alertmanager, event cảnh báo của Kubernetes, và bộ phát hiện log bất thường.
2. **Chuẩn hoá** về một dạng: thời điểm, nguồn, namespace, workload sở hữu, mức độ, mô tả. Che secret ngay tại đây.
3. **Khử trùng lặp** theo dấu vân tay của tín hiệu.
4. **Gom thành sự cố**: chờ 60 giây, rồi gộp các tín hiệu cùng workload, cùng node, hoặc cùng namespace trong 5 phút.
5. **Kiểm tra lỗi diện rộng**: nhiều workload cùng lỗi thì gộp làm một sự cố cấp cluster và tắt tự chạy.

**Log bất thường** theo ý tưởng Versus: gom dòng log thành mẫu, đếm tần suất từng mẫu, báo khi có mẫu lỗi mới hoặc mẫu quen tăng vọt so với mức thường. Loki có sẵn API nhận diện mẫu (`/loki/api/v1/patterns`, phải bật `pattern_ingester`), nên việc T10 sẽ thử dùng nó trước khi tự viết bộ gom mẫu.

## Chặng 2: Analysis

```mermaid
sequenceDiagram
  participant C as Controller
  participant L as Agent chính
  participant S as Subagent (metrics, logs, k8s, deploy)
  participant G as Cổng MCP
  participant R as AI phản biện
  C->>L: sự cố và mốc thời gian
  L->>S: giao câu hỏi cho từng subagent
  S->>G: truy vấn chỉ đọc
  G-->>S: dữ liệu đã che secret
  S-->>L: phát hiện kèm query
  L-->>C: nguyên nhân, bằng chứng, đề xuất
  C->>G: chạy lại từng query
  C->>R: kết luận đã qua kiểm tra
  R->>G: tìm bằng chứng ngược
  R-->>C: bác bỏ được hay không
```

| Subagent | Công cụ được dùng | Câu hỏi chính |
|---|---|---|
| metrics | Truy vấn Prometheus | Chỉ số nào lệch, bắt đầu lúc nào |
| logs | Truy vấn Loki, mẫu log | Lỗi nào xuất hiện hoặc tăng vọt trước triệu chứng |
| k8s | Đọc pod, event, workload, node | Pod chết vì gì, có thiếu tài nguyên không |
| deploy | Đọc ReplicaSet và ControllerRevision | Có gì vừa thay đổi, khác bản trước ở đâu |
| traces | Chưa có | Khi có Tempo: bật thêm nhóm công cụ Tempo của MCP Grafana |

### Dạng của một nhận định

```json
{
  "claim": "Container api bị OOMKilled ba lần trong 10 phút trước khi tỉ lệ lỗi tăng",
  "role": "cause",
  "source": "app_metrics",
  "tool": "query_prometheus",
  "query": "max_over_time(container_memory_working_set_bytes{namespace=\"shop\",container=\"api\"}[10m])",
  "start": "2026-12-30T02:00:00Z",
  "end": "2026-12-30T02:10:00Z",
  "expect": { "reduce": "max", "op": ">=", "value": 510000000 },
  "observed": 536000000
}
```

`observed` là số AI nhìn thấy. Controller chạy lại query và chỉ tin số của chính nó.

### Cổng MCP

Mọi lời gọi công cụ đều đi qua cổng này, dù dùng adapter AI nào. Lý do: khi chạy bằng Claude Code, vòng gọi công cụ nằm trong tiến trình `claude`, code Go không chen vào được. Đặt che secret, danh sách công cụ và nhật ký ở cổng thì cả hai cách đều được bảo vệ như nhau.

### Lớp AI

Một interface duy nhất: chạy một vai (prompt, danh sách công cụ, dạng JSON đầu ra, trần chi phí) và trả về JSON. Việc điều phối subagent nằm trong Go, nên cả ba adapter chỉ khác cách gọi:

| Adapter | Cách gọi | Ghi chú |
|---|---|---|
| Claude API | SDK Go chính thức | Khoá thường hoặc khoá trả bằng credit của gói |
| Claude Code (OAuth) | Chạy file `claude` ở chế độ `-p`, tắt hết công cụ có sẵn, chỉ nạp cổng MCP | Image riêng, nặng thêm khoảng 320 MB. Không dùng `--bare` vì chế độ đó không đọc OAuth token |
| OpenRouter | API tương thích OpenAI | Dự phòng |

Thứ tự ưu tiên khai báo trong cấu hình. Bên chính lỗi hoặc hết lượt thì chuyển sang bên kế tiếp và ghi rõ trong báo cáo.

## Chặng 3: Resolve

1. Đối chiếu đề xuất với danh sách hành động; không khớp thì xếp vào nhóm C.
2. Qua [các cổng quyết định](policy.md#các-cổng-phải-qua-để-được-tự-chạy).
3. Xin duyệt nếu cần.
4. Chụp lại đối tượng và chỉ số trước khi sửa.
5. Chạy thử (dry-run) trên API server, sau đó chạy thật.
6. Chờ rollout xong.

## Chặng 4: Validate

Theo [quy tắc Validate](policy.md#quy-tắc-validate). Đạt thì viết post-mortem, thất bại thì rollback rồi phân tích lại.

**Post-mortem** gồm: tóm tắt, ảnh hưởng, dòng thời gian, nguyên nhân kèm bằng chứng, hành động đã làm và ai duyệt, kết quả validate, việc cần làm tiếp. Dòng thời gian, bằng chứng và hành động do code lấy thẳng từ SQLite; AI chỉ viết phần diễn giải. Luôn có mục nhắc sửa trong repo, vì lần deploy sau của CI sẽ ghi đè thay đổi trên cluster.

## Khi chính agent hỏng

- Alertmanager vẫn gửi thẳng alert mức critical tới Telegram bằng receiver riêng, không đi qua agent. Agent chết thì vẫn có người biết.
- Có alert riêng khi agent ngừng hoạt động.
- Agent theo dõi alert `Watchdog` của Alertmanager; mất tín hiệu này nghĩa là hệ thống giám sát hỏng, và quyền tự chạy bị tắt.
- Hết tiền AI hoặc mọi nhà cung cấp đều lỗi: Detect và thông báo vẫn chạy.

## Phiên bản tham khảo lúc lập kế hoạch

Ghim lại bằng digest khi làm T03.

| Thành phần | Phiên bản |
|---|---|
| kubernetes-mcp-server | 0.2.0 |
| mcp-grafana | 1.6.3 |
| MCP Go SDK | 1.9.1 |
| Anthropic Go SDK | 2.27.0 |
| client-go | 0.38.0 (chọn bản khớp cluster) |
| go-telegram/bot | 1.33.0 |
| modernc.org/sqlite | 1.64.0 |
