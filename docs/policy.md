# Policy và quyền hạn

Nguyên tắc chung: **AI chỉ đề xuất, code quyết định, Kubernetes chặn.** Đầu ra của AI luôn bị coi là dữ liệu chưa tin được, vì log và event mà nó đọc có thể chứa nội dung cài cắm.

## Ba lớp bảo vệ

| Lớp | Ai giữ | Chặn được gì |
|---|---|---|
| 1. Cổng quyết định | Code trong controller | Kết luận thiếu bằng chứng, hành động sai điều kiện, chưa được duyệt, vượt tần suất |
| 2. RBAC | Kubernetes | Mọi động từ và loại tài nguyên không được cấp |
| 3. ValidatingAdmissionPolicy | Kubernetes | Ghi vào namespace hệ thống, đổi trường nhạy cảm, vượt trần số pod |

Lớp 2 và 3 vẫn đứng vững khi code của agent có lỗi. Nhưng Kubernetes không biết chủ dự án đã bấm duyệt hay chưa. Ranh giới "phải duyệt" chỉ do lớp 1 giữ, nên phần đó cần được test kỹ nhất.

## Tách quyền đọc và ghi

| Danh tính | Quyền trên Kubernetes | Có gọi AI không |
|---|---|---|
| `sre-reader` (dùng cho MCP Kubernetes) | Chỉ đọc | Có, phía sau cổng MCP |
| `sre-controller` | Đọc và ghi theo bảng bên dưới | Không |
| Container gọi AI | Không có token Kubernetes | Có |

**Quyền đọc** được liệt kê từng loại, không dùng `*`: pod, log của pod, event, service, endpoint, configmap, node, namespace, deployment, replicaset, statefulset, daemonset, controllerrevision, job, cronjob, HPA, PDB, ingress, networkpolicy, và số đo từ metrics-server.

**Không cấp cho bất kỳ danh tính nào:**
- `secrets`, kể cả chỉ đọc. Vì vậy agent không đọc được lịch sử release của Helm (Helm lưu trong Secret). Lịch sử deploy lấy từ ReplicaSet và ControllerRevision.
- `nodes/proxy`. Tài liệu Kubernetes nêu rõ quyền `get` ở đây không phải quyền chỉ đọc, vì nó mở đường tới API của kubelet. Hệ quả: các công cụ đọc log và số đo chi tiết của node trong MCP Kubernetes sẽ không dùng được; số đo node lấy từ Prometheus.
- `pods/exec`, `pods/attach`, `pods/portforward`.

**Quyền ghi của `sre-controller`:**

| Tài nguyên | Động từ | Dùng cho |
|---|---|---|
| `pods/eviction` | create | A1 |
| `deployments` | patch | A2, A3, A4, B1, B2, C |
| `statefulsets` | patch | B6, C |
| `horizontalpodautoscalers` | patch | B5, C |
| `cronjobs` | patch | B3 |
| `nodes` | patch | B4 |
| `configmaps` | patch | C |

Không có `create` (trừ eviction), không có `delete`, không có `update` cho bất kỳ loại nào.

Cũng không cấp subresource `scale`. Đổi số pod bằng cách patch thẳng Deployment, vì khi đi qua `scale` thì API server không thấy nhãn của workload và lớp 3 không kiểm được.

## Danh sách hành động

### Nhóm A: tự chạy khi qua hết các cổng

| Mã | Hành động | Điều kiện riêng | Hoàn tác |
|---|---|---|---|
| A1 | Xoá 1 pod lỗi | Pod thuộc Deployment, còn ít nhất 1 pod khác sẵn sàng. Dùng Eviction API để PodDisruptionBudget được tôn trọng | Không có |
| A2 | Rollout restart Deployment | Chiến lược RollingUpdate, không có rollout nào đang chạy, còn ít nhất 1 pod sẵn sàng | Không có |
| A3 | Scale up Deployment | Không có HPA quản lý, tối đa gấp đôi, không vượt trần, cluster còn chỗ | Trả về số pod cũ |
| A4 | Rollback về revision liền trước | Lỗi bắt đầu trong vòng 60 phút sau deploy, bản cũ từng chạy ổn ít nhất 1 giờ, chưa rollback lần nào trong sự cố này | Đưa bản mới trở lại |

A4 chỉ trả lại pod template. ConfigMap đã bị sửa cùng lúc với deploy thì không quay lại theo, và agent phải nói rõ điều này nếu thấy ConfigMap thay đổi trong cùng khoảng thời gian.

### Nhóm B: có sẵn nhưng phải duyệt

| Mã | Hành động | Giới hạn | Hoàn tác |
|---|---|---|---|
| B1 | Đổi CPU hoặc memory limit/request | Tối đa gấp đôi | Trả về giá trị cũ |
| B2 | Scale down | Không về 0 | Trả về số pod cũ |
| B3 | Tạm dừng hoặc mở lại CronJob | | Đảo lại |
| B4 | Cordon hoặc uncordon node | Không drain | Đảo lại |
| B5 | Đổi min/max của HPA | Không vượt trần số pod | Trả về giá trị cũ |
| B6 | Rollout restart StatefulSet | Từng pod một, dừng nếu pod trước chưa sẵn sàng | Không có |

### Nhóm C: ngoài danh sách, patch tự do phải duyệt

- Chỉ trên Deployment, StatefulSet, ConfigMap, HPA.
- Người duyệt thấy đúng phần khác biệt sẽ được áp dụng, sau khi API server đã chạy thử (dry-run) thành công.
- Phiếu duyệt gắn với mã băm của patch và phiên bản hiện tại của đối tượng. Một trong hai thay đổi thì phiếu mất hiệu lực.
- Bấm duyệt hai bước, vì đây là hành động chưa có điều kiện viết sẵn.

### Nhóm D: không bao giờ, kể cả khi đã duyệt

- Đọc hoặc ghi Secret.
- Đụng vào PVC, PV, StorageClass.
- Đụng vào RBAC, CRD, webhook, admission policy.
- Xoá bất kỳ workload, namespace hay node nào; drain node.
- Chạy lệnh trong pod.
- Ghi vào namespace hệ thống, gồm cả namespace của chính agent.
- Đổi trong pod template: `serviceAccountName`, `hostNetwork`, `hostPID`, `hostIPC`, volume `hostPath`, chế độ `privileged`, hoặc thêm tham chiếu tới Secret mới.

Mục cuối là bắt buộc. Ai sửa được pod template thì gián tiếp chạm được mọi Secret và ServiceAccount trong namespace đó, dù RBAC không cấp quyền đọc Secret.

Với các việc này, agent chỉ gửi đề xuất để chủ dự án tự làm.

### Đánh dấu chỉ đọc cho từng workload

Workload có nhãn `sre-agent.io/mode: read-only` thì agent chỉ phân tích. Lớp 3 kiểm nhãn này trên chính đối tượng bị sửa. Ngoại lệ là A1: lệnh eviction không mang nhãn của workload, nên chỉ có code (lớp 1) kiểm.

## Các cổng phải qua để được tự chạy

Trượt bất kỳ cổng nào thì chuyển sang xin duyệt hoặc chỉ báo cáo.

1. Đang ở nấc Auto và loại hành động này đã được bật.
2. Mọi bằng chứng của kết luận đã được code chạy lại và khớp.
3. Có ít nhất 2 nguồn độc lập, và nguyên nhân xảy ra trước triệu chứng.
4. AI phản biện không bác bỏ được.
5. Sự cố không phải chỉ dựa trên log bất thường.
6. Sự cố này chưa có lần validate thất bại nào.
7. Điều kiện riêng của hành động đạt, kiểm tra trực tiếp trên API server ngay trước khi chạy.
8. Chưa chạm giới hạn tần suất và không có lỗi diện rộng.
9. Không có thao tác ghi hay rollout nào khác đang chạy trên workload đó.
10. Prometheus và Alertmanager đang hoạt động. Không đo được thì không validate được, nên không được sửa.

## Quy tắc bằng chứng

- Mỗi nhận định gồm: câu nhận định, nguồn, query nguyên văn, khoảng thời gian tuyệt đối, và điều kiện mong đợi dạng máy kiểm được (ví dụ `max >= 0.95` hoặc `count >= 1`).
- Controller tự chạy lại query. Query lỗi, không có dữ liệu, hoặc không đạt điều kiện thì **huỷ nhận định đó**.
- Nhận định cốt lõi bị huỷ thì **huỷ cả kết luận**.
- Bốn nguồn được tính là độc lập với nhau:

| Nguồn | Gồm |
|---|---|
| Trạng thái Kubernetes | API server, event, kube-state-metrics |
| Số đo ứng dụng và tài nguyên | cAdvisor, node-exporter, số đo do ứng dụng tự phát |
| Log | Loki |
| Lịch sử thay đổi | Các revision của workload |

  kube-state-metrics nằm trong Prometheus nhưng chỉ chép lại API server, nên không được tính là nguồn thứ hai.
- "Chưa đủ bằng chứng để kết luận" là câu trả lời hợp lệ. Khi đó agent gửi những gì đã thu thập và không đề xuất hành động.

## Duyệt trên Telegram

- Agent dùng long polling, không mở cổng nào ra internet.
- Chỉ nhận lệnh từ đúng một Telegram user ID, trong chat riêng. Người khác nhắn thì bỏ qua và ghi nhật ký.
- Mỗi nút dùng được một lần, hết hạn sau 30 phút, nhắc lại mỗi 5 phút.
- Tin xin duyệt gồm: nguyên nhân, bằng chứng, hành động, phần khác biệt, cách hoàn tác, và điều xấu nhất có thể xảy ra.
- Bấm duyệt không có nghĩa là chạy mù. Controller kiểm tra lại cổng 7, 9 và 10 rồi mới chạy.
- Lệnh `/pause` dừng ngay mọi thao tác ghi. Telegram chỉ hạ được nấc; muốn lên nấc phải đổi cấu hình Helm, để mất điện thoại không đồng nghĩa với mất quyền kiểm soát.

## Quy tắc Validate

1. Trước khi sửa, controller chụp lại đối tượng và các chỉ số: số pod sẵn sàng, số lần restart, tỉ lệ lỗi, độ trễ, danh sách alert đang bật.
2. Đồng hồ 10 phút bắt đầu khi rollout xong, đo mỗi 30 giây.
3. **Đạt** khi alert gốc đã tắt, triệu chứng không xuất hiện lại trong 5 phút cuối, không có sự cố liên quan, và có traffic.
4. **Thất bại ngay** khi số pod sẵn sàng tụt dưới mức trước khi sửa, có CrashLoop mới, hoặc có sự cố mới liên quan. **Thất bại khi hết giờ** nếu triệu chứng ban đầu vẫn còn.
5. **Không kết luận được** khi không có traffic hoặc mất dữ liệu đo: kéo dài một lần, sau đó giao cho người. Không được coi là đạt.
6. Sự cố "liên quan" là sự cố ở chính workload đó, hoặc ở workload khai báo phụ thuộc vào nó qua nhãn `sre-agent.io/depends-on`. Chưa có traces nên agent không tự biết hết ai gọi ai; đây là giới hạn đã biết.
7. Trước khi rollback, nếu đối tượng đã bị người khác hoặc CI thay đổi sau agent thì không rollback, chỉ báo cho chủ dự án.
8. A1, A2, B6 không có gì để hoàn tác. Thất bại thì chuyển thẳng sang phân tích lại.

## Bốn nấc vận hành

| Nấc | Agent làm gì | Điều kiện lên nấc tiếp theo |
|---|---|---|
| Observe | Gom alert, phân tích, báo Telegram | Ít nhất 7 ngày; số mẫu log mới mỗi ngày đã giảm hẳn; chi phí nằm trong trần |
| Shadow | Thêm: ghi lại hành động nó sẽ làm, không chạy | Ít nhất 14 ngày hoặc 10 sự cố; ít nhất 80% nguyên nhân được bạn đánh giá đúng; không có đề xuất nguy hiểm nào |
| Approve | Mọi hành động đều chờ duyệt, có validate và rollback | Riêng từng loại hành động: ít nhất 5 lần chạy đúng, 0 lần sai |
| Auto | Nhóm A được tự chạy, bật riêng từng loại | |

Mỗi báo cáo có nút Đúng/Sai để lấy số liệu cho các điều kiện trên. Controller tự hạ về Approve sau một lần hành động tự chạy làm tình hình xấu đi.

Khi khởi động, controller gửi thử một lệnh ghi dạng dry-run vào namespace hệ thống. Nếu Kubernetes không chặn, agent không được rời nấc Shadow.

## Dữ liệu

- Mọi dữ liệu đi qua bước che secret trước khi tới AI, Telegram hoặc SQLite: token, JWT, khoá AWS, mật khẩu trong URL, email, và giá trị biến môi trường có tên nhạy cảm.
- Che secret chỉ giảm rủi ro chứ không chắc chắn tuyệt đối. Khoá nào từng lộ trong log thì phải đổi.
- Kết quả mỗi lần gọi công cụ bị cắt theo giới hạn kích thước.
- Nhật ký hành động chỉ ghi thêm, không sửa: ai duyệt, lúc nào, patch nào, kết quả ra sao.
