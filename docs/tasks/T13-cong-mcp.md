# T13. Cổng MCP

Mốc: M2. Phụ thuộc: [T03](T03-kiem-chung-mcp.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Mọi dữ liệu AI nhìn thấy đều đi qua một chỗ kiểm soát được.

## Phạm vi

- Một MCP server đứng trước hai server kia, chỉ mở các công cụ đã chọn ở T03, chia theo từng vai.
- Che secret trên mọi kết quả, kể cả giá trị `env` trong manifest và mật khẩu trong URL kết nối nằm trong log.
- Cắt theo giới hạn kích thước, giới hạn khoảng thời gian query.
- Ghi nhật ký từng lời gọi kèm mã sự cố.
- Chỉ nhận kết nối từ analyst và controller.

## Không làm ở đây

- Không có công cụ ghi nào.

## Xong khi

- [ ] Bộ mẫu secret giả không lọt qua ở bất kỳ công cụ nào.
- [ ] Gọi công cụ ngoài danh sách bị từ chối.
- [ ] Query quá rộng bị cắt kèm thông báo rõ để AI thu hẹp lại.
