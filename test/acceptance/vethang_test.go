package acceptance

import (
	"errors"
	"testing"
	"time"

	"parking-flow/internal/control"
	"parking-flow/internal/entity/chung"
	"parking-flow/internal/entity/thanhtoan"
	"parking-flow/internal/entity/vethang"
)

func (m *moiTruong) dangKyVeTienMat(bienSo string, loai chung.LoaiXe) vethang.VeThang {
	m.t.Helper()
	v, _, err := m.he.VeThang.DangKy(m.ctx, bienSo, loai, thanhtoan.TienMat)
	if err != nil {
		m.t.Fatalf("đăng ký vé %s: %v", bienSo, err)
	}
	return v
}

// UC04: nhân viên bán vé tháng, thu tiền mặt → vé có hiệu lực 30 ngày.
func TestUC04_DangKyTienMat(t *testing.T) {
	m := moi(t)
	v := m.dangKyVeTienMat("30A-11111", chung.OTo)
	if v.TrangThai != vethang.HieuLuc || !v.NgayHetHan.Equal(batDau.AddDate(0, 0, 30)) {
		t.Fatalf("muốn Hiệu lực đến %s, nhận %q, %s", batDau.AddDate(0, 0, 30), v.TrangThai, v.NgayHetHan)
	}
}

// QT7, UC04 ngoại lệ: biển số đã có vé.
func TestQT7_BienSoDaCoVe(t *testing.T) {
	m := moi(t)
	m.dangKyVeTienMat("30A-11111", chung.OTo)
	_, _, err := m.he.VeThang.DangKy(m.ctx, "30A-111.11", chung.OTo, thanhtoan.TienMat)
	if !errors.Is(err, control.ErrBienSoDaCoVe) {
		t.Fatalf("muốn ErrBienSoDaCoVe, nhận %v", err)
	}
}

// QT8, UC04 ngoại lệ: số vé không vượt số chỗ vé tháng (bãi mẫu: 3 chỗ ô tô).
func TestQT8_HetSuatVeThang(t *testing.T) {
	m := moi(t)
	for _, bs := range []string{"30A-00001", "30A-00002", "30A-00003"} {
		m.dangKyVeTienMat(bs, chung.OTo)
	}
	_, _, err := m.he.VeThang.DangKy(m.ctx, "30A-00004", chung.OTo, thanhtoan.TienMat)
	if !errors.Is(err, control.ErrHetSuatVeThang) {
		t.Fatalf("muốn ErrHetSuatVeThang, nhận %v", err)
	}
	// Xe máy có suất riêng.
	m.dangKyVeTienMat("59X1-00001", chung.XeMay)
}

// UC04 trực tuyến, tiền về sau hạn thanh toán 24 giờ → vé bị hủy, tiền được hoàn (MF-12).
func TestUC04_TienVeSauHanThanhToan(t *testing.T) {
	m := moi(t)
	v, trang, err := m.he.VeThang.DangKy(m.ctx, "30A-11111", chung.OTo, thanhtoan.TrucTuyen)
	if err != nil || v.TrangThai != vethang.ChoThanhToan {
		t.Fatalf("muốn Chờ thanh toán, nhận %q, %v", v.TrangThai, err)
	}
	m.dongHo.Advance(25 * time.Hour)
	gd := lastPath(trang)
	m.khachTra(gd, true)
	sau, _ := m.he.Kho.VeThang.Lay(v.Ma)
	if sau.TrangThai != vethang.DaHuy {
		t.Fatalf("muốn %q, nhận %q", vethang.DaHuy, sau.TrangThai)
	}
	if m.cong.TongDaHoan(gd) == 0 {
		t.Fatal("phải hoàn tiền")
	}
}

// NT5 qua lớp điều khiển: vé hết hạn ngày 07/01, gia hạn sớm 5 ngày trước → cộng tiếp 30 ngày.
func TestNT5_GiaHanSom(t *testing.T) {
	m := moi(t)
	v := m.dangKyVeTienMat("30A-11111", chung.OTo)
	hetHanCu := v.NgayHetHan
	m.dongHo.Set(hetHanCu.AddDate(0, 0, -5))
	sau, _, err := m.he.VeThang.GiaHan(m.ctx, v.Ma, thanhtoan.TienMat)
	if err != nil {
		t.Fatal(err)
	}
	if !sau.NgayHetHan.Equal(hetHanCu.AddDate(0, 0, 30)) {
		t.Fatalf("muốn %s, nhận %s", hetHanCu.AddDate(0, 0, 30), sau.NgayHetHan)
	}
}

// UC05 ngoại lệ: vé đang bị khóa không gia hạn được.
func TestUC05_VeBiKhoa(t *testing.T) {
	m := moi(t)
	v := m.dangKyVeTienMat("30A-11111", chung.OTo)
	// UC07 chưa có lớp điều khiển (ngoài phạm vi cài đặt): khóa trực tiếp qua thực thể.
	_ = v.Khoa("Vi phạm nội quy")
	_ = m.he.Kho.VeThang.Luu(v)
	if _, _, err := m.he.VeThang.GiaHan(m.ctx, v.Ma, thanhtoan.TienMat); !errors.Is(err, control.ErrVeBiKhoa) {
		t.Fatalf("muốn ErrVeBiKhoa, nhận %v", err)
	}
}

// §7.2: bộ định thời chuyển vé sang "Hết hạn" khi đến ngày, rồi gia hạn muộn tính từ ngày trả (QT9).
func TestVeThang_HetHanRoiGiaHanMuon(t *testing.T) {
	m := moi(t)
	v := m.dangKyVeTienMat("30A-11111", chung.OTo)
	m.dongHo.Set(v.NgayHetHan.Add(time.Hour))
	if kq := m.chayBoDinhThoi(); kq.VeThangDoiTrangThai != 1 {
		t.Fatalf("muốn 1 vé đổi trạng thái, nhận %d", kq.VeThangDoiTrangThai)
	}
	m.dongHo.Advance(48 * time.Hour)
	sau, _, err := m.he.VeThang.GiaHan(m.ctx, v.Ma, thanhtoan.TienMat)
	if err != nil {
		t.Fatal(err)
	}
	if want := m.dongHo.Now().AddDate(0, 0, 30); !sau.NgayHetHan.Equal(want) || sau.TrangThai != vethang.HieuLuc {
		t.Fatalf("muốn Hiệu lực đến %s, nhận %q, %s", want, sau.TrangThai, sau.NgayHetHan)
	}
}
