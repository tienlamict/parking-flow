# Hệ thống quản lý bãi đỗ xe thông minh

Bài tập môn *Mô hình hóa và phân tích phần mềm*. Mô hình nằm trong [spec.md](spec.md); mã Go hiện thực và kiểm chứng mô hình đó. Kế hoạch ở [plan.md](plan.md).

Trọng tâm của dự án không phải là một phần mềm hoàn chỉnh, mà là cho thấy mô hình phân tích được chuyển thành thiết kế và mã như thế nào, và mã được dùng để kiểm tra ngược lại mô hình.

## Chạy

Cần Go 1.24 trở lên. Chỉ dùng thư viện chuẩn.

```powershell
go test ./...                    # toàn bộ test
go run ./cmd/demo                # liệt kê kịch bản demo
go run ./cmd/demo dat-cho        # chạy một kịch bản
go run ./cmd/demo all            # chạy mọi kịch bản
go run ./cmd/modeltool check     # đối chiếu mã với mô hình
go run ./cmd/modeltool sinh      # sinh lại tài liệu từ mã
```

Các kịch bản demo: `dat-cho`, `vang-lai`, `ve-thang`, `het-han-giu-cho`, `su-co`, `dat-cho-dong-thoi`. Mỗi kịch bản in từng bước theo use case, lệnh gửi tới thiết bị cổng và mọi lần chuyển trạng thái:

```
[08/12 12:00] UC08 bước 1–6    Xe tới cổng vào đúng giờ hẹn
   ↳ LuotGui LG-0001 (30A12345, Đặt chỗ): [*] → Đang gửi
   ↳ DatCho DC-0001: Đã xác nhận → Đã nhận chỗ
   ▭ Màn hình VAO-1: Mời vào: Khu B, ô B-04
   ▲ Barrier VAO-1 mở
   ↳ ODo B-04: Trống → Đã gán

[08/12 13:40] UC09 bước 1–4    Xe tới cổng ra
   ↳ LuotGui LG-0001: Đang gửi → Chờ thanh toán
   Tính phí:
     Ô tô 2 giờ × 30.000 đ                                60.000 đ
     Trừ tiền cọc (QT6)                                  -18.000 đ
     Còn phải trả                                         42.000 đ
```

## Mô hình và mã liên hệ thế nào

| Mô hình trong spec | Trong mã | Kiểm tra tự động |
|---|---|---|
| Biểu đồ trạng thái §7 | Bảng chuyển trạng thái `internal/entity/<lớp>/trangthai.go`; nhãn trạng thái, sự kiện trùng spec | `test/conformance` đọc `spec.md` và so từng mũi tên; chỗ lệch phải khai báo kèm mã `MF-xx` |
| Biểu đồ lớp §6.1 | Mỗi lớp một gói trong `internal/entity` | Biểu đồ gói sinh từ `import`: [docs/generated/goi.md](docs/generated/goi.md) |
| Biểu đồ tuần tự §8 (Giao diện, Điều khiển, thực thể) | `internal/boundary`, `internal/control`, `internal/entity` | Quy tắc phụ thuộc BCE kiểm tra trên mã thật |
| Quy tắc QT, use case UC, yêu cầu PCN, nghiệm thu NT | Chú thích `// spec: QT13`, `// UC09 bước 6` và tên test | Bảng truy vết [docs/traceability.md](docs/traceability.md): mỗi yêu cầu phải có mã nhắc tới hoặc được khai báo ngoài phạm vi; mỗi NT trong phạm vi phải có test |
| Tiêu chí nghiệm thu §10 | `test/acceptance`: NT1–NT10 và các luồng ngoại lệ của UC01–UC12 | `go test ./...` |

Kết quả của việc chuyển mô hình thành mã:

- [docs/model-feedback.md](docs/model-feedback.md): 18 chỗ spec còn thiếu, mơ hồ hoặc mâu thuẫn (`MF-01`…`MF-18`), kèm đề xuất sửa cho spec v0.2. Ví dụ MF-17 chỉ lộ ra khi phân hệ đặt chỗ và phân hệ ra vào chạy chung.
- [docs/design-model.md](docs/design-model.md): mô hình thiết kế, gồm biểu đồ gói, biểu đồ lớp mức thiết kế, tuần tự UC01 và UC09 với tên lớp, phương thức thật, biểu đồ triển khai cho PCN3, thiết kế cho phần không cài đặt, và 18 quyết định thiết kế `TK-xx`.
- [docs/generated/trang-thai.md](docs/generated/trang-thai.md): biểu đồ trạng thái vẽ lại từ mã, để so trực quan với spec.

## Cấu trúc

| Thư mục | Vai trò |
|---|---|
| `internal/fsm` | Máy trạng thái tổng quát, đọc biểu đồ Mermaid, đối chiếu với spec |
| `internal/entity/*` | Thực thể theo biểu đồ lớp spec §6.1 (Entity trong mẫu BCE) |
| `internal/boundary` | Interface tới tác nhân ngoài: đồng hồ, thiết bị cổng, cổng thanh toán (Boundary) |
| `internal/boundary/sim` | Bản giả lập của các tác nhân ngoài, dùng cho test và demo |
| `internal/control` | Lớp điều khiển, mỗi lớp hiện thực một nhóm use case (Control) |
| `internal/repository` | Interface Repo, bản lưu trong bộ nhớ, khóa theo tên |
| `internal/dulieumau` | Bãi xe và bảng giá mẫu |
| `internal/model` | Danh sách mọi biểu đồ trạng thái, sinh tài liệu |
| `internal/truyvet` | Bảng truy vết yêu cầu → mã, test |
| `internal/kientruc` | Quy tắc phụ thuộc BCE, sinh biểu đồ gói |
| `internal/demo` | Kịch bản demo, in chuyển trạng thái qua lớp bọc Repo (TK-17) |
| `cmd/demo` | Chạy kịch bản demo |
| `cmd/modeltool` | Kiểm tra mã khớp mô hình, sinh tài liệu |
| `test/conformance` | Test mã khớp spec: biểu đồ trạng thái, truy vết, kiến trúc, tài liệu sinh còn mới |
| `test/acceptance` | Test nghiệm thu NT và các luồng use case, qua lớp điều khiển |

## Phạm vi

Theo [plan.md](plan.md) §2. UC06, UC07, UC13–UC15, PCN3, PCN6, PCN7 và NT11 chỉ được thiết kế (design-model.md mục 4, 5), không cài đặt; bảng truy vết ghi rõ điều này. Mọi giá trị chưa chốt ở spec §11 dùng giá trị tạm trong plan.md §13 và là cấu hình.

`go test -race` cần cgo (gcc). Test đồng thời NT1, NT10 vẫn chạy được không có `-race`; đã kiểm chứng NT1 thất bại khi bỏ khóa khu vực (TK-11).
