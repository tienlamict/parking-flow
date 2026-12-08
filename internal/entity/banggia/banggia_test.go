package banggia

import (
	"errors"
	"testing"
	"time"

	"parking-flow/internal/entity/chung"
)

var (
	t0    = chung.Luc(2026, 12, 1, 0, 0)
	oTo   = MacDinh("BG-OTO", chung.OTo, t0)
	xeMay = MacDinh("BG-XM", chung.XeMay, t0)
)

// NT6: ô tô vãng lai gửi 2 giờ 10 phút → tính phí 3 giờ.
func TestNT6_OTo2Gio10Phut_Tinh3Gio(t *testing.T) {
	vao := chung.Luc(2026, 12, 8, 8, 0)
	tien, _ := oTo.TinhTien(vao, vao.Add(2*time.Hour+10*time.Minute))
	if tien != 3*oTo.DonGia {
		t.Fatalf("muốn %s (3 giờ), nhận %s", 3*oTo.DonGia, tien)
	}
}

func TestQT13_OTo_LamTronLen(t *testing.T) {
	vao := chung.Luc(2026, 12, 8, 8, 0)
	tests := []struct {
		guiTrong time.Duration
		soGio    int64
	}{
		{0, 0},
		{time.Minute, 1},
		{time.Hour, 1},
		{time.Hour + time.Second, 2},
		{2*time.Hour + 10*time.Minute, 3},
		{24 * time.Hour, 24},
	}
	for _, tt := range tests {
		tien, _ := oTo.TinhTien(vao, vao.Add(tt.guiTrong))
		if want := chung.VND(tt.soGio) * oTo.DonGia; tien != want {
			t.Errorf("gửi %s: muốn %s, nhận %s", tt.guiTrong, want, tien)
		}
	}
}

// MF-06: lượt trọn trong 06:00–18:00 là ban ngày; mỗi đêm đi qua tính một lượt qua đêm.
func TestQT13_XeMay_BanNgayVaQuaDem(t *testing.T) {
	tests := []struct {
		ten      string
		vao, ra  time.Time
		muonTien chung.VND
	}{
		{"trong ngày", chung.Luc(2026, 12, 8, 7, 0), chung.Luc(2026, 12, 8, 17, 0), xeMay.DonGia},
		{"ra đúng 18:00", chung.Luc(2026, 12, 8, 7, 0), chung.Luc(2026, 12, 8, 18, 0), xeMay.DonGia},
		{"vào ngày, ra tối", chung.Luc(2026, 12, 8, 17, 0), chung.Luc(2026, 12, 8, 19, 0), xeMay.DonGiaQuaDem},
		{"qua một đêm", chung.Luc(2026, 12, 8, 20, 0), chung.Luc(2026, 12, 9, 7, 0), xeMay.DonGiaQuaDem},
		{"vào rạng sáng", chung.Luc(2026, 12, 8, 5, 0), chung.Luc(2026, 12, 8, 9, 0), xeMay.DonGiaQuaDem},
		{"gửi ba ngày, hai đêm", chung.Luc(2026, 12, 8, 7, 0), chung.Luc(2026, 12, 10, 10, 0), 2 * xeMay.DonGiaQuaDem},
	}
	for _, tt := range tests {
		t.Run(tt.ten, func(t *testing.T) {
			tien, _ := xeMay.TinhTien(tt.vao, tt.ra)
			if tien != tt.muonTien {
				t.Fatalf("muốn %s, nhận %s", tt.muonTien, tien)
			}
		})
	}
}

// QT14: lượt gửi dùng bảng giá có hiệu lực lúc xe vào.
func TestQT14_ChonBangGiaTheoThoiDiemVao(t *testing.T) {
	cu := MacDinh("BG-CU", chung.OTo, t0)
	cu.HieuLucDen = chung.Luc(2026, 12, 15, 0, 0)
	moi := MacDinh("BG-MOI", chung.OTo, cu.HieuLucDen)
	moi.DonGia = 40_000
	ds := []BangGia{cu, moi}

	bg, err := ChonBangGia(ds, chung.OTo, chung.Luc(2026, 12, 14, 23, 0))
	if err != nil || bg.Ma != "BG-CU" {
		t.Fatalf("xe vào 14/12 phải dùng BG-CU, nhận %q, %v", bg.Ma, err)
	}
	bg, err = ChonBangGia(ds, chung.OTo, chung.Luc(2026, 12, 15, 0, 0))
	if err != nil || bg.Ma != "BG-MOI" {
		t.Fatalf("xe vào 15/12 phải dùng BG-MOI, nhận %q, %v", bg.Ma, err)
	}
	if _, err := ChonBangGia(ds, chung.XeMay, t0); !errors.Is(err, ErrKhongCoBangGia) {
		t.Fatalf("không có bảng giá xe máy, muốn ErrKhongCoBangGia, nhận %v", err)
	}
}

// UC14 ngoại lệ: hai bảng giá cùng loại xe không được trùng thời gian hiệu lực.
func TestUC14_BangGiaTrungHieuLuc(t *testing.T) {
	cu := MacDinh("BG-CU", chung.OTo, t0) // chưa có ngày kết thúc
	moi := MacDinh("BG-MOI", chung.OTo, chung.Luc(2027, 1, 1, 0, 0))
	if err := KiemTraTrungHieuLuc([]BangGia{cu}, moi); !errors.Is(err, ErrTrungHieuLuc) {
		t.Fatalf("muốn ErrTrungHieuLuc, nhận %v", err)
	}
	cu.HieuLucDen = moi.HieuLucTu
	if err := KiemTraTrungHieuLuc([]BangGia{cu}, moi); err != nil {
		t.Fatalf("hai khoảng nối tiếp nhau không trùng, nhận %v", err)
	}
	if err := KiemTraTrungHieuLuc([]BangGia{xeMay}, moi); err != nil {
		t.Fatalf("khác loại xe thì không trùng, nhận %v", err)
	}
}
