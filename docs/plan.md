# Kế hoạch

32 việc, chia 6 mốc. Mỗi việc là một file riêng có mục tiêu, phạm vi và điều kiện xong, đủ nhỏ để gói trong một pull request.

**Ba quy tắc của kế hoạch:**
1. Không cấp quyền ghi trên prod trước khi xong M4. Sửa được mà chưa theo dõi và rollback được thì chưa an toàn.
2. T03 và T04 là hai việc kiểm chứng. Nếu kết quả khác với giả định thì sửa thiết kế trước, rồi mới làm tiếp.
3. Trạng thái chỉ ghi ở bảng này, không ghi lại trong từng file việc.

Trạng thái: ⬜ chưa làm, 🔄 đang làm, ✅ xong, ⛔ bị chặn.

## M0. Nền móng

Chứng minh các giả định rủi ro nhất trước khi viết nhiều code.

| Việc | Nội dung | Phụ thuộc | Trạng thái |
|---|---|---|---|
| [T01](tasks/T01-khung-du-an.md) | Khung dự án Go và CI | – | 🔄 |
| [T02](tasks/T02-moi-truong-kind.md) | Môi trường thử trên kind | T01 | ⬜ |
| [T03](tasks/T03-kiem-chung-mcp.md) | Kiểm chứng hai MCP server có sẵn | T02 | ⬜ |
| [T04](tasks/T04-kiem-chung-lop-chan.md) | Kiểm chứng lớp chặn của Kubernetes | T02 | ⬜ |
| [T05](tasks/T05-luu-tru-may-trang-thai.md) | Lưu trữ và máy trạng thái | T01 | ⬜ |

## M1. Detect

Gom alert, event và log lạ thành sự cố, báo Telegram. Cài được lên staging, chưa có quyền ghi.

| Việc | Nội dung | Phụ thuộc | Trạng thái |
|---|---|---|---|
| [T06](tasks/T06-nhan-alertmanager.md) | Nhận alert từ Alertmanager | T05 | ⬜ |
| [T07](tasks/T07-theo-doi-event.md) | Theo dõi event của Kubernetes | T05 | ⬜ |
| [T08](tasks/T08-gom-su-co.md) | Khử trùng lặp và gom thành sự cố | T06, T07 | ⬜ |
| [T09](tasks/T09-telegram-co-ban.md) | Telegram: báo tin và lệnh cơ bản | T05 | ⬜ |
| [T10](tasks/T10-hoc-mau-log.md) | Học mẫu log bình thường từ Loki | T02, T05 | ⬜ |
| [T11](tasks/T11-phat-hien-log-bat-thuong.md) | Phát hiện log bất thường | T08, T09, T10 | ⬜ |
| [T12](tasks/T12-helm-chi-doc.md) | Helm chart bản chỉ đọc, cài lên staging | T08, T09 | ⬜ |

## M2. Analysis

Tìm nguyên nhân kèm bằng chứng đã kiểm lại. **Xong mốc này là bật được nấc Observe trên prod**.

| Việc | Nội dung | Phụ thuộc | Trạng thái |
|---|---|---|---|
| [T13](tasks/T13-cong-mcp.md) | Cổng MCP | T03 | ⬜ |
| [T14](tasks/T14-lop-ai-claude-api.md) | Lớp AI và adapter Claude API | T05, T13 | ⬜ |
| [T15](tasks/T15-subagent.md) | Bốn subagent và agent chính | T12, T14, T32 | ⬜ |
| [T16](tasks/T16-kiem-bang-chung.md) | Kiểm lại bằng chứng | T05, T15 | ⬜ |
| [T17](tasks/T17-ai-phan-bien.md) | AI phản biện | T16 | ⬜ |
| [T18](tasks/T18-adapter-openrouter.md) | Adapter OpenRouter và chuyển dự phòng | T14 | ⬜ |
| [T19](tasks/T19-adapter-claude-code.md) | Adapter Claude Code dùng OAuth | T14 | ⬜ |
| [T20](tasks/T20-bo-danh-gia.md) | Bộ đánh giá chất lượng phân tích | T16, T32 | ⬜ |
| [T32](tasks/T32-moc-holmesgpt.md) | Đo mốc bằng HolmesGPT | T02 | ⬜ |

## M3. Resolve

Hành động, cổng quyết định, duyệt. Xong mốc này là bật được nấc Shadow.

| Việc | Nội dung | Phụ thuộc | Trạng thái |
|---|---|---|---|
| [T21](tasks/T21-danh-sach-hanh-dong.md) | Danh sách hành động và bộ thực thi | T04, T05 | ⬜ |
| [T22](tasks/T22-cong-quyet-dinh.md) | Cổng quyết định, giới hạn tần suất, nút dừng | T17, T21 | ⬜ |
| [T23](tasks/T23-quyen-ghi-chinh-thuc.md) | RBAC ghi và admission policy bản chính thức | T04, T12 | ⬜ |
| [T24](tasks/T24-duyet-telegram.md) | Duyệt trên Telegram | T09, T22 | ⬜ |
| [T25](tasks/T25-patch-ngoai-danh-sach.md) | Patch ngoài danh sách | T23, T24 | ⬜ |

## M4. Validate

Theo dõi, rollback, post-mortem.

| Việc | Nội dung | Phụ thuộc | Trạng thái |
|---|---|---|---|
| [T26](tasks/T26-theo-doi-10-phut.md) | Theo dõi 10 phút sau khi sửa | T08, T21 | ⬜ |
| [T27](tasks/T27-rollback.md) | Rollback và phân tích lại | T22, T26 | ⬜ |
| [T28](tasks/T28-post-mortem.md) | Post-mortem | T16, T26 | ⬜ |

## M5. Lên prod

Diễn tập, tự giám sát, vận hành. Xong mốc này mới bật Approve rồi Auto trên prod.

| Việc | Nội dung | Phụ thuộc | Trạng thái |
|---|---|---|---|
| [T29](tasks/T29-dien-tap.md) | Diễn tập lỗi đầu cuối | T25, T27, T28 | ⬜ |
| [T30](tasks/T30-tu-giam-sat.md) | Agent tự giám sát | T12, T16 | ⬜ |
| [T31](tasks/T31-len-prod.md) | Hướng dẫn vận hành và lên prod từng nấc | T29, T30 | ⬜ |

## Thứ tự làm

```mermaid
flowchart LR
  subgraph M0[M0. Nền móng]
    T01
    T02
    T03
    T04
    T05
  end
  subgraph M1[M1. Detect]
    T06
    T07
    T08
    T09
    T10
    T11
    T12
  end
  subgraph M2[M2. Analysis]
    T13
    T14
    T15
    T16
    T17
    T18
    T19
    T20
    T32
  end
  subgraph M3[M3. Resolve]
    T21
    T22
    T23
    T24
    T25
  end
  subgraph M4[M4. Validate]
    T26
    T27
    T28
  end
  subgraph M5[M5. Lên prod]
    T29
    T30
    T31
  end
  T01 --> T02
  T02 --> T03
  T02 --> T04
  T01 --> T05
  T05 --> T06
  T05 --> T07
  T06 --> T08
  T07 --> T08
  T05 --> T09
  T02 --> T10
  T05 --> T10
  T08 --> T11
  T09 --> T11
  T10 --> T11
  T08 --> T12
  T09 --> T12
  T03 --> T13
  T05 --> T14
  T13 --> T14
  T12 --> T15
  T14 --> T15
  T32 --> T15
  T05 --> T16
  T15 --> T16
  T16 --> T17
  T14 --> T18
  T14 --> T19
  T16 --> T20
  T32 --> T20
  T02 --> T32
  T04 --> T21
  T05 --> T21
  T17 --> T22
  T21 --> T22
  T04 --> T23
  T12 --> T23
  T09 --> T24
  T22 --> T24
  T23 --> T25
  T24 --> T25
  T08 --> T26
  T21 --> T26
  T22 --> T27
  T26 --> T27
  T16 --> T28
  T26 --> T28
  T25 --> T29
  T27 --> T29
  T28 --> T29
  T12 --> T30
  T16 --> T30
  T29 --> T31
  T30 --> T31
```

Làm song song được:
- Sau T01: T02 và T05.
- Sau T02: T03 và T04.
- T10 và T11 (log bất thường) tách khỏi đường chính, chậm lại cũng không chặn việc khác. Nên bắt đầu T10 sớm vì phần học cần thời gian chạy.
- T32 (đo mốc HolmesGPT) làm được ngay sau T02, song song với M1.
- T18, T19 và T20 độc lập với nhau.
- T21 không cần chờ Analysis, làm được ngay sau T04 và T05.

## Rủi ro chính

| Rủi ro | Cách xử lý | Kiểm ở |
|---|---|---|
| Kết luận sai nhưng nghe hợp lý | Code chạy lại query, 2 nguồn độc lập, AI phản biện, 10 phút theo dõi | T16, T17, T20 |
| Log chứa nội dung lừa AI | AI không có quyền ghi; hành động nằm trong danh sách; patch lạ phải duyệt | T20, T29 |
| Quyền sửa Deployment bị lợi dụng để lấy Secret | Admission policy khoá các trường nhạy cảm trong pod template | T04, T23 |
| Agent sửa đi sửa lại cùng một chỗ | Giới hạn tần suất, mất quyền tự chạy sau một lần sai | T22, T27 |
| Tự rollback nhầm bản đang tốt | Điều kiện thời gian chặt, bật riêng sau cùng ở nấc Auto | T21, T31 |
| Lần deploy sau ghi đè thay đổi | Post-mortem luôn nhắc sửa trong repo với giá trị cụ thể | T28 |
| Không có traces nên không biết đủ service liên quan | Nhãn khai báo phụ thuộc; ghi nhận là giới hạn | T26 |
| Agent chết đúng lúc có sự cố | Alertmanager gửi thẳng alert critical tới Telegram | T12, T30 |
| Dùng OAuth token cho prod của công ty có thể vướng điều khoản | Xác nhận với Anthropic trước, có sẵn đường API key | T19 |
