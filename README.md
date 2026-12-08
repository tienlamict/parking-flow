# Hệ thống quản lý bãi đỗ xe thông minh

Bài tập môn *Mô hình hóa và phân tích phần mềm*. Mô hình nằm trong [spec.md](spec.md); mã Go hiện thực và kiểm chứng mô hình đó. Kế hoạch ở [plan.md](plan.md).

## Chạy

Cần Go 1.24 trở lên.

```powershell
go test ./...                    # toàn bộ test
go run ./cmd/modeltool check     # đối chiếu biểu đồ trạng thái trong mã với spec.md
go run ./cmd/modeltool mermaid   # vẽ lại docs/generated/trang-thai.md từ mã
```

## Mô hình và mã liên hệ thế nào

- Mỗi biểu đồ trạng thái ở spec §7 là một bảng chuyển trạng thái trong `internal/entity/<thực thể>/trangthai.go`. Giá trị của trạng thái và sự kiện chính là nhãn trên biểu đồ.
- `test/conformance` đọc trực tiếp các biểu đồ trong `spec.md` và so với bảng trong mã.
- Chỗ nào mã cố ý khác spec đều được khai báo kèm mã `MF-xx`, giải thích trong [docs/model-feedback.md](docs/model-feedback.md).
- [docs/generated/trang-thai.md](docs/generated/trang-thai.md) là biểu đồ vẽ lại từ mã, để so trực quan với spec.
- [docs/design-model.md](docs/design-model.md) ghi các quyết định thiết kế `TK-xx` khi chuyển từ mô hình phân tích sang mã.

## Cấu trúc

| Thư mục | Vai trò |
|---|---|
| `internal/fsm` | Máy trạng thái tổng quát, đọc biểu đồ Mermaid, đối chiếu với spec |
| `internal/entity/*` | Thực thể theo biểu đồ lớp spec §6.1 (Entity trong mẫu BCE) |
| `internal/boundary` | Interface tới tác nhân ngoài: đồng hồ, thiết bị, cổng thanh toán (Boundary) |
| `internal/control` | Lớp điều khiển, mỗi lớp hiện thực một nhóm use case (Control) |
| `internal/repository` | Interface Repo và bản lưu trong bộ nhớ, khóa theo tên |
| `internal/dulieumau` | Bãi xe và bảng giá mẫu cho test và demo |
| `internal/model` | Danh sách mọi biểu đồ trạng thái, sinh tài liệu |
| `cmd/modeltool` | Công cụ dòng lệnh kiểm tra và sinh biểu đồ |
| `test/conformance` | Test mã khớp spec |
| `test/acceptance` | Test nghiệm thu NT và các luồng use case, qua lớp điều khiển |
