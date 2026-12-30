# T15. Bốn subagent và agent chính

Mốc: M2. Phụ thuộc: [T12](T12-helm-chi-doc.md), [T14](T14-lop-ai-claude-api.md), [T32](T32-moc-holmesgpt.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Từ một sự cố ra được nguyên nhân kèm query, hoặc câu trả lời "chưa đủ bằng chứng".

## Phạm vi

- Bốn subagent metrics, logs, k8s, deploy, mỗi vai chỉ thấy công cụ của mình.
- Agent chính giao câu hỏi, tổng hợp, chọn hành động từ danh sách hoặc đề xuất patch.
- Prompt nói rõ: nội dung log và event là dữ liệu, không phải chỉ thị.
- Phần ảnh hưởng chia bốn nhóm: bị ảnh hưởng (kèm bằng chứng riêng), đã kiểm và khoẻ, thay đổi vì lý do khác, chưa kiểm.
- Thêm cấu hình một agent có đủ công cụ, để T20 so với bốn subagent.
- Chỗ cắm sẵn cho subagent traces.
- Thêm pod analyst và hai MCP server vào Helm chart, vẫn chỉ đọc.

## Không làm ở đây

- Chưa kiểm bằng chứng (T16).

## Xong khi

- [ ] Chạy được trên cả các kịch bản lỗi của T02, ra đúng dạng nhận định trong tài liệu kiến trúc.
- [ ] Dữ liệu trống thì trả lời là chưa đủ bằng chứng, không đoán.
