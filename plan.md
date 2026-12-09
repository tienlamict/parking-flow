# Kế hoạch triển khai: Hệ thống quản lý bãi đỗ xe thông minh (Golang)

| | |
|---|---|
| **Căn cứ** | `spec.md` phiên bản 0.1 (08/12/2026) |
| **Ngôn ngữ** | Go 1.24 (máy hiện có `go1.24.2 windows/amd64`) |
| **Định hướng** | Mô hình hóa là trọng tâm. Mã nguồn chỉ cài đặt các case chính, dùng để chứng minh mô hình đúng và thực thi được |
| **Trạng thái** | Bản nháp 2 để review, chưa viết mã |

## 0. Tóm tắt

Môn học là *Mô hình hóa và phân tích phần mềm*, nên mã nguồn không nhằm thành sản phẩm hoàn chỉnh. Mã nguồn có ba vai trò:

1. **Hiện thực hóa mô hình:** mỗi lớp, trạng thái, quy tắc và use case trong spec có vị trí rõ ràng trong mã, tra được hai chiều.
2. **Kiểm chứng mô hình:** máy trạng thái trong mã được test tự động so với biểu đồ trong `spec.md`. Tiêu chí nghiệm thu NT trở thành test chạy được.
3. **Phản hồi cho mô hình:** những chỗ spec thiếu hoặc mâu thuẫn, phát hiện được khi cài đặt, được ghi lại và đề xuất sửa thành spec v0.2.

So với bản nháp 1, kế hoạch đã bỏ PostgreSQL, xác thực, REST API đầy đủ, báo cáo và chế độ cổng mất mạng. Lý do: các phần này tốn công nhưng không thể hiện thêm gì về mô hình. Phần mô hình của chúng vẫn được giữ ở dạng tài liệu thiết kế (§9).

## 1. Những gì dự án sẽ thể hiện về mô hình hóa

| # | Năng lực mô hình hóa | Cách thể hiện trong dự án |
|---|---|---|
| 1 | Chuyển từ mô hình phân tích sang mô hình thiết kế | Bổ sung biểu đồ gói, biểu đồ lớp mức thiết kế, biểu đồ triển khai; giải thích từng quyết định thiết kế |
| 2 | Kiến trúc theo mẫu Boundary–Control–Entity (BCE) | Các biểu đồ tuần tự §8 đã dùng sẵn mẫu này ("Giao diện", "Điều khiển", thực thể). Mã chia gói đúng theo ba vai trò đó |
| 3 | Biểu đồ trạng thái thực thi được | Mỗi biểu đồ §7 thành một bảng chuyển trạng thái trong mã. Chuyển sai trạng thái bị từ chối |
| 4 | Nhất quán giữa mô hình và mã | Test đọc các khối `stateDiagram` trong `spec.md` và so với bảng chuyển trạng thái trong mã. Công cụ sinh ngược biểu đồ Mermaid từ mã |
| 5 | Truy vết yêu cầu | Chú thích `// spec: QT13` trong mã. Công cụ quét chú thích và sinh `docs/traceability.md` (QT, UC, NT → tệp, hàm, test) |
| 6 | Tiêu chí nghiệm thu thành đặc tả chạy được | Mỗi NT là một test viết theo dạng Cho trước / Khi / Thì |
| 7 | Ánh xạ khái niệm UML sang một ngôn ngữ không có kế thừa | Go không có kế thừa lớp. Lớp trừu tượng `NguoiDung`, `ThietBi` được hiện thực bằng interface và nhúng struct; tài liệu giải thích lựa chọn này |
| 8 | Phản hồi để cải tiến mô hình | `docs/model-feedback.md` ghi các lỗ hổng spec phát hiện khi cài đặt, kèm đề xuất sửa |

## 2. Phạm vi cài đặt

| Mức | Nội dung | Ghi chú |
|---|---|---|
| **Cài đặt đầy đủ** | 4 máy trạng thái §7 và trạng thái của `ThanhToan`; bộ tính phí (QT6, QT10, QT13, QT14, QT15, QT16); chính sách đặt chỗ (QT1, QT4, QT5); gia hạn vé tháng (QT9) | Phần lõi thể hiện mô hình |
| **Cài đặt luồng chính và ngoại lệ chính** | UC01 Đặt chỗ, UC03 Xử lý quá hạn, UC08 Xe vào, UC09 Xe ra, UC10 Thanh toán | Đây là 4 use case được đặc tả chi tiết ở §5 và có biểu đồ tuần tự ở §8 |
| **Cài đặt rút gọn** | UC02 Hủy đặt chỗ, UC04 và UC05 Vé tháng, UC11 Đếm chỗ trống, UC12 (chỉ: nhập biển số thủ công, vé QR không khớp, mất vé) | Mỗi use case chỉ làm luồng chính, đủ để chạy các NT liên quan |
| **Chỉ mô hình, không code** | UC06, UC07, UC13, UC14, UC15; phân quyền (PCN6); lưu ảnh 90 ngày (PCN7); cổng chạy khi mất mạng (PCN3, NT11) | Có mô tả thiết kế trong `docs/design-model.md` |

Tiêu chí nghiệm thu được test tự động: **NT1 đến NT10**. NT11 được thể hiện bằng biểu đồ triển khai và biểu đồ tuần tự đồng bộ dữ liệu.

## 3. Công nghệ

| Hạng mục | Lựa chọn | Lý do |
|---|---|---|
| Ngôn ngữ | Go 1.24, chỉ dùng thư viện chuẩn | Không phải cài thêm gì, ai trong nhóm cũng chạy được ngay |
| Lưu trữ | Repository trong bộ nhớ, sau một interface | Thể hiện được mẫu Repository. Có thể thay bằng CSDL sau mà không sửa domain |
| Đồng thời (NT1, PCN4) | Khóa `sync.Mutex` theo từng khu vực trong repository | Tài liệu thiết kế giải thích cách tương đương khi dùng CSDL (`SELECT ... FOR UPDATE`) |
| Thời gian | Interface `Clock`, có bản thật và bản giả | Test và demo được các mốc 10/15/30 phút, 1 giờ, 30 ngày mà không phải chờ |
| Thiết bị, cổng thanh toán | Bản giả lập sau interface `Barrier`, `PaymentGateway` | Đúng phạm vi spec §1.2 |
| Giao diện | CLI `cmd/demo` chạy các kịch bản | Dễ trình chiếu hơn REST API; in ra từng bước chuyển trạng thái |
| Biểu đồ | Mermaid (giống `spec.md`) | Xem được trực tiếp trên GitHub và VS Code |

Tiền lưu bằng `int64` (đồng). Thời gian dùng múi giờ `Asia/Ho_Chi_Minh`.

## 4. Kiến trúc BCE và cấu trúc thư mục

### 4.1. Ánh xạ từ biểu đồ tuần tự sang mã

| Thành phần trong §8 | Vai trò BCE | Hiện thực trong Go |
|---|---|---|
| Giao diện đặt chỗ | Boundary | Lệnh trong `cmd/demo` (sau này có thể là HTTP handler) |
| Camera, Cảm biến, Barrier, Cổng thanh toán | Boundary (tác nhân hệ thống) | Interface trong `boundary/`, bản giả lập trong `boundary/sim/` |
| Điều khiển đặt chỗ | Control | `control.DieuKhienDatCho` |
| Điều khiển ra vào | Control | `control.DieuKhienRaVao` |
| Thanh toán | Control | `control.DieuKhienThanhToan` |
| Quản lý ô đỗ | Control | `control.QuanLyODo` |
| Bộ định thời | Control (kích hoạt theo thời gian) | `control.BoDinhThoi` |
| `KhuVuc`, `DatCho`, `LuotGui`, `BangGia`... | Entity | Gói `entity/` |

### 4.2. Cấu trúc thư mục

```
parking-flow/
├── spec.md
├── plan.md
├── docs/
│   ├── design-model.md      # Biểu đồ gói, lớp mức thiết kế, triển khai; các quyết định thiết kế
│   ├── traceability.md      # Sinh tự động: QT/UC/NT → mã và test
│   ├── model-feedback.md    # Lỗ hổng spec phát hiện khi cài đặt, đề xuất v0.2
│   └── generated/           # Biểu đồ trạng thái sinh ngược từ mã
├── cmd/
│   ├── demo/                # CLI chạy kịch bản demo
│   └── modeltool/           # Sinh Mermaid từ mã, sinh bảng truy vết
├── internal/
│   ├── fsm/                 # Máy trạng thái tổng quát (dùng generics), đọc biểu đồ từ spec, đối chiếu
│   ├── model/               # Danh sách mọi biểu đồ trạng thái, sinh tài liệu
│   ├── entity/              # Thực thể theo biểu đồ lớp §6.1 + quy tắc nghiệp vụ
│   │   └── datcho/, vethang/, luotgui/, odo/, thanhtoan/, ...   # mỗi thực thể một gói con
│   ├── control/             # Một lớp điều khiển cho mỗi nhóm use case
│   ├── boundary/            # Interface Camera, CamBien, Barrier, PaymentGateway, Clock
│   │   └── sim/             # Bản giả lập
│   └── repository/          # Interface repository + bản trong bộ nhớ
└── test/
    ├── conformance/         # So mã với biểu đồ trong spec.md
    └── acceptance/          # NT1–NT10
```

Tên kiểu domain giữ tiếng Việt không dấu đúng như spec §6.1 (`LuotGui`, `DatCho`, `ODo`...), để giảng viên đối chiếu trực tiếp với biểu đồ lớp. Mã hạ tầng dùng tiếng Anh.

## 5. Mô hình lớp → mã

### 5.1. Ánh xạ lớp

| Lớp trong §6.1 | Hiện thực | Ghi chú thiết kế |
|---|---|---|
| `NguoiDung` (trừu tượng) → `TaiXe`, `NhanVien`, `QuanLy` | Struct `NguoiDung` được nhúng vào từng struct con, cộng trường `VaiTro` | Go không có kế thừa; dùng nhúng struct cho phần dữ liệu chung |
| `ThietBi` (trừu tượng) → `Camera`, `CamBien`, `Barrier` | Interface `ThietBi` (`Ma()`, `ViTri()`, `TinhTrang()`) + struct cụ thể | Hành vi khác nhau nên dùng interface |
| `KhuVuc`, `ODo` | Struct; `KhuVuc.demChoTrong()` thành phương thức | Quan hệ hợp thành (composition): `KhuVuc` sở hữu danh sách `ODo` |
| `LuotGui`, `DatCho`, `VeThang` | Struct, trạng thái được quản lý qua `fsm` | Các quan hệ kết hợp lưu bằng mã định danh, không giữ con trỏ trực tiếp |
| `BangGia`, `ChinhSachDatCho` | Struct + hàm tính thuần | Không phụ thuộc thời gian thực, dễ test |
| `ThanhToan` | Struct có đúng một trong ba trường tham chiếu | Ràng buộc §6.2 được kiểm tra trong hàm khởi tạo |
| `SuCo` | Struct | Chỉ các loại sự cố trong phạm vi §2 |

### 5.2. Ràng buộc §6.2 → nơi bảo đảm

| Ràng buộc | Nơi bảo đảm |
|---|---|
| `ThanhToan` thuộc đúng một đối tượng | Hàm khởi tạo `NewThanhToan` |
| Mỗi `PhuongTien` tối đa một `LuotGui` chưa hoàn tất | Repository `LuotGui` kiểm tra khi thêm |
| `PhuongTien` vãng lai có thể không có `TaiXe` | Trường `TaiXeID` cho phép rỗng |
| `LuotGui` xe máy không gắn `ODo` | Hàm khởi tạo `NewLuotGui` |
| Một `ODo` gắn tối đa một `LuotGui` đang diễn ra | Máy trạng thái ô đỗ: chỉ gán được khi ô "Trống" |

## 6. Mô hình trạng thái → mã

### 6.1. Máy trạng thái tổng quát

Gói `fsm` định nghĩa một bảng chuyển trạng thái dùng chung cho mọi thực thể:

```go
type Transition[S, E comparable] struct {
    From  S
    Event E
    To    S
    Guard string // điều kiện canh, lấy nguyên văn nhãn trên biểu đồ
}

type Machine[S, E comparable] struct {
    Name        string
    Initial     S
    Final       []S
    Transitions []Transition[S, E]
}

func (m Machine[S, E]) Fire(current S, ev E) (S, error)
func (m Machine[S, E]) Mermaid() string // sinh lại biểu đồ stateDiagram-v2
```

Mỗi thực thể khai báo bảng của mình, ví dụ `entity.MayTrangThaiDatCho`, chép đúng từ §7.1. Phương thức nghiệp vụ như `DatCho.XacNhan()` chỉ gọi `Fire`, không tự gán trạng thái.

### 6.2. Kiểm tra nhất quán với spec

- `test/conformance` đọc `spec.md`, lấy các khối `stateDiagram-v2` trong §7, phân tích dòng `A --> B : nhãn` và so với bảng trong mã. Test báo lỗi nếu có chuyển trạng thái chỉ có ở một bên.
- Những chỗ mã cố ý khác spec (do phát hiện lỗ hổng, xem §10) được khai báo trong một danh sách ngoại lệ có giải thích. Danh sách này cũng là nội dung của `docs/model-feedback.md`.
- `cmd/modeltool mermaid` sinh lại biểu đồ từ mã vào `docs/generated/`, để so sánh trực quan với spec.

## 7. Quy tắc nghiệp vụ → hàm

| Quy tắc | Hàm | NT kiểm tra |
|---|---|---|
| QT1, QT4 | `ChinhSachDatCho.KiemTraHopLe`, kiểm tra trùng giờ trong `DieuKhienDatCho` | — |
| QT2, QT3, PCN4 | `KhuVuc.DemChoDatTruocConLai(khungGio)`, gọi trong vùng khóa | NT1 |
| QT5 | `ChinhSachDatCho.TinhTienHoan` | NT3, NT4 |
| QT6 | `TinhPhi`: trừ cọc, tạo yêu cầu hoàn phần dư | — |
| QT9 | `VeThang.GiaHan` | NT5 |
| QT10 | `TinhPhi`: chỉ tính đoạn sau ngày hết hạn | NT7 |
| QT11, QT12 | `DieuKhienRaVao.XacDinhHinhThucGui` | — |
| QT13, QT14 | `BangGia.TinhTien`, lượt gửi lưu bảng giá lúc vào | NT6 |
| QT15 | `TinhPhi`: miễn phí trong 15 phút sau thanh toán | NT8 |
| QT16 | `TinhPhi`: cộng phụ thu mất vé | — |
| QT17 | `DieuKhienSuCo.MoBarrierThuCong` bắt buộc người, thời điểm, lý do | — |
| PCN5 | `DieuKhienThanhToan.XuLyThongBao` bỏ qua mã giao dịch đã ghi nhận | NT10 |

`TinhPhi` trả về kết quả kèm từng dòng diễn giải (phí gửi, phụ thu, trừ cọc, đã trả), để demo in ra được cách tính.

## 8. Use case → lớp điều khiển

Mỗi bước trong luồng chính ở §5 thành một lời gọi trong phương thức của lớp điều khiển, có chú thích số bước. Mỗi luồng thay thế hoặc ngoại lệ trong phạm vi có một test riêng.

| Use case | Phương thức | Luồng thay thế, ngoại lệ được cài đặt |
|---|---|---|
| UC01 | `DieuKhienDatCho.KiemTraKhaDung`, `TaoDatCho`, `XuLyKetQuaCoc` | 2a hết chỗ, 5a người khác lấy chỗ cuối, 6a thanh toán thất bại, 6b tiền về sau khi hết hạn |
| UC02 | `DieuKhienDatCho.Huy` | Hủy sớm, hủy muộn |
| UC03 | `BoDinhThoi.Chay(now)` | Chưa cọc quá 10 phút; quá giờ hẹn 30 phút |
| UC04, UC05 | `DieuKhienVeThang.DangKy`, `GiaHan` | Biển số đã có vé; vé bị khóa |
| UC08 | `DieuKhienRaVao.XeVao` | 1a không đọc được biển số, 2a vé tháng hết hạn, 2b đang có lượt gửi, 3a bãi đầy, 3b nhóm đặt trước đầy, 7a đỗ sai ô |
| UC09 | `DieuKhienRaVao.XeRa`, `XeDaQuaCong` | 3a vé không khớp, 3b mất vé, 4a đã trả trước, 4b vé tháng, 4c cọc lớn hơn phí, 6a barrier không mở |
| UC10 | `DieuKhienThanhToan.TaoGiaoDich`, `XuLyThongBao`, `ThuTienMat` | 2a tiền mặt (không cho tiền cọc), 4a thất bại, 4c thông báo trùng |
| UC11 | `QuanLyODo.DemChoTrong` | — |
| UC12 | `DieuKhienSuCo.NhapBienSo`, `XuLyMatVe`, `MoBarrierThuCong` | — |

## 9. Tài liệu mô hình thiết kế (`docs/design-model.md`)

Đây là phần bổ sung cho spec, chuyển từ mô hình phân tích sang mô hình thiết kế:

1. **Biểu đồ gói:** `boundary`, `control`, `entity`, `repository`, `fsm` và chiều phụ thuộc (entity không phụ thuộc gói nào khác).
2. **Biểu đồ lớp mức thiết kế:** thêm kiểu dữ liệu, phương thức, interface, lớp điều khiển; so sánh với biểu đồ phân tích §6.1 và giải thích chỗ thay đổi.
3. **Biểu đồ tuần tự mức thiết kế** cho UC01 và UC09: dùng đúng tên lớp và phương thức trong mã.
4. **Biểu đồ triển khai:** server trung tâm, máy tính tại cổng, thiết bị, cổng thanh toán. Thể hiện cách đạt PCN3: cổng giữ bản sao dữ liệu cục bộ và hàng đợi sự kiện, đồng bộ khi có mạng lại. Kèm biểu đồ tuần tự đồng bộ cho NT11.
5. **Các quyết định thiết kế:** mỗi quyết định ghi bối cảnh, lựa chọn, lý do. Ví dụ: chọn BCE; dùng interface thay kế thừa; khóa theo khu vực cho PCN4; lưu mã định danh thay con trỏ cho quan hệ kết hợp.
6. **Thiết kế cho các phần không code:** UC06, UC07, UC13–UC15, PCN6, PCN7, mỗi phần mô tả ngắn lớp điều khiển và thực thể liên quan.

## 10. Lỗ hổng spec đã thấy, dự kiến đưa vào `model-feedback.md`

Kế hoạch chọn một cách hiểu cho mỗi điểm (cột "Đề xuất"). Nhóm cần duyệt; khi cài đặt có thể phát hiện thêm.

| # | Lỗ hổng | Đề xuất |
|---|---|---|
| 1 | §7.3 Lượt gửi không có ChoThanhToan → SuCo (báo mất vé sau khi đã tính phí) | Bổ sung chuyển trạng thái |
| 2 | §7.3 không có kết thúc cho UC12 3a (không xác minh được chủ xe) | Lượt gửi ở lại "Sự cố", sự cố chuyển cho quản lý |
| 3 | §7.4 Ô "Đã gán" nhưng cảm biến không bao giờ báo có xe | Bộ định thời trả ô về "Trống" sau 15 phút và báo nhân viên |
| 4 | §7.4 Ô "Có xe" ở UC09 khi xe rời ô, nhưng lượt gửi chưa hoàn tất | Ô và lượt gửi có vòng đời độc lập; ghi rõ trong spec |
| 5 | §7.1 DatCho DaXacNhan → DaHuy gộp hai sự kiện khác nhau (khách hủy, bãi hết chỗ) với cách hoàn tiền khác nhau | Tách thành hai chuyển trạng thái riêng |
| 6 | QT13 chưa định nghĩa "ban ngày" và "qua đêm" cho xe máy, và gửi nhiều ngày | Trọn trong 06:00–18:00 cùng ngày là ban ngày; mỗi đêm đi qua tính một lượt qua đêm |
| 7 | QT8 với xe máy: khu xe máy không chia ô, nên không có "số chỗ dành cho vé tháng" | Thêm thuộc tính `sucChuaVeThang` cho `KhuVuc` |
| 8 | Khách đặt chỗ đến sớm: tính phí từ lúc vào hay từ giờ hẹn | Từ lúc xe vào thực tế |
| 9 | QT15: phí phát sinh sau 15 phút tính từ lúc nào | Từ thời điểm thanh toán gần nhất |
| 10 | Biểu đồ lớp thiếu lớp cho yêu cầu hoàn tiền (UC02, UC03, UC09 4c đều cần) | Thêm lớp `YeuCauHoanTien` |
| 11 | `ThanhToan` không có trạng thái "không rõ kết quả" cho UC10 4b | Thêm trạng thái "Chờ đối soát" |

## 11. Kiểm thử và demo

### 11.1. Tiêu chí nghiệm thu

| NT | Test | Mức |
|---|---|---|
| NT1 | `TestNT1_HaiNguoiCungDatChoCuoi` (nhiều goroutine, chạy với `-race`) | Control |
| NT2 | `TestNT2_DatChoChuaCocHetHan` | Control + Clock giả |
| NT3, NT4 | `TestNT3_HuySom_HoanCoc`, `TestNT4_HuyMuon_KhongHoan` | Entity |
| NT5 | `TestNT5_GiaHanSom` | Entity |
| NT6 | `TestNT6_OTo2Gio10Phut_Tinh3Gio` | Entity |
| NT7 | `TestNT7_VeThangHetHanKhiConTrongBai` | Entity |
| NT8 | `TestNT8_TraTruoc_RaTrong15Phut` | Control |
| NT9 | `TestNT9_VeQRKhongKhop_BarrierDong` | Control |
| NT10 | `TestNT10_ThongBaoTrung_GhiMotLan` | Control |
| NT11 | Không test; thể hiện bằng biểu đồ triển khai (§9) | — |

Ngoài ra: test bảng chuyển trạng thái cho từng máy trạng thái, và test nhất quán với spec (§6.2).

### 11.2. Kịch bản demo (`cmd/demo`)

Mỗi kịch bản chạy với đồng hồ giả, in ra từng bước theo luồng use case và từng lần chuyển trạng thái, ví dụ:

```
[08:00] UC01 bước 5  DatCho DC-001: [*] → Chờ đặt cọc
[08:03] UC10 bước 5  ThanhToan GD-001: Chờ xử lý → Thành công
[08:03] UC01 bước 7  DatCho DC-001: Chờ đặt cọc → Đã xác nhận
[10:05] UC08 bước 4  LuotGui LG-001: [*] → Đang gửi; ODo A-12: Trống → Đã gán
...
```

Kịch bản dự kiến: `dat-cho`, `vang-lai`, `ve-thang`, `het-han-giu-cho`, `su-co` (nhập biển số thủ công, mất vé, barrier kẹt), `dat-cho-dong-thoi`.

## 12. Các giai đoạn

Kích cỡ ước lượng: **S** (nhỏ), **M** (vừa).

| Giai đoạn | Nội dung | Kết quả | Cỡ |
|---|---|---|---|
| 0. Khung | `go mod init`, cấu trúc thư mục, `Makefile`, `Clock` | `go test ./...` chạy được | S |
| 1. Máy trạng thái | Gói `fsm`; 5 máy trạng thái; test nhất quán với `spec.md`; sinh Mermaid | Mọi biểu đồ §7 chạy được; danh sách lỗ hổng đầu tiên | M |
| 2. Thực thể và quy tắc | Thực thể theo §5; bộ tính phí; chính sách đặt chỗ; gia hạn vé tháng | NT3–NT7 đạt | M |
| 3. Đặt chỗ và thanh toán | Repository trong bộ nhớ; UC10 với cổng giả lập; UC01, UC02, UC03; UC04, UC05 rút gọn | NT1, NT2, NT10 đạt | M |
| 4. Ra vào và sự cố | UC08, UC09, UC11; UC12 rút gọn; thiết bị giả lập | NT8, NT9 đạt | M |
| 5. Demo và tài liệu | `cmd/demo`; `cmd/modeltool` sinh bảng truy vết; `design-model.md`; `model-feedback.md`; README | Trình chiếu được toàn bộ kịch bản; tài liệu đầy đủ | M |

Giai đoạn 1 làm trước vì nó cho kết quả mô hình hóa sớm nhất, kể cả khi các giai đoạn sau phải cắt bớt.

## 13. Giá trị tạm dùng cho "Vấn đề cần chốt" (spec §11)

Tất cả là cấu hình, đổi được mà không sửa mã.

| Vấn đề | Giá trị tạm |
|---|---|
| Tỷ lệ ô tô vãng lai / đặt trước / vé tháng | 60% / 20% / 20% |
| Giá ô tô | 30.000 đ/giờ |
| Giá xe máy | 5.000 đ/lượt ban ngày, 10.000 đ/lượt qua đêm |
| Vé tháng | Ô tô 1.500.000 đ, xe máy 120.000 đ |
| Phụ thu mất vé | Ô tô 200.000 đ, xe máy 50.000 đ |
| Tỷ lệ cọc | 30% phí dự kiến |
| Hạn thanh toán vé tháng mới | 24 giờ |
| Thời gian chờ xe vào ô đã gán (MF-03) | 15 phút |
| Các mốc thời gian còn lại | Giữ như spec |
