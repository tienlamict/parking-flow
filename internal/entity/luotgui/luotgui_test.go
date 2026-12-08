package luotgui

import (
	"errors"
	"testing"
	"time"

	"parking-flow/internal/entity/banggia"
	"parking-flow/internal/entity/chung"
)

var (
	bgOTo   = banggia.MacDinh("BG-OTO", chung.OTo, chung.Luc(2026, 12, 1, 0, 0))
	bgXeMay = banggia.MacDinh("BG-XM", chung.XeMay, chung.Luc(2026, 12, 1, 0, 0))
	vao     = chung.Luc(2026, 12, 8, 8, 0)
)

func luotOTo(t *testing.T, hinhThuc HinhThuc) *LuotGui {
	t.Helper()
	l, err := Moi(LuotGui{
		Ma: "LG-1", BienSo: "30A-123.45", LoaiXe: chung.OTo, HinhThuc: hinhThuc,
		ThoiDiemVao: vao, KhuVucMa: "A", ODoMa: "A-01", BangGiaMa: bgOTo.Ma,
		MaVeQR: "QR-1", DatChoMa: "DC-1", VeThangMa: "VT-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// §6.2 và UC08: ràng buộc khi tạo lượt gửi.
func TestMoi_RangBuoc(t *testing.T) {
	hopLe := LuotGui{
		Ma: "LG-1", BienSo: "59X1-12345", LoaiXe: chung.XeMay, HinhThuc: HinhThucVangLai,
		ThoiDiemVao: vao, KhuVucMa: "XM", BangGiaMa: bgXeMay.Ma, MaVeQR: "QR-1",
	}
	if _, err := Moi(hopLe); err != nil {
		t.Fatalf("lượt gửi hợp lệ bị từ chối: %v", err)
	}
	tests := map[string]func(*LuotGui){
		"xe máy gắn ô đỗ":         func(l *LuotGui) { l.ODoMa = "A-01" },
		"ô tô không có ô":         func(l *LuotGui) { l.LoaiXe = chung.OTo },
		"xe máy gửi theo đặt chỗ": func(l *LuotGui) { l.HinhThuc = HinhThucDatCho; l.DatChoMa = "DC-1" },
		"vé tháng không có mã vé": func(l *LuotGui) { l.HinhThuc = HinhThucVeThang },
		"vãng lai không có vé QR": func(l *LuotGui) { l.MaVeQR = "" },
		"thiếu bảng giá (QT14)":   func(l *LuotGui) { l.BangGiaMa = "" },
	}
	for ten, sua := range tests {
		t.Run(ten, func(t *testing.T) {
			l := hopLe
			sua(&l)
			if _, err := Moi(l); !errors.Is(err, ErrLuotGuiKhongHopLe) {
				t.Fatalf("muốn ErrLuotGuiKhongHopLe, nhận %v", err)
			}
		})
	}
}

// NT6 ở mức lượt gửi: ô tô vãng lai gửi 2 giờ 10 phút trả 3 giờ.
func TestNT6_VangLai2Gio10Phut(t *testing.T) {
	l := luotOTo(t, HinhThucVangLai)
	kq := l.TinhPhi(DauVaoTinhPhi{ThoiDiem: vao.Add(2*time.Hour + 10*time.Minute), BangGia: bgOTo})
	if kq.ConPhaiTra != 90_000 {
		t.Fatalf("muốn 90.000, nhận %s\n%s", kq.ConPhaiTra, kq)
	}
}

// NT7: vé tháng hết hạn khi xe còn trong bãi → chỉ tính vé lượt cho thời gian sau khi hết hạn.
func TestNT7_VeThangHetHanKhiConTrongBai(t *testing.T) {
	l := luotOTo(t, HinhThucVeThang)
	hetHan := vao.Add(5 * time.Hour)               // 13:00
	ra := hetHan.Add(1*time.Hour + 20*time.Minute) // 14:20
	kq := l.TinhPhi(DauVaoTinhPhi{ThoiDiem: ra, BangGia: bgOTo, VeThangHetHan: hetHan})
	if kq.PhiGui != 2*bgOTo.DonGia {
		t.Fatalf("1 giờ 20 phút sau khi hết hạn → 2 giờ, muốn %s, nhận %s\n%s", 2*bgOTo.DonGia, kq.PhiGui, kq)
	}
}

// QT10, UC09 4b: vé tháng còn hiệu lực thì phí bằng 0.
func TestQT10_VeThangConHieuLuc(t *testing.T) {
	l := luotOTo(t, HinhThucVeThang)
	kq := l.TinhPhi(DauVaoTinhPhi{ThoiDiem: vao.Add(9 * time.Hour), BangGia: bgOTo, VeThangHetHan: vao.AddDate(0, 0, 10)})
	if kq.ConPhaiTra != 0 {
		t.Fatalf("muốn 0, nhận %s", kq.ConPhaiTra)
	}
	if err := l.GhiNhanPhi(kq); err != nil || l.TrangThai != DaThanhToan {
		t.Fatalf("phí 0 phải chuyển thẳng sang Đã thanh toán, nhận %q, %v", l.TrangThai, err)
	}
}

// QT6, UC09 4c: cọc lớn hơn phí thì hoàn phần dư.
func TestQT6_CocLonHonPhi_HoanPhanDu(t *testing.T) {
	l := luotOTo(t, HinhThucDatCho)
	kq := l.TinhPhi(DauVaoTinhPhi{ThoiDiem: vao.Add(30 * time.Minute), BangGia: bgOTo, TienCoc: 50_000})
	if kq.ConPhaiTra != 0 || kq.HoanLai != 20_000 {
		t.Fatalf("phí 30.000, cọc 50.000: muốn hoàn 20.000, nhận còn %s, hoàn %s", kq.ConPhaiTra, kq.HoanLai)
	}
}

// QT6: cọc nhỏ hơn phí thì trừ vào phí.
func TestQT6_TruCoc(t *testing.T) {
	l := luotOTo(t, HinhThucDatCho)
	kq := l.TinhPhi(DauVaoTinhPhi{ThoiDiem: vao.Add(3 * time.Hour), BangGia: bgOTo, TienCoc: 18_000})
	if kq.ConPhaiTra != 72_000 {
		t.Fatalf("90.000 − 18.000: muốn 72.000, nhận %s", kq.ConPhaiTra)
	}
}

// NT8 (phần quy tắc), QT15: trả trước qua ứng dụng, ra cổng sau 10 phút → không
// thu thêm, kể cả khi đã sang giờ tính phí mới.
func TestNT8_TraTruoc_Ra10PhutSau(t *testing.T) {
	l := luotOTo(t, HinhThucVangLai)
	traLuc := vao.Add(2*time.Hour + 55*time.Minute) // 10:55, phí 3 giờ
	kq := l.TinhPhi(DauVaoTinhPhi{ThoiDiem: traLuc, BangGia: bgOTo})
	if err := l.GhiNhanPhi(kq); err != nil {
		t.Fatal(err)
	}
	if err := l.GhiNhanThanhToan(); err != nil {
		t.Fatal(err)
	}

	raLuc := traLuc.Add(10 * time.Minute) // 11:05, nếu tính lại sẽ là 4 giờ
	kq2 := l.TinhPhi(DauVaoTinhPhi{ThoiDiem: raLuc, BangGia: bgOTo, DaTra: kq.ConPhaiTra, ThanhToanGanNhat: traLuc})
	if kq2.ConPhaiTra != 0 {
		t.Fatalf("muốn không thu thêm, nhận %s\n%s", kq2.ConPhaiTra, kq2)
	}
	if err := l.GhiNhanPhi(kq2); err != nil || l.TrangThai != DaThanhToan {
		t.Fatalf("lượt gửi phải giữ Đã thanh toán, nhận %q, %v", l.TrangThai, err)
	}
}

// QT15, MF-09: quá 15 phút thì tính lại toàn bộ và trừ số đã trả.
func TestQT15_Qua15Phut_TinhPhatSinh(t *testing.T) {
	l := luotOTo(t, HinhThucVangLai)
	traLuc := vao.Add(2*time.Hour + 55*time.Minute)
	kq := l.TinhPhi(DauVaoTinhPhi{ThoiDiem: traLuc, BangGia: bgOTo})
	_ = l.GhiNhanPhi(kq)
	_ = l.GhiNhanThanhToan()

	raLuc := traLuc.Add(20 * time.Minute) // 11:15 → 4 giờ
	kq2 := l.TinhPhi(DauVaoTinhPhi{ThoiDiem: raLuc, BangGia: bgOTo, DaTra: kq.ConPhaiTra, ThanhToanGanNhat: traLuc})
	if kq2.ConPhaiTra != bgOTo.DonGia {
		t.Fatalf("muốn trả thêm 1 giờ %s, nhận %s\n%s", bgOTo.DonGia, kq2.ConPhaiTra, kq2)
	}
	if err := l.GhiNhanPhi(kq2); err != nil || l.TrangThai != ChoThanhToan {
		t.Fatalf("muốn quay lại Chờ thanh toán, nhận %q, %v", l.TrangThai, err)
	}
}

// QT16, UC09 3b: mất vé thì cộng phụ thu.
func TestQT16_MatVe_PhuThu(t *testing.T) {
	l := luotOTo(t, HinhThucVangLai)
	if err := l.BaoMatVe(); err != nil {
		t.Fatal(err)
	}
	kq := l.TinhPhi(DauVaoTinhPhi{ThoiDiem: vao.Add(time.Hour), BangGia: bgOTo})
	if kq.ConPhaiTra != bgOTo.DonGia+bgOTo.PhuThuMatVe {
		t.Fatalf("muốn %s, nhận %s\n%s", bgOTo.DonGia+bgOTo.PhuThuMatVe, kq.ConPhaiTra, kq)
	}
	if err := l.KetThucSuCo(kq); err != nil || l.TrangThai != ChoThanhToan {
		t.Fatalf("xác minh xong, còn tiền: muốn Chờ thanh toán, nhận %q, %v", l.TrangThai, err)
	}
}

func TestDoiChieuVeQR(t *testing.T) {
	l := luotOTo(t, HinhThucVangLai)
	if !l.DoiChieuVeQR("QR-1") || l.DoiChieuVeQR("QR-2") || l.DoiChieuVeQR("") {
		t.Fatal("đối chiếu vé QR sai")
	}
}

func TestHoanTat(t *testing.T) {
	l := luotOTo(t, HinhThucVangLai)
	ra := vao.Add(time.Hour)
	if err := l.HoanTat(ra); err == nil {
		t.Fatal("chưa thanh toán thì không thể hoàn tất")
	}
	kq := l.TinhPhi(DauVaoTinhPhi{ThoiDiem: ra, BangGia: bgOTo})
	_ = l.GhiNhanPhi(kq)
	_ = l.GhiNhanThanhToan()
	if err := l.HoanTat(ra); err != nil || !l.DaKetThuc() || !l.ThoiDiemRa.Equal(ra) {
		t.Fatalf("hoàn tất: %q, %v", l.TrangThai, err)
	}
}
