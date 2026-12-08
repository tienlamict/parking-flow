package vethang

import "testing"

// UC04 rồi UC05: mua vé, gia hạn sớm, hết hạn, gia hạn muộn.
func TestVongDoi_MuaVaGiaHan(t *testing.T) {
	got, err := MayTrangThai.Run(ChoThanhToan,
		SKThanhToanThanhCong, SKGiaHanSom, SKDenNgayHetHan, SKGiaHan)
	if err != nil || got != HieuLuc {
		t.Fatalf("muốn Hiệu lực, nhận %q, %v", got, err)
	}
}

// UC05 ngoại lệ: vé đang bị khóa thì không gia hạn được.
func TestVeBiKhoaKhongGiaHanDuoc(t *testing.T) {
	for _, ev := range []SuKien{SKGiaHanSom, SKGiaHan} {
		if MayTrangThai.Can(BiKhoa, ev) {
			t.Errorf("vé Bị khóa không được phép %q", ev)
		}
	}
}

// Vé bị khóa vẫn hết hạn bình thường khi đến ngày.
func TestVeBiKhoaVanHetHan(t *testing.T) {
	got, err := MayTrangThai.Run(HieuLuc, SKKhoa, SKDenNgayHetHan)
	if err != nil || got != HetHan {
		t.Fatalf("muốn Hết hạn, nhận %q, %v", got, err)
	}
}

// MF-12: vé quá hạn thanh toán được giữ lại ở trạng thái Đã hủy.
func TestVeQuaHanThanhToanDuocGiuLai(t *testing.T) {
	got, err := MayTrangThai.Fire(ChoThanhToan, SKQuaHanThanhToan)
	if err != nil || got != DaHuy || !MayTrangThai.IsFinal(got) {
		t.Fatalf("muốn Đã hủy (kết thúc), nhận %q, %v", got, err)
	}
}
