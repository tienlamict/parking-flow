package datcho

import (
	"errors"
	"testing"
	"time"

	"parking-flow/internal/entity/banggia"
	"parking-flow/internal/entity/chung"
)

var (
	cs   = ChinhSachMacDinh()
	bg   = banggia.MacDinh("BG-OTO", chung.OTo, chung.Luc(2026, 12, 1, 0, 0))
	luc8 = chung.Luc(2026, 12, 8, 8, 0)
)

// datChoHopLe tạo đặt chỗ lúc 8:00 cho khung 12:00–14:00.
func datChoHopLe(t *testing.T) *DatCho {
	t.Helper()
	d, err := Tao(YeuCau{
		Ma: "DC-1", BienSo: "30A-123.45", LoaiXe: chung.OTo, KhuVucMa: "A",
		GioDen: luc8.Add(4 * time.Hour), GioDiDuKien: luc8.Add(6 * time.Hour),
	}, bg, cs, luc8)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestUC01_TaoDatCho(t *testing.T) {
	d := datChoHopLe(t)
	if d.TrangThai != ChoDatCoc {
		t.Errorf("trạng thái đầu: muốn %q, nhận %q", ChoDatCoc, d.TrangThai)
	}
	if d.PhiDuKien != 60_000 || d.TienCoc != 18_000 {
		t.Errorf("2 giờ × 30.000: muốn phí 60.000, cọc 30%% = 18.000; nhận %s, %s", d.PhiDuKien, d.TienCoc)
	}
	if d.BienSo != "30A12345" {
		t.Errorf("biển số chưa chuẩn hóa: %q", d.BienSo)
	}
	if !d.HetHanGiu.Equal(luc8.Add(10 * time.Minute)) {
		t.Errorf("giữ chỗ 10 phút: nhận %s", d.HetHanGiu)
	}
}

func TestQT1_KiemTraHopLe(t *testing.T) {
	tests := []struct {
		ten    string
		loai   chung.LoaiXe
		den    time.Duration // giờ đến cách lúc đặt
		gui    time.Duration
		muonLo error
	}{
		{"hợp lệ, trước 1 giờ", chung.OTo, time.Hour, time.Hour, nil},
		{"hợp lệ, trước 7 ngày", chung.OTo, 7 * 24 * time.Hour, time.Hour, nil},
		{"xe máy", chung.XeMay, 2 * time.Hour, time.Hour, ErrChiApDungOTo},
		{"trước 59 phút", chung.OTo, 59 * time.Minute, time.Hour, ErrNgoaiKhoangDat},
		{"trước 7 ngày 1 phút", chung.OTo, 7*24*time.Hour + time.Minute, time.Hour, ErrNgoaiKhoangDat},
		{"giờ đi trước giờ đến", chung.OTo, 2 * time.Hour, -time.Hour, ErrKhungGioKhongHop},
	}
	for _, tt := range tests {
		t.Run(tt.ten, func(t *testing.T) {
			den := luc8.Add(tt.den)
			err := cs.KiemTraHopLe(tt.loai, luc8, den, den.Add(tt.gui))
			if !errors.Is(err, tt.muonLo) {
				t.Fatalf("muốn %v, nhận %v", tt.muonLo, err)
			}
		})
	}
}

// QT4: một biển số không có hai đặt chỗ trùng giờ.
func TestQT4_TrungGio(t *testing.T) {
	a := datChoHopLe(t) // 12:00–14:00
	b := *a
	b.Ma = "DC-2"
	b.GioDen, b.GioDiDuKien = a.GioDen.Add(time.Hour), a.GioDiDuKien.Add(time.Hour) // 13:00–15:00
	if !a.TrungGio(&b) {
		t.Error("12–14 và 13–15 cùng biển số phải trùng")
	}
	b.GioDen, b.GioDiDuKien = a.GioDiDuKien, a.GioDiDuKien.Add(time.Hour) // 14:00–15:00
	if a.TrungGio(&b) {
		t.Error("12–14 và 14–15 nối tiếp, không trùng")
	}
	b.GioDen, b.GioDiDuKien = a.GioDen, a.GioDiDuKien
	b.BienSo = "51F99999"
	if a.TrungGio(&b) {
		t.Error("khác biển số thì không trùng")
	}
}

// NT3: hủy trước giờ hẹn 2 giờ → hoàn toàn bộ tiền cọc.
func TestNT3_HuyTruoc2Gio_HoanToanBoCoc(t *testing.T) {
	d := datChoHopLe(t)
	if err := d.XacNhan(luc8.Add(5 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	hoan, err := d.Huy(d.GioDen.Add(-2*time.Hour), cs)
	if err != nil {
		t.Fatal(err)
	}
	if hoan != d.TienCoc {
		t.Fatalf("muốn hoàn %s, nhận %s", d.TienCoc, hoan)
	}
	if d.TrangThai != DaHuy || d.DangGiuCho(luc8) {
		t.Fatal("đặt chỗ đã hủy phải trả lại chỗ")
	}
}

// NT4: hủy trước giờ hẹn 30 phút → không hoàn cọc, chỗ được trả lại.
func TestNT4_HuyTruoc30Phut_KhongHoan(t *testing.T) {
	d := datChoHopLe(t)
	if err := d.XacNhan(luc8.Add(5 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	huyLuc := d.GioDen.Add(-30 * time.Minute)
	hoan, err := d.Huy(huyLuc, cs)
	if err != nil {
		t.Fatal(err)
	}
	if hoan != 0 {
		t.Fatalf("muốn không hoàn, nhận %s", hoan)
	}
	if d.DangGiuCho(huyLuc) {
		t.Fatal("chỗ phải được trả lại")
	}
}

// QT5: mốc đúng 1 giờ vẫn được hoàn.
func TestQT5_HuyDungMoc1Gio(t *testing.T) {
	if hoan := cs.TinhTienHoan(18_000, luc8, luc8.Add(time.Hour)); hoan != 18_000 {
		t.Fatalf("hủy đúng 1 giờ trước giờ hẹn: muốn hoàn 18.000, nhận %s", hoan)
	}
}

// UC08 3b: bãi hết chỗ khi xe tới thì hoàn toàn bộ cọc, kể cả khi đã quá hạn hủy.
func TestUC08_3b_HetChoHoanToanBo(t *testing.T) {
	d := datChoHopLe(t)
	_ = d.XacNhan(luc8)
	hoan, err := d.HuyDoHetCho()
	if err != nil || hoan != d.TienCoc {
		t.Fatalf("muốn hoàn %s, nhận %s, %v", d.TienCoc, hoan, err)
	}
}

// UC01 6b: tiền cọc về sau 10 phút → đặt chỗ hết hạn và báo để hoàn tiền,
// kể cả khi bộ định thời chưa chạy.
func TestUC01_6b_TienVeSauKhiHetGiu(t *testing.T) {
	d := datChoHopLe(t)
	err := d.XacNhan(luc8.Add(11 * time.Minute))
	if !errors.Is(err, ErrHetThoiGianGiu) {
		t.Fatalf("muốn ErrHetThoiGianGiu, nhận %v", err)
	}
	if d.TrangThai != HetHan {
		t.Fatalf("muốn %q, nhận %q", HetHan, d.TrangThai)
	}
}

// Đặt chỗ chưa cọc chỉ giữ chỗ trong 10 phút, không phụ thuộc bộ định thời (TK-09).
func TestDangGiuCho_TheoThoiGian(t *testing.T) {
	d := datChoHopLe(t)
	if !d.DangGiuCho(luc8.Add(10 * time.Minute)) {
		t.Error("phút thứ 10 vẫn còn giữ")
	}
	if d.DangGiuCho(luc8.Add(10*time.Minute + time.Second)) {
		t.Error("quá 10 phút không còn giữ, dù trạng thái vẫn là Chờ đặt cọc")
	}
}

// UC03: bộ định thời xử lý đặt chỗ chưa cọc và đặt chỗ không đến.
func TestUC03_XuLyQuaHan(t *testing.T) {
	chuaCoc := datChoHopLe(t)
	doi, err := chuaCoc.XuLyQuaHan(luc8.Add(9*time.Minute), cs)
	if doi || err != nil {
		t.Fatal("chưa quá 10 phút thì không đổi")
	}
	doi, err = chuaCoc.XuLyQuaHan(luc8.Add(11*time.Minute), cs)
	if !doi || err != nil || chuaCoc.TrangThai != HetHan {
		t.Fatalf("quá 10 phút: muốn Hết hạn, nhận %q, %v", chuaCoc.TrangThai, err)
	}

	khongDen := datChoHopLe(t)
	_ = khongDen.XacNhan(luc8)
	doi, _ = khongDen.XuLyQuaHan(khongDen.GioDen.Add(30*time.Minute), cs)
	if doi {
		t.Fatal("đúng 30 phút sau giờ hẹn vẫn còn giữ chỗ (QT12)")
	}
	doi, err = khongDen.XuLyQuaHan(khongDen.GioDen.Add(31*time.Minute), cs)
	if !doi || err != nil || khongDen.TrangThai != KhongDen {
		t.Fatalf("quá 30 phút: muốn Không đến, nhận %q, %v", khongDen.TrangThai, err)
	}
}
