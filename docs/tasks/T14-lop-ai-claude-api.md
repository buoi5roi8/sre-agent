# T14. Lớp AI và adapter Claude API

Mốc: M2. Phụ thuộc: [T05](T05-luu-tru-may-trang-thai.md), [T13](T13-cong-mcp.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Chạy được một vai AI có công cụ và nhận về JSON đúng dạng, trong giới hạn tiền.

## Phạm vi

- Interface chung: prompt, công cụ, dạng JSON, trần chi phí, thời hạn.
- Adapter gọi thẳng Claude API bằng SDK Go chính thức, có prompt caching.
- Tính tiền từng lần gọi, trần theo sự cố, ngày, tháng, lưu trong SQLite của controller.
- Kiểm JSON theo schema ở phía mình, từ chối bản không hợp lệ.
- AI gọi lại đúng một công cụ với đúng tham số cũ thì không chạy lại, chỉ nhắc AI đổi hướng.

## Không làm ở đây

- Adapter khác ở T18 và T19.

## Xong khi

- [ ] Chạm trần thì dừng gọi, sự cố vẫn được báo.
- [ ] JSON sai dạng, AI từ chối, hết giờ, lỗi mạng đều có test và không làm treo sự cố.
