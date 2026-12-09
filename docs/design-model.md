# Mô hình thiết kế

Tài liệu này nối mô hình phân tích trong `spec.md` với mã nguồn. Bản hiện tại ghi các quyết định thiết kế đã áp dụng ở giai đoạn 1–2. Biểu đồ gói, biểu đồ lớp mức thiết kế và biểu đồ triển khai sẽ được bổ sung ở giai đoạn 5.

## Quyết định thiết kế

Mỗi quyết định có mã `TK-xx`; mã nguồn trích dẫn các mã này trong chú thích.

### TK-01. Kiến trúc Boundary–Control–Entity

**Bối cảnh.** Các biểu đồ tuần tự §8 đã dùng ba loại thành phần: giao diện và thiết bị (Boundary), "Điều khiển đặt chỗ", "Điều khiển ra vào" (Control), và các lớp trong §6.1 (Entity).

**Quyết định.** Chia mã theo đúng ba vai trò: `internal/boundary`, `internal/control` (giai đoạn 3–4), `internal/entity`. Entity không phụ thuộc gói nào khác ngoài `fsm`; Control điều phối Entity; Boundary chỉ chuyển dữ liệu vào ra.

**Lý do.** Giữ được ánh xạ một–một từ biểu đồ tuần tự sang mã, và quy tắc nghiệp vụ test được mà không cần thiết bị hay cổng thanh toán.

### TK-02. Mỗi lớp thực thể một gói

**Quyết định.** `entity/datcho`, `entity/luotgui`, `entity/vethang`… mỗi gói chứa một lớp của §6.1 cùng biểu đồ trạng thái và quy tắc của nó.

**Lý do.** Nhiều thực thể dùng chung tên trạng thái ("Hết hạn", "Chờ thanh toán"). Tách gói cho tên ngắn mà không trùng (`datcho.HetHan`, `vethang.HetHan`), và gói nào đọc lên cũng thấy ngay lớp nào trong biểu đồ.

### TK-03. Hiện thực quan hệ kế thừa trong Go

**Bối cảnh.** §6.1 có hai lớp trừu tượng: `NguoiDung` và `ThietBi`. Go không có kế thừa lớp.

**Quyết định.**

| Lớp trừu tượng | Cách hiện thực | Lý do |
|---|---|---|
| `NguoiDung` → `TaiXe`, `NhanVien`, `QuanLy` | Nhúng struct `NguoiDung` + interface `LaNguoiDung` | Các lớp con chỉ khác nhau về vai trò, dùng chung dữ liệu |
| `ThietBi` → `Camera`, `CamBien`, `Barrier` | Interface `ThietBi` + struct dữ liệu chung được nhúng | Các thiết bị khác nhau về hành vi và thuộc tính riêng |

Tính "trừu tượng" (không tạo được đối tượng lớp cha) được bảo đảm bằng cách chỉ cung cấp hàm tạo cho lớp con.

### TK-04. Quan hệ kết hợp lưu bằng mã, quan hệ hợp thành dùng con trỏ

**Quyết định.**

- Hợp thành (`BaiDo *-- KhuVuc *-- ODo`): con trỏ, vì đối tượng con không tồn tại ngoài đối tượng cha.
- Kết hợp (ví dụ `LuotGui -- KhuVuc`, `LuotGui -- DatCho`, `ThanhToan -- LuotGui`): chỉ lưu mã đối tượng kia.

**Lý do.** Các đối tượng kết hợp có vòng đời độc lập và được lưu, khóa riêng. Lưu mã tránh vòng tham chiếu, và giống cách lưu khóa ngoại khi chuyển sang CSDL.

### TK-05. Trạng thái chỉ đổi qua máy trạng thái

**Quyết định.** Mỗi thực thể có trạng thái giữ trường `TrangThai`. Mọi phương thức nghiệp vụ đổi trạng thái bằng `MayTrangThai.Fire(...)`, không gán trực tiếp. Giá trị của trạng thái và sự kiện là nhãn trên biểu đồ.

**Lý do.** Mã không thể đi một đường mà biểu đồ không có. Vì nhãn trùng với spec, test có thể đọc `spec.md` để đối chiếu (xem `test/conformance`).

### TK-06. Tiền và thời gian

**Quyết định.** Tiền là `chung.VND` (số nguyên đồng). Thời gian dùng múi giờ cố định UTC+7.

**Lý do.** Tránh sai số số thực khi tính tiền. Việt Nam không có giờ mùa hè, và múi giờ cố định không phụ thuộc dữ liệu tzdata (trên Windows không có sẵn).

### TK-07. Mở rộng thuộc tính của BangGia

**Bối cảnh.** §6.1 chỉ có `loaiXe`, `hieuLucTu`, `hieuLucDen`, `donGia`. Một đơn giá không đủ cho QT13 (xe máy phân biệt ban ngày, qua đêm), QT16 (phụ thu mất vé) và giá vé tháng.

**Quyết định.** Thêm `donGiaQuaDem`, `gioBatDauNgay`, `gioKetThucNgay`, `phuThuMatVe`, `giaVeThang`. Mỗi bảng giá vẫn thuộc một loại xe và một khoảng hiệu lực, nên QT14 (áp dụng bảng giá lúc xe vào) chọn được đủ mọi mức giá cho cả lượt gửi.

### TK-08. Tính phí là hàm thuần có diễn giải

**Quyết định.** `LuotGui.TinhPhi(DauVaoTinhPhi) KetQuaPhi` không đổi trạng thái và không truy cập dữ liệu. Lớp điều khiển thu thập các giá trị cần (bảng giá, ngày hết hạn vé tháng, tiền cọc, các khoản đã trả), như biểu đồ tuần tự §8.3. Kết quả có từng dòng diễn giải.

**Lý do.** Mọi quy tắc tính tiền (QT6, QT10, QT13–QT16) test được bằng dữ liệu thuần. Dòng diễn giải dùng cho màn hình thanh toán và demo.

### TK-09. Sự kiện thời gian được kiểm tra ngay khi dùng

**Bối cảnh.** Biểu đồ trạng thái có các sự kiện thời gian ("Quá 10 phút chưa cọc", "Đến ngày hết hạn") do Bộ định thời kích hoạt. Bộ định thời chạy theo chu kỳ, nên luôn có độ trễ.

**Quyết định.** Thực thể tự kiểm tra điều kiện thời gian ở những chỗ kết quả phụ thuộc vào nó, không chờ Bộ định thời:

- `DatCho.DangGiuCho(now)`: đặt chỗ chưa cọc thôi giữ chỗ ngay khi quá 10 phút.
- `DatCho.XacNhan(now)`: tiền cọc về sau 10 phút thì chuyển sang "Hết hạn" và báo để hoàn tiền (UC01 6b).
- `VeThang.GiaHan(now)`: vé đã quá ngày hết hạn được coi là gia hạn muộn (QT9).
- `VeThang.ConHieuLuc(now)`: so trực tiếp với ngày hết hạn.

Bộ định thời chỉ còn nhiệm vụ đưa trạng thái lưu trữ về đúng (để báo cáo, hiển thị). Xem MF-13.

### TK-10. Thiết bị: bản ghi ở Entity, điều khiển ở Boundary

**Quyết định.** `entity/thietbi` chỉ lưu thông tin thiết bị (mã, vị trí, tình trạng). Lệnh mở barrier, nhận sự kiện camera và cảm biến là interface ở `boundary`, có bản giả lập ở `boundary/sim`: `boundary.ThietBiCong` (barrier, màn hình, máy in vé) và `sim.ThietBiCongGia`. Sự kiện camera, cảm biến đi vào hệ thống bằng lời gọi tới lớp điều khiển (`RaVao.XeVao`, `ODo.CamBienBao`).

**Lý do.** Phương thức `mo()` của `Barrier` trong §6.1 là hành động lên thiết bị thật, không phải thay đổi dữ liệu. Đặt nó ở Boundary cho phép thay bản giả lập bằng thiết bị thật mà không sửa Entity hay Control.

### TK-11. Khóa theo đối tượng làm trần sức chứa

**Bối cảnh.** PCN4: số đặt chỗ không bao giờ vượt số chỗ đặt trước, kể cả khi nhiều người đặt cùng lúc (NT1). QT8 tương tự với vé tháng. Mẫu sai thường gặp là "đếm rồi ghi" không có khóa: hai yêu cầu cùng đếm thấy còn một chỗ và cùng ghi.

**Quyết định.** Lớp điều khiển giữ khóa của đối tượng làm trần trong suốt bước "kiểm tra lại, đếm, ghi":

| Quy tắc | Khóa | Trần |
|---|---|---|
| QT2, PCN4 (đặt chỗ) | `khuvuc:<mã>` | Số ô nhóm đặt trước của khu |
| QT8 (vé tháng) | `vethang:<loại xe>` | Tổng chỗ vé tháng của loại xe |
| PCN5 (thông báo thanh toán) | `giaodich:<mã>` | Một giao dịch chỉ ghi nhận một lần |

Bản trong bộ nhớ dùng `repository.KhoaTheoTen`. Khi chuyển sang CSDL, mỗi khóa tương ứng `SELECT ... FOR UPDATE` trên dòng khu vực, dòng cấu hình vé tháng hoặc dòng giao dịch.

Không giữ hai khóa khu vực cùng lúc (gợi ý khu khác ở UC01 2a được tính sau khi nhả khóa), và không gọi cổng thanh toán khi đang giữ khóa khu vực, để tránh khóa chết.

**Kiểm chứng.** Bỏ khóa khu vực trong `TaoDatCho` thì NT1 thất bại: cả 20 người cùng đặt được chỗ cuối cùng.

### TK-12. Thanh toán không phụ thuộc phân hệ sở hữu khoản phải trả

**Bối cảnh.** UC01, UC04, UC05 `<<include>>` UC10, và UC10 `<<extend>>` UC09. Nếu `DieuKhienThanhToan` gọi trực tiếp `DieuKhienDatCho`, `DieuKhienVeThang`… thì phân hệ Thanh toán phụ thuộc mọi phân hệ khác.

**Quyết định.** Các phân hệ tạo `KhoanPhaiTra` (loại, mã đối tượng, số tiền) rồi gọi UC10. Mỗi phân hệ đăng ký một hàm gọi lại theo loại khoản (`DangKyXuLy`). Khi giao dịch thành công, Thanh toán gọi hàm đã đăng ký, không cần biết đó là đặt chỗ hay vé tháng.

Hàm gọi lại tự xử lý trường hợp không nhận được tiền (đặt chỗ đã hết hạn, vé quá hạn thanh toán, đã được trả bởi giao dịch khác) bằng cách yêu cầu hoàn tiền, thay vì báo lỗi ngược về Thanh toán.

### TK-13. Repository trả về bản sao

**Quyết định.** `Repo.Lay` trả về bản sao giá trị; thay đổi chỉ có hiệu lực khi gọi `Repo.Luu`.

**Lý do.** Giống đọc, ghi một dòng CSDL. Nếu repository trả về con trỏ dùng chung, quên gọi `Luu` vẫn "chạy đúng" với bộ nhớ nhưng sai khi chuyển sang CSDL; trả về bản sao làm lỗi này lộ ra ngay trong test.

### TK-14. Xe đang ở cổng nào

**Bối cảnh.** Ở cổng ra, luồng UC09 bị ngắt nhiều lần: chờ quét vé, chờ thanh toán (UC10 chạy bất đồng bộ qua cổng thanh toán), chờ nhân viên (UC12). Khi tiền về hoặc nhân viên xử lý xong, hệ thống phải mở đúng barrier. `LuotGui` không có thông tin cổng, và §6.1 không có lớp nào cho "phiên tại cổng".

**Quyết định.** `DieuKhienRaVao` giữ bảng `xeTaiCong` (mã cổng → mã lượt gửi), ghi khi camera cổng ra nhận ra xe, xóa khi xe qua cổng. Đây là trạng thái tạm của lớp điều khiển, không phải dữ liệu nghiệp vụ, nên không thêm vào mô hình lớp. Hàm gọi lại khi trả phí gửi (TK-12) tra bảng này: xe đang ở cổng thì mở barrier, xe còn trong bãi (trả trước, UC09 4a) thì chỉ ghi nhận.

### TK-15. Sự cố là thực thể có vòng đời

**Quyết định.** Mọi nhánh "(UC12)" trong UC08, UC09 tạo một `SuCo` có loại, cổng, lượt gửi, ô liên quan, rồi dừng luồng với `*control.LoiSuCo` (`errors.Is(err, control.ErrCanNhanVien)`). Barrier giữ đóng. `DieuKhienSuCo` có một thao tác cho mỗi cách xử lý ở UC12 bước 3; mỗi thao tác ghi người xử lý, kết quả, rồi gọi lại `DieuKhienRaVao` để đưa xe về đúng bước đang dở (UC12 bước 4):

| Sự cố | Thao tác nhân viên | Xe quay lại |
|---|---|---|
| Không đọc được biển số (UC08 1a, UC09 1a) | `NhapBienSo` | UC08 bước 2 hoặc UC09 bước 2 |
| Không tìm thấy lượt gửi (UC09 2a) | `GanLuotGui` | UC09 bước 4 |
| Vé không khớp, mất vé (UC09 3a, 3b) | `XacMinhChuXe` | UC09 bước 5 hoặc 6; không hợp lệ thì chuyển quản lý (MF-02) |
| Barrier lỗi (UC08 6a, UC09 6a) | `MoBarrierThuCong`, ghi nhật ký QT17 | UC09 bước 7, không thu thêm |
| Xe đỗ sai ô (UC08 7a) | `XacNhanDoSaiO` | MF-18 |

**Lý do.** UC12 `<<extend>>` UC08 và UC09. Tách sự cố thành thực thể giữ cho `DieuKhienRaVao` chỉ chứa luồng chính và các nhánh tự động; các điểm mở rộng là chỗ tạo `SuCo`, giống điểm mở rộng trong biểu đồ use case.

### TK-16. Tiền thực nhận và hoàn tiền không lặp

**Bối cảnh.** UC09 4c hoàn phần cọc dư khi xe ra. Camera có thể gửi sự kiện xe ra hai lần, nhân viên có thể tính phí lại sau sự cố. Nếu mỗi lần tính phí đều hoàn phần dư, khách được hoàn nhiều lần.

**Quyết định.** Tiền cọc và tiền đã trả đưa vào tính phí là số thực nhận: tổng giao dịch thành công trừ các yêu cầu hoàn tiền đã tạo (`DieuKhienThanhToan.TienThucNhan`). Sau lần hoàn đầu, cọc thực nhận đúng bằng phí nên lần tính sau không còn phần dư. Việc tính phí và tạo yêu cầu hoàn chạy trong khóa `luotgui:<mã>`, nên hai lần tính đồng thời cũng không hoàn hai lần. Test: `TestUC09_4c_HoanCocDu`.

Thứ tự khóa của phân hệ ra vào: `bienso:<bs>` → `luotgui:<mã>` → `khuvuc:<mã>`. Không gọi cổng thanh toán khi đang giữ khóa khu vực (TK-11).

