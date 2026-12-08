package thanhtoan

import (
	"errors"
	"testing"

	"parking-flow/internal/entity/chung"
)

var luc = chung.Luc(2026, 12, 8, 8, 0)

func hopLe() ThanhToan {
	return ThanhToan{MaGiaoDich: "GD-1", Loai: LoaiPhiGui, SoTien: 30_000, PhuongThuc: TrucTuyen, LuotGuiMa: "LG-1"}
}

// §6.2 và UC10 2a: ràng buộc khi tạo giao dịch.
func TestTao_RangBuoc(t *testing.T) {
	if _, err := Tao(hopLe()); err != nil {
		t.Fatalf("giao dịch hợp lệ bị từ chối: %v", err)
	}
	tests := map[string]func(*ThanhToan){
		"gắn với hai đối tượng":     func(t *ThanhToan) { t.DatChoMa = "DC-1" },
		"không gắn đối tượng nào":   func(t *ThanhToan) { t.LuotGuiMa = "" },
		"loại không khớp đối tượng": func(t *ThanhToan) { t.Loai = LoaiPhiVeThang },
		"số tiền bằng 0":            func(t *ThanhToan) { t.SoTien = 0 },
		"thiếu mã giao dịch":        func(t *ThanhToan) { t.MaGiaoDich = "" },
		"tiền cọc trả bằng tiền mặt": func(t *ThanhToan) {
			t.Loai, t.LuotGuiMa, t.DatChoMa, t.PhuongThuc = LoaiTienCoc, "", "DC-1", TienMat
		},
	}
	for ten, sua := range tests {
		t.Run(ten, func(t *testing.T) {
			tt := hopLe()
			sua(&tt)
			if _, err := Tao(tt); !errors.Is(err, ErrThanhToanKhongHopLe) {
				t.Fatalf("muốn ErrThanhToanKhongHopLe, nhận %v", err)
			}
		})
	}
}

// Tiền mặt được dùng cho phí gửi xe (UC09 5a).
func TestTienMatChoPhiGui(t *testing.T) {
	tt := hopLe()
	tt.PhuongThuc = TienMat
	gd, err := Tao(tt)
	if err != nil {
		t.Fatal(err)
	}
	if err := gd.GhiNhan(SKNhanVienXacNhanTienMat, luc); err != nil || !gd.ThanhCong() {
		t.Fatalf("muốn Thành công, nhận %q, %v", gd.TrangThai, err)
	}
}

// NT10 (phần thực thể), PCN5: thông báo trùng trả về ErrDaGhiNhan, không đổi gì.
func TestNT10_ThongBaoTrung(t *testing.T) {
	gd, _ := Tao(hopLe())
	if err := gd.GhiNhan(SKCongBaoThanhCong, luc); err != nil {
		t.Fatal(err)
	}
	err := gd.GhiNhan(SKCongBaoThanhCong, luc.Add(1))
	if !errors.Is(err, ErrDaGhiNhan) {
		t.Fatalf("muốn ErrDaGhiNhan, nhận %v", err)
	}
	if !gd.ThoiDiem.Equal(luc) {
		t.Fatal("thông báo trùng không được ghi đè thời điểm ghi nhận")
	}
}
