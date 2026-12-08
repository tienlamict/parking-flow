package odo

import "testing"

// UC08 luồng chính rồi UC09: gán ô, xe đỗ vào, xe rời đi.
func TestVongDoi_XeVaoRoiRa(t *testing.T) {
	got, err := MayTrangThai.Run(Trong, SKGanO, SKCamBienCoXe, SKCamBienTrong)
	if err != nil || got != Trong {
		t.Fatalf("muốn Trống, nhận %q, %v", got, err)
	}
}

// UC08 7a: xe đỗ sai ô. Ô đã gán trở về Trống, ô thực tế chuyển sang Có xe.
func TestXeDoSaiO(t *testing.T) {
	oDaGan, err := MayTrangThai.Run(Trong, SKGanO, SKXeDoOKhac)
	if err != nil || oDaGan != Trong {
		t.Fatalf("ô đã gán: muốn Trống, nhận %q, %v", oDaGan, err)
	}
	oThucTe, err := MayTrangThai.Fire(Trong, SKXeKhacDoSaiO)
	if err != nil || oThucTe != CoXe {
		t.Fatalf("ô thực tế: muốn Có xe, nhận %q, %v", oThucTe, err)
	}
}

// UC13 ngoại lệ: không thể bảo trì ô đang có xe hoặc đã gán.
func TestKhongBaoTriOKhongTrong(t *testing.T) {
	for _, s := range []TrangThai{DaGan, CoXe} {
		if MayTrangThai.Can(s, SKDatBaoTri) {
			t.Errorf("ô %q không được đặt bảo trì", s)
		}
	}
}

// Ô bảo trì không được gán cho xe.
func TestOBaoTriKhongDuocGan(t *testing.T) {
	if MayTrangThai.Can(BaoTri, SKGanO) {
		t.Fatal("ô Bảo trì không được gán")
	}
}
