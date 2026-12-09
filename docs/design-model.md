# Mô hình thiết kế

Tài liệu này nối mô hình phân tích trong `spec.md` với mã nguồn. Phần 1–5 là các biểu đồ mức thiết kế; phần 6 ghi các quyết định thiết kế `TK-xx`, được mã nguồn trích dẫn trong chú thích.

Ba tài liệu được sinh từ mã và luôn khớp với mã (test thất bại nếu chúng cũ):

| Tài liệu | Nội dung |
|---|---|
| [generated/trang-thai.md](generated/trang-thai.md) | Biểu đồ trạng thái vẽ lại từ bảng chuyển trạng thái trong mã, kèm các chỗ lệch spec |
| [generated/goi.md](generated/goi.md) | Biểu đồ gói vẽ từ câu lệnh `import`, kèm quy tắc phụ thuộc BCE |
| [traceability.md](traceability.md) | Bảng truy vết QT, UC, PCN, NT → mã và test |

## 1. Biểu đồ gói

Biểu đồ gói đầy đủ được sinh từ mã ở [generated/goi.md](generated/goi.md). Dạng rút gọn theo vai trò BCE:

```mermaid
flowchart TD
    subgraph B["Boundary"]
        boundary["boundary<br>Clock, CongThanhToan, ThietBiCong"]
        sim["boundary/sim<br>FakeClock, CongThanhToanGia, ThietBiCongGia"]
    end
    subgraph C["Control"]
        control["control<br>DieuKhienDatCho, DieuKhienVeThang, DieuKhienRaVao,<br>DieuKhienThanhToan, DieuKhienSuCo, QuanLyODo, BoDinhThoi"]
    end
    subgraph E["Entity"]
        entity["entity/*<br>một gói cho mỗi lớp §6.1"]
        fsm["fsm<br>máy trạng thái tổng quát"]
    end
    repository["repository<br>Repo, KhoaTheoTen"]
    cmd["cmd/demo, cmd/modeltool"]

    cmd --> control
    cmd --> sim
    sim --> boundary
    control --> boundary
    control --> repository
    control --> entity
    repository --> entity
    boundary --> entity
    entity --> fsm
```

Chiều phụ thuộc luôn hướng vào Entity. Control chỉ biết interface Boundary, không biết bản giả lập; nhờ vậy test, demo và (sau này) thiết bị thật dùng chung một lớp điều khiển. `test/conformance/TestKienTrucBCE` kiểm tra các quy tắc này trên mã thật.

## 2. Biểu đồ lớp mức thiết kế

### 2.1. Entity

So với biểu đồ phân tích §6.1: thuộc tính có kiểu, quan hệ kết hợp thành trường mã (TK-04), và thêm các lớp phát hiện khi cài đặt (tô đậm trong bảng 2.3).

```mermaid
classDiagram
    direction LR
    class BaiDo {
        +Ten string
        +KhuVuc []KhuVuc
        +TimKhuVuc(ma) KhuVuc
    }
    class KhuVuc {
        +Ma string
        +LoaiXe LoaiXe
        +SucChua int
        +SucChuaVeThang int
        +SoChoTheoNhom(NhomO) int
        +DemChoTrong(NhomO) int
        +TimOTrong(NhomO) ODo
        +NhanXeMay(NhomO) / TraXeMay(NhomO)
    }
    class ODo {
        +Ma string
        +NhomO NhomO
        +TrangThai
        +GanLuc, CapNhatLuc time.Time
        +Gan(now)
        +CapNhatTrangThai(SuKien)
        +ChoXeQuaLau(now, toiDa) bool
    }
    class LuotGui {
        +Ma, BienSo, MaVeQR string
        +HinhThuc HinhThuc
        +ThoiDiemVao, ThoiDiemRa time.Time
        +KhuVucMa, ODoMa, DatChoMa, VeThangMa, BangGiaMa string
        +NhomO NhomO
        +MatVe bool
        +TrangThai
        +TinhPhi(DauVaoTinhPhi) KetQuaPhi
        +GhiNhanPhi(KetQuaPhi)
        +GhiNhanThanhToan()
        +BaoMatVe() / BaoVeKhongKhop() / BaoBarrierKhongMo()
        +KetThucSuCo(KetQuaPhi)
        +HoanTat(now)
    }
    class DauVaoTinhPhi {
        <<value>>
        +ThoiDiem time.Time
        +BangGia BangGia
        +VeThangHetHan time.Time
        +TienCoc, DaTra VND
        +ThanhToanGanNhat time.Time
    }
    class KetQuaPhi {
        <<value>>
        +PhiGui, PhuThu, TruCoc, DaTra VND
        +ConPhaiTra, HoanLai VND
        +DienGiai DongPhi[]
    }
    class DatCho {
        +Ma, BienSo, KhuVucMa string
        +GioDen, GioDiDuKien, HetHanGiu time.Time
        +PhiDuKien, TienCoc VND
        +TrangThai
        +DangGiuCho(now) bool
        +XacNhan(now) / Huy(now, cs) / HuyDoHetCho()
        +NhanCho() / DanhDauKhongDen(now, cs)
    }
    class ChinhSachDatCho {
        <<value>>
        +ThoiGianGiu, HanHuy, GiuChoSauGioHen
        +DatTruocToiThieu, DatTruocToiDa
        +TyLeCocPhanTram
        +KiemTraHopLe(...) error
        +TinhTienCoc(VND) VND
        +TinhTienHoan(coc, now, gioDen) VND
    }
    class VeThang {
        +Ma, BienSo string
        +NgayBatDau, NgayHetHan, HanThanhToan time.Time
        +TrangThai
        +KichHoat(now) / GiaHan(now)
        +Khoa(lyDo) / MoKhoa(now)
        +ConHieuLuc(t) bool
        +DangChiemSuat(now) bool
    }
    class BangGia {
        <<value>>
        +Ma string
        +LoaiXe LoaiXe
        +HieuLucTu, HieuLucDen time.Time
        +DonGia, DonGiaQuaDem, PhuThuMatVe, GiaVeThang VND
        +TinhTien(tu, den) VND
    }
    class ThanhToan {
        +MaGiaoDich string
        +Loai, PhuongThuc
        +SoTien VND
        +LuotGuiMa / DatChoMa / VeThangMa
        +TrangThai
        +GhiNhan(SuKien, now)
    }
    class YeuCauHoanTien {
        +Ma, MaGiaoDichGoc string
        +SoTien VND
        +TrangThai
        +GhiNhanKetQua(err)
    }
    class SuCo {
        +Ma string
        +Loai, Chieu
        +MaCong, BienSo, LuotGuiMa, ODoMa string
        +TrangThai
        +NguoiXuLy, KetQua string
        +XuLyXong(nv, kq, now)
        +ChuyenChoQuanLy(nv, lyDo, now)
    }
    class NhatKyMoBarrier {
        +MaCong, NguoiThucHien, LyDo string
        +ThoiDiem time.Time
        +BangTay bool
    }

    BaiDo "1" *-- "1..*" KhuVuc
    KhuVuc "1" *-- "0..*" ODo
    LuotGui ..> DauVaoTinhPhi : dùng
    LuotGui ..> KetQuaPhi : tạo
    DauVaoTinhPhi --> BangGia
    DatCho ..> ChinhSachDatCho : áp dụng
    LuotGui ..> ODo : ODoMa
    LuotGui ..> DatCho : DatChoMa
    LuotGui ..> VeThang : VeThangMa
    ThanhToan ..> LuotGui : một trong ba mã
    YeuCauHoanTien ..> ThanhToan : MaGiaoDichGoc
    SuCo ..> LuotGui : LuotGuiMa
    NhatKyMoBarrier ..> SuCo : SuCoMa
```

Mũi tên nét đứt có nhãn là trường mã thay cho quan hệ kết hợp (TK-04). Các lớp có trạng thái đều đổi trạng thái qua `MayTrangThai` của gói (TK-05).

### 2.2. Control và Boundary

```mermaid
classDiagram
    direction LR
    class HeThong {
        +DatCho, VeThang, RaVao, ThanhToan, SuCo, ODo, BoDinhThoi
        +NewHeThong(kho, clock, cong, thietBi, cs)
    }
    class DieuKhienDatCho {
        +KiemTraKhaDung(YeuCauDatCho) BaoGia
        +TaoDatCho(ctx, yc) DatCho
        +HuyDatCho(ctx, ma)
        +NhanCho(ma) / HuyDoHetCho(ctx, ma)
        +XuLyQuaHan()
        -khiDaCoc(ctx, ThanhToan)
    }
    class DieuKhienVeThang {
        +DangKy(ctx, bienSo, loai, pt)
        +GiaHan(ctx, ma, pt)
        +XuLyQuaHan()
        -khiDaTra(ctx, ThanhToan)
    }
    class DieuKhienRaVao {
        +XeVao(ctx, SuKienCamera) KetQuaVao
        +XeRa(ctx, SuKienCamera) KetQuaRa
        +QuetVeQR(ctx, cong, ve) / BaoMatVe(ctx, cong)
        +XemPhi(bienSo) / TraTruoc(ctx, bienSo)
        +ThanhToan(ctx, maLG, pt)
        +XeDaQuaCong(ctx, cong)
        -xeTaiCong map
        -khiDaTraPhiGui(ctx, ThanhToan)
    }
    class DieuKhienThanhToan {
        +DangKyXuLy(Loai, XuLyThanhToanThanhCong)
        +TaoGiaoDichTrucTuyen(ctx, KhoanPhaiTra)
        +XuLyThongBao(ctx, ThongBaoGiaoDich)
        +ThuTienMat(ctx, KhoanPhaiTra)
        +DoiSoat(ctx) / YeuCauHoanTien(...)
        +TienThucNhan(Loai, ma) VND
    }
    class DieuKhienSuCo {
        +DanhSachChoXuLy()
        +NhapBienSo / GanLuotGui / XacMinhChuXe
        +MoBarrierThuCong / XacNhanDoSaiO
        +QuanLyXuLyXong
    }
    class QuanLyODo {
        +CamBienBao(ctx, maO, coXe)
        +DemChoTrong() ChoTrong[]
        +XuLyOChoQuaLau()
    }
    class BoDinhThoi {
        +Chay(ctx) KetQuaChay
    }
    class Clock {
        <<interface>>
        +Now() time.Time
    }
    class CongThanhToan {
        <<interface>>
        +TaoGiaoDich / TruyVan / HoanTien
    }
    class ThietBiCong {
        <<interface>>
        +MoBarrier(ctx, cong) error
        +HienThi(cong, s)
        +InVeQR(cong, ve)
    }
    class Repo~T~ {
        <<interface>>
        +Them / Lay / Luu / Loc
    }

    HeThong *-- DieuKhienDatCho
    HeThong *-- DieuKhienVeThang
    HeThong *-- DieuKhienRaVao
    HeThong *-- DieuKhienThanhToan
    HeThong *-- DieuKhienSuCo
    HeThong *-- QuanLyODo
    HeThong *-- BoDinhThoi
    DieuKhienDatCho --> DieuKhienThanhToan : UC01 include UC10
    DieuKhienVeThang --> DieuKhienThanhToan : UC04, UC05 include UC10
    DieuKhienRaVao --> DieuKhienThanhToan : UC10 extend UC09
    DieuKhienRaVao --> DieuKhienSuCo : UC12 extend UC08, UC09
    DieuKhienRaVao --> DieuKhienDatCho
    DieuKhienRaVao --> QuanLyODo
    DieuKhienSuCo --> DieuKhienRaVao : đưa xe về luồng đang dở
    DieuKhienThanhToan ..> DieuKhienDatCho : gọi lại theo Loai (TK-12)
    DieuKhienThanhToan --> CongThanhToan
    DieuKhienRaVao --> ThietBiCong
    DieuKhienSuCo --> ThietBiCong
    BoDinhThoi --> DieuKhienDatCho
    BoDinhThoi --> DieuKhienVeThang
    BoDinhThoi --> DieuKhienThanhToan
    BoDinhThoi --> QuanLyODo
```

Quan hệ `<<include>>`, `<<extend>>` trong spec §4.2 hiện ra thành chiều gọi giữa các lớp điều khiển. Riêng UC10 không gọi ngược lên use case gốc: phân hệ gốc đăng ký hàm gọi lại (TK-12), nên mũi tên từ Thanh toán là nét đứt.

### 2.3. Thay đổi so với biểu đồ phân tích §6.1

| Thay đổi | Lý do |
|---|---|
| **Thêm `YeuCauHoanTien`** có vòng đời Chờ hoàn → Đã hoàn | UC02, UC03, UC08 3b, UC09 4c đều hoàn tiền và có thể thất bại; MF-10 |
| **Thêm `NhatKyMoBarrier`** | QT17, PCN8 cần bản ghi riêng, không gắn được vào `SuCo` (mở thủ công có thể không có sự cố) |
| **Thêm `DauVaoTinhPhi`, `KetQuaPhi`** (kiểu giá trị) | `tinhPhi()` trở thành hàm thuần, có diễn giải từng dòng (TK-08) |
| `SuCo` thêm `trangThai`, `chieu`, `maCong`, `nguoiXuLy` | UC12 hậu điều kiện và 3a cần vòng đời riêng (MF-02, TK-15) |
| `ThanhToan` có máy trạng thái, thêm "Chờ đối soát" | UC10 4b (MF-11) |
| `BangGia` thêm đơn giá qua đêm, khung giờ ngày, phụ thu mất vé, giá vé tháng | QT13, QT16, UC04 (TK-07) |
| `ChinhSachDatCho` thêm thời gian giữ sau giờ hẹn, khoảng đặt trước | QT1, QT12 là cấu hình, không phải hằng số |
| `KhuVuc` thêm `sucChuaVeThang`; `demChoTrong()` nhận nhóm ô | MF-07; UC11 hiển thị theo nhóm |
| `ODo` thêm `ganLuc`, `capNhatLuc` | MF-03 (hết thời gian chờ), UC11 ngoại lệ (thời điểm cập nhật cuối) |
| `LuotGui` thêm `nhomO`, `matVe`, `bangGiaMa` | Trả đúng nhóm chỗ xe máy; QT16; QT14 |
| `DatCho` thêm `hetHanGiu`, `phiDuKien` | QT2 kiểm tra theo thời gian (TK-09); UC01 bước 3 |
| `VeThang` thêm `hanThanhToan`, `lyDoKhoa`, trạng thái "Đã hủy" | MF-12; UC07 bắt buộc lý do |
| `Barrier.mo()` chuyển thành `ThietBiCong.MoBarrier` ở Boundary | Đó là lệnh tới thiết bị, không phải thay đổi dữ liệu (TK-10) |
| `PhuongTien` không tham gia các luồng đã cài đặt; biển số lưu trực tiếp ở `LuotGui`, `DatCho`, `VeThang` | Biển số là khóa tự nhiên; camera chỉ gửi biển số. Lớp vẫn có ở `entity/phuongtien` cho phần đăng ký phương tiện (tiền điều kiện) |
| Quan hệ kết hợp thành trường mã | TK-04 |

## 3. Biểu đồ tuần tự mức thiết kế

Dùng đúng tên lớp và phương thức trong mã. So với §8, thêm khóa (TK-11), repository (TK-13) và hàm gọi lại của thanh toán (TK-12).

### 3.1. UC01: Đặt chỗ trước

```mermaid
sequenceDiagram
    actor TX as Tài xế
    participant DC as DieuKhienDatCho
    participant K as KhoaTheoTen
    participant R as Repo[DatCho]
    participant E as datcho.DatCho
    participant TT as DieuKhienThanhToan
    participant CTT as CongThanhToan

    TX->>DC: KiemTraKhaDung(yc)
    DC->>K: Khoa("khuvuc:B")
    DC->>DC: kiemTra(): ChinhSachDatCho.KiemTraHopLe (QT1)
    DC->>R: Loc(cùng biển số) → TrungGio (QT4)
    DC->>R: Loc(cùng khu) → SoChoCanDongThoi (QT2, QT3, MF-14)
    DC->>K: mở khóa
    DC-->>TX: BaoGia{PhiDuKien, TienCoc, ChoConLai}
    TX->>DC: TaoDatCho(ctx, yc)
    DC->>K: Khoa("khuvuc:B")
    DC->>DC: kiemTra() lần nữa (UC01 5a)
    DC->>E: datcho.Tao(...) → Chờ đặt cọc
    DC->>R: Them(dc)
    DC->>K: mở khóa
    DC->>TT: TaoGiaoDichTrucTuyen(KhoanPhaiTra{Tiền cọc})
    TT->>CTT: TaoGiaoDich(mã, số tiền)
    CTT-->>TX: trang thanh toán
    CTT->>TT: XuLyThongBao(thành công)
    TT->>TT: ThanhToan.GhiNhan → Thành công
    TT->>DC: khiDaCoc(gd) (hàm đã đăng ký)
    DC->>K: Khoa("khuvuc:B")
    DC->>E: XacNhan(now)
    alt còn trong thời gian giữ
        E-->>DC: Đã xác nhận
    else quá 10 phút (UC01 6b)
        E-->>DC: Hết hạn, ErrHetThoiGianGiu
        DC->>TT: YeuCauHoanTien(gd, toàn bộ)
    end
```

### 3.2. UC09: Xe ra bãi (khách vãng lai, trả tại cổng)

```mermaid
sequenceDiagram
    actor TX as Tài xế
    participant CAM as Camera
    participant RV as DieuKhienRaVao
    participant LG as luotgui.LuotGui
    participant TT as DieuKhienThanhToan
    participant TB as ThietBiCong

    CAM->>RV: XeRa(SuKienCamera)
    RV->>RV: luotGuiDangMo(biển số), datXeTaiCong(cổng, lượt gửi)
    RV->>TB: HienThi("Mời quét vé QR")
    TX->>RV: QuetVeQR(cổng, mã vé)
    RV->>LG: DoiChieuVeQR(mã vé)
    alt không khớp (3a, NT9)
        RV->>LG: BaoVeKhongKhop() → Sự cố
        RV->>RV: DieuKhienSuCo.tao(VeKhongKhop), barrier giữ đóng
    else khớp
        RV->>RV: capNhatPhi: Khoa("luotgui:mã"), dauVao()
        Note right of RV: TienThucNhan = giao dịch thành công − đã hoàn (TK-16)
        RV->>LG: TinhPhi(DauVaoTinhPhi) → BangGia.TinhTien
        RV->>LG: GhiNhanPhi(KetQuaPhi) → Chờ thanh toán
        RV->>TB: HienThi(số tiền)
        TX->>RV: ThanhToan(mã lượt gửi, tiền mặt)
        RV->>TT: ThuTienMat(KhoanPhaiTra{Phí gửi})
        TT->>RV: khiDaTraPhiGui(gd) (hàm đã đăng ký)
        RV->>LG: GhiNhanThanhToan() → Đã thanh toán
        RV->>TB: MoBarrier(cổng tra từ xeTaiCong, TK-14)
        CAM->>RV: XeDaQuaCong(cổng)
        RV->>LG: HoanTat(now) → Hoàn tất
    end
```

## 4. Biểu đồ triển khai và PCN3

PCN3 yêu cầu cổng vẫn xử lý được xe vào, xe ra và tiền mặt khi mất Internet. Thiết kế (không cài đặt, xem phạm vi ở plan.md §2):

```mermaid
flowchart LR
    subgraph May_chu["Máy chủ trung tâm"]
        api["Boundary: HTTP API, webhook thanh toán"]
        ctl["Control + Entity"]
        db[("CSDL")]
        timer["Bộ định thời"]
        api --> ctl --> db
        timer --> ctl
    end
    subgraph Cong["Máy tính tại mỗi cổng"]
        lctl["Control ra vào (cùng mã nguồn)"]
        ldb[("Bản sao cục bộ:<br>lượt gửi đang mở, vé tháng,<br>đặt chỗ hôm nay, bảng giá")]
        outbox[("Hàng đợi sự kiện<br>chưa đồng bộ")]
        lctl --> ldb
        lctl --> outbox
    end
    subgraph Thiet_bi["Thiết bị tại cổng"]
        cam["Camera"]
        bar["Barrier"]
        scr["Màn hình, máy in vé"]
    end
    cb["Cảm biến ô"]
    app["Ứng dụng tài xế"]
    pay["Cổng thanh toán"]

    cam -->|"LAN"| lctl
    lctl -->|"LAN"| bar
    lctl -->|"LAN"| scr
    cb -->|"LAN"| api
    Cong <-->|"Internet: đồng bộ hai chiều"| api
    app -->|"Internet"| api
    api <-->|"Internet"| pay
```

Quyết định cho PCN3:

- Máy tại cổng chạy cùng `DieuKhienRaVao` với một `Repo` cục bộ. Đây là lợi ích của việc Control chỉ phụ thuộc interface `Repo` và `Clock`.
- Khi mất mạng: thanh toán trực tuyến bị tắt ở cổng, chỉ nhận tiền mặt (UC10 2a). Mã do cổng sinh có tiền tố cổng (ví dụ `RA-1/GD-0001`) để không trùng với máy chủ.
- Mỗi thay đổi được ghi thêm vào hàng đợi sự kiện, có khóa chống lặp. Khi có mạng, cổng gửi lần lượt; máy chủ bỏ qua sự kiện đã nhận, giống cách xử lý thông báo thanh toán trùng (PCN5).
- Xung đột: nếu tài xế vừa trả trước trên ứng dụng (máy chủ) vừa trả tiền mặt ở cổng (khi mất mạng), máy chủ thấy một khoản được trả hai lần và hoàn khoản sau, theo cùng chính sách MF-15.
- Rủi ro chấp nhận: bản sao vé tháng có thể cũ (vé vừa bị khóa). Khi đồng bộ, lượt gửi đó được đánh dấu để quản lý xem lại.

Biểu đồ tuần tự cho NT11:

```mermaid
sequenceDiagram
    actor TX as Tài xế
    participant CAM as Camera cổng ra
    participant G as Control tại cổng
    participant L as Bản sao cục bộ
    participant Q as Hàng đợi sự kiện
    participant S as Máy chủ

    Note over G,S: Mất Internet
    CAM->>G: Biển số
    G->>L: Tìm lượt gửi chưa hoàn tất
    G->>G: TinhPhi với bảng giá cục bộ
    TX->>G: Trả tiền mặt cho nhân viên
    G->>L: ThanhToan "Thành công", LuotGui "Đã thanh toán"
    G->>Q: Ghi sự kiện (khóa chống lặp)
    G->>G: MoBarrier, XeDaQuaCong → Hoàn tất
    G->>Q: Ghi sự kiện
    Note over G,S: Có mạng lại
    loop từng sự kiện theo thứ tự
        G->>S: Gửi sự kiện
        S->>S: Bỏ qua nếu đã nhận, áp dụng nếu chưa
        S-->>G: Đã nhận
        G->>Q: Xóa sự kiện
    end
    S->>S: Đối chiếu: khoản trả hai lần → hoàn (MF-15)
```

## 5. Thiết kế cho phần không cài đặt

| Phần | Lớp điều khiển | Thiết kế |
|---|---|---|
| UC06 Đổi biển số trên vé tháng | `DieuKhienVeThang.DoiBienSo(maVe, bienSoMoi, nhanVien)` | Trong khóa `vethang:<loại>`: kiểm tra QT7 cho biển số mới; từ chối nếu biển số cũ đang có lượt gửi chưa hoàn tất (ngoại lệ UC06). Thêm lớp `LichSuDoiBienSo{maVe, cu, moi, nhanVien, thoiDiem}` (PCN8). Biểu đồ trạng thái vé không đổi |
| UC07 Khóa, mở khóa vé | `DieuKhienVeThang.Khoa`, `MoKhoa` | Gọi `VeThang.Khoa(lyDo)`, `MoKhoa(now)` đã có (bắt buộc lý do, mở khóa chỉ khi vé còn hạn theo §7.2). "Xe đang trong bãi: chỉ áp dụng từ lượt sau" đã được bảo đảm sẵn, vì hình thức gửi được xác định một lần lúc xe vào (QT11). Ghi nhật ký (PCN8) |
| UC13 Quản lý khu vực và ô | `DieuKhienKhuVuc` | Thêm, sửa khu và ô trong khóa `khuvuc:<mã>`. Bảo trì ô dùng sự kiện `SKDatBaoTri` của §7.4: máy trạng thái chỉ cho phép từ "Trống", nên "không thể bảo trì ô đang có xe" được bảo đảm sẵn. Đổi nhóm ô hoặc bảo trì ô đặt trước làm giảm `SoChoTheoNhom`: phải kiểm tra số đặt chỗ đang giữ không vượt số chỗ mới (PCN4), nếu vượt thì từ chối |
| UC14 Cấu hình bảng giá và chính sách | `DieuKhienCauHinh` | Tạo `BangGia` mới, kiểm tra trùng hiệu lực bằng `banggia.KiemTraTrungHieuLuc` đã có. Không sửa bảng giá đang áp dụng; lượt gửi giữ `BangGiaMa` lúc vào (QT14). `ChinhSachDatCho` cũng theo phiên bản; đặt chỗ lưu chính sách lúc tạo. Ghi nhật ký thay đổi giá (PCN8) |
| UC15 Xem báo cáo | `DieuKhienBaoCao` (chỉ đọc) | Doanh thu từ `ThanhToan` thành công trừ `YeuCauHoanTien` đã hoàn (cùng cách tính với `TienThucNhan`). Lượt gửi, sự cố theo khoảng thời gian. Tỷ lệ lấp đầy cần lịch sử trạng thái ô: lưu mỗi lần ô đổi trạng thái thành bản ghi `LichSuODo`, như cách demo đang in ra |
| PCN6 Phân quyền | Boundary (API) | `NguoiDung` có `VaiTro`. Boundary kiểm tra vai trò trước khi gọi Control theo bảng: Tài xế (UC01, UC02, UC04, UC05, UC10, UC11, xem phí); Nhân viên (UC04, UC05, UC06, UC10 tiền mặt, UC12); Quản lý (UC07, UC13–UC15, sự cố đã chuyển quản lý). Không lưu thông tin thẻ: `YeuCauGiaoDich` chỉ có mã, số tiền, nội dung; khách nhập thẻ trên trang của cổng thanh toán |
| PCN7 Ảnh xe 90 ngày | Boundary + Bộ định thời | `SuKienCamera.Anh` là khóa ảnh trong kho đối tượng; `LuotGui` và `SuCo` chỉ lưu khóa. Bộ định thời xóa ảnh và lịch sử ra vào quá 90 ngày. Chỉ vai trò Nhân viên, Quản lý được đọc (PCN6) |

## 6. Quyết định thiết kế

Mỗi quyết định có mã `TK-xx`; mã nguồn trích dẫn các mã này trong chú thích.

### TK-01. Kiến trúc Boundary–Control–Entity

**Bối cảnh.** Các biểu đồ tuần tự §8 đã dùng ba loại thành phần: giao diện và thiết bị (Boundary), "Điều khiển đặt chỗ", "Điều khiển ra vào" (Control), và các lớp trong §6.1 (Entity).

**Quyết định.** Chia mã theo đúng ba vai trò: `internal/boundary`, `internal/control`, `internal/entity`. Entity không phụ thuộc gói nào khác ngoài `fsm`; Control điều phối Entity; Boundary chỉ chuyển dữ liệu vào ra.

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

### TK-17. Demo in chuyển trạng thái mà không sửa Control

**Quyết định.** `internal/demo` bọc từng `Repo` bằng một lớp cùng interface: mỗi lần `Them` hoặc `Luu` làm đổi trạng thái, lớp bọc in ra "DatCho DC-0001: Chờ đặt cọc → Đã xác nhận". Thiết bị cổng được bọc tương tự để in lệnh mở barrier, nội dung màn hình. Ô đỗ nằm trong khối hợp thành `BaiDo` (TK-04), không đi qua `Repo`, nên được so trạng thái trước và sau mỗi bước.

**Lý do.** Đây là mẫu Decorator trên interface đã có. Lớp điều khiển không có dòng mã nào phục vụ demo, nên demo chạy đúng mã đã được test.

### TK-18. Kiểm tra mô hình bằng mã

**Quyết định.** Ngoài đối chiếu biểu đồ trạng thái (giai đoạn 1), hai liên hệ nữa giữa mô hình và mã được kiểm tra tự động trong `test/conformance` và `go run ./cmd/modeltool check`:

| Kiểm tra | Nguồn mô hình | Nguồn mã | Thất bại khi |
|---|---|---|---|
| Truy vết (`internal/truyvet`) | Các bảng QT, UC, PCN, NT trong spec | Chú thích nhắc mã yêu cầu, tên test | Yêu cầu không có mã nào nhắc tới và không được khai báo ngoài phạm vi; NT trong phạm vi chưa có test; mã nhắc tới yêu cầu không có trong spec |
| Kiến trúc (`internal/kientruc`) | Quy tắc phụ thuộc BCE ở mục 1 | Câu lệnh `import` | Một gói import trái quy tắc; có gói mới chưa được đặt vào kiến trúc |

**Lý do.** Mô hình và mã thường lệch nhau dần mà không ai nhận ra. Khi việc lệch làm test đỏ, mô hình trở thành một phần của mã chứ không chỉ là tài liệu nộp kèm. Lần chạy đầu, bộ truy vết tìm ra PCN2 chưa được mã hay test nào nhắc tới.

