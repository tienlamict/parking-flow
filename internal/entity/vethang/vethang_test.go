package vethang

import (
	"errors"
	"testing"
	"time"

	"parking-flow/internal/entity/chung"
	"parking-flow/internal/fsm"
)

// veHieuLuc tạo vé đã kích hoạt, hết hạn đúng thời điểm hetHan.
func veHieuLuc(t *testing.T, hetHan time.Time) *VeThang {
	t.Helper()
	mua := hetHan.AddDate(0, 0, -SoNgayHieuLuc)
	v, err := Tao("VT-1", "30A-12345", chung.OTo, mua, 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if err := v.KichHoat(mua); err != nil {
		t.Fatal(err)
	}
	return v
}

// NT5: vé hết hạn ngày 20, gia hạn ngày 15 cùng tháng → 30 ngày mới cộng tiếp từ ngày 20.
func TestNT5_GiaHanSom_CongTuNgayHetHanCu(t *testing.T) {
	ngay20 := chung.Luc(2026, 12, 20, 0, 0)
	v := veHieuLuc(t, ngay20)
	if err := v.GiaHan(chung.Luc(2026, 12, 15, 10, 0)); err != nil {
		t.Fatal(err)
	}
	if want := ngay20.AddDate(0, 0, 30); !v.NgayHetHan.Equal(want) {
		t.Fatalf("muốn hết hạn %s, nhận %s", want, v.NgayHetHan)
	}
	if v.TrangThai != HieuLuc {
		t.Fatalf("muốn %q, nhận %q", HieuLuc, v.TrangThai)
	}
}

// QT9: gia hạn muộn thì tính 30 ngày từ ngày thanh toán.
func TestQT9_GiaHanMuon_TinhTuNgayThanhToan(t *testing.T) {
	v := veHieuLuc(t, chung.Luc(2026, 12, 20, 0, 0))
	if _, err := v.XuLyQuaHan(chung.Luc(2026, 12, 20, 0, 1)); err != nil {
		t.Fatal(err)
	}
	if v.TrangThai != HetHan {
		t.Fatalf("muốn %q, nhận %q", HetHan, v.TrangThai)
	}
	tra := chung.Luc(2026, 12, 25, 9, 0)
	if err := v.GiaHan(tra); err != nil {
		t.Fatal(err)
	}
	if want := tra.AddDate(0, 0, 30); !v.NgayHetHan.Equal(want) {
		t.Fatalf("muốn hết hạn %s, nhận %s", want, v.NgayHetHan)
	}
}

// TK-09: bộ định thời chưa kịp chuyển vé sang Hết hạn thì gia hạn vẫn tính là muộn.
func TestQT9_GiaHanMuon_KhiBoDinhThoiChuaChay(t *testing.T) {
	v := veHieuLuc(t, chung.Luc(2026, 12, 20, 0, 0))
	tra := chung.Luc(2026, 12, 22, 9, 0) // trạng thái vẫn là Hiệu lực
	if err := v.GiaHan(tra); err != nil {
		t.Fatal(err)
	}
	if want := tra.AddDate(0, 0, 30); !v.NgayHetHan.Equal(want) {
		t.Fatalf("muốn %s, nhận %s", want, v.NgayHetHan)
	}
}

// UC05 ngoại lệ: vé đang bị khóa không gia hạn được.
func TestUC05_VeBiKhoaKhongGiaHan(t *testing.T) {
	v := veHieuLuc(t, chung.Luc(2026, 12, 20, 0, 0))
	if err := v.Khoa("Dùng vé cho xe khác"); err != nil {
		t.Fatal(err)
	}
	if err := v.GiaHan(chung.Luc(2026, 12, 15, 0, 0)); !errors.Is(err, fsm.ErrInvalidTransition) {
		t.Fatalf("muốn bị từ chối, nhận %v", err)
	}
}

// UC07: khóa bắt buộc có lý do; mở khóa chỉ khi vé còn hạn.
func TestUC07_KhoaVaMoKhoa(t *testing.T) {
	v := veHieuLuc(t, chung.Luc(2026, 12, 20, 0, 0))
	if err := v.Khoa(""); !errors.Is(err, ErrCanLyDo) {
		t.Fatalf("muốn ErrCanLyDo, nhận %v", err)
	}
	_ = v.Khoa("Vi phạm nội quy")
	if v.ConHieuLuc(chung.Luc(2026, 12, 10, 0, 0)) {
		t.Error("vé bị khóa không được dùng để gửi xe (UC08 2a)")
	}
	if err := v.MoKhoa(chung.Luc(2026, 12, 21, 0, 0)); !errors.Is(err, ErrVeDaHetHan) {
		t.Fatalf("vé đã quá hạn: muốn ErrVeDaHetHan, nhận %v", err)
	}
	if err := v.MoKhoa(chung.Luc(2026, 12, 10, 0, 0)); err != nil || v.TrangThai != HieuLuc {
		t.Fatalf("mở khóa vé còn hạn: nhận %q, %v", v.TrangThai, err)
	}
}

func TestConHieuLuc(t *testing.T) {
	ngay20 := chung.Luc(2026, 12, 20, 0, 0)
	v := veHieuLuc(t, ngay20)
	if !v.ConHieuLuc(ngay20.Add(-time.Second)) || v.ConHieuLuc(ngay20) {
		t.Fatal("vé còn hiệu lực đến ngay trước thời điểm hết hạn")
	}
}

// MF-12: vé không thanh toán đúng hạn chuyển sang Đã hủy.
func TestVeChuaThanhToanQuaHan(t *testing.T) {
	luc := chung.Luc(2026, 12, 8, 8, 0)
	v, _ := Tao("VT-2", "30A-12345", chung.XeMay, luc, 24*time.Hour)
	if doi, _ := v.XuLyQuaHan(luc.Add(23 * time.Hour)); doi {
		t.Fatal("chưa quá hạn thanh toán")
	}
	if doi, err := v.XuLyQuaHan(luc.Add(25 * time.Hour)); !doi || err != nil || v.TrangThai != DaHuy {
		t.Fatalf("muốn %q, nhận %q, %v", DaHuy, v.TrangThai, err)
	}
}
