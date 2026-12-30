# T32. Đo mốc bằng HolmesGPT

Mốc: M2. Phụ thuộc: [T02](T02-moi-truong-kind.md). Trạng thái: xem [plan.md](../plan.md).

## Mục tiêu

Biết một công cụ có sẵn làm được tới đâu trên đúng loại sự cố của mình, trước khi tự viết phần phân tích.

## Phạm vi

- Chạy HolmesGPT bản ghim phiên bản trên các kịch bản của T02, bằng ServiceAccount chỉ đọc, tắt công cụ `internet`.
- Dùng cùng model dự định cho agent. Cần một API key có trần chi tiêu.
- Ghi lại: đúng nguyên nhân hay không, chi phí, thời gian, số lần gọi công cụ.
- Chạy lại các query mà HolmesGPT trả về để đo tỉ lệ bằng chứng kiểm được.

## Không làm ở đây

- Không cài lên staging hay prod, không bật phần tự sửa của HolmesGPT.

## Xong khi

- [ ] Bảng kết quả nằm trong `docs/holmesgpt-baseline.md`.
- [ ] Có quyết định ghi trong `docs/decisions.md`: tự viết phần phân tích, hay dùng HolmesGPT cho phần đó.
