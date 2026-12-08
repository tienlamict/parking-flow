package luotgui

import "testing"

func TestCacKichBanXeRa(t *testing.T) {
	tests := []struct {
		ten    string
		suKien []SuKien
		muonTT TrangThai
	}{
		{
			ten:    "UC09 luồng chính: khách vãng lai trả tiền tại cổng",
			suKien: []SuKien{SKConTienPhaiTra, SKThanhToanThanhCong, SKXeDaQuaCong},
			muonTT: HoanTat,
		},
		{
			ten:    "UC09 4b: vé tháng còn hiệu lực, phí bằng 0",
			suKien: []SuKien{SKKhongConTienPhaiTra, SKXeDaQuaCong},
			muonTT: HoanTat,
		},
		{
			ten:    "QT15: trả trước rồi ra cổng sau hơn 15 phút, phải trả thêm",
			suKien: []SuKien{SKConTienPhaiTra, SKThanhToanThanhCong, SKQua15PhutPhatSinh, SKThanhToanThanhCong, SKXeDaQuaCong},
			muonTT: HoanTat,
		},
		{
			ten:    "UC09 3b: mất vé, xác minh xong trả phụ thu",
			suKien: []SuKien{SKMatVeHoacKhongKhop, SKXacMinhConTien, SKThanhToanThanhCong, SKXeDaQuaCong},
			muonTT: HoanTat,
		},
		{
			ten:    "UC09 6a: đã trả tiền nhưng barrier không mở, không thu thêm",
			suKien: []SuKien{SKConTienPhaiTra, SKThanhToanThanhCong, SKBarrierKhongMo, SKXuLyXongKhongConTien, SKXeDaQuaCong},
			muonTT: HoanTat,
		},
		{
			ten:    "MF-01: trả trước qua ứng dụng rồi mất vé tại cổng",
			suKien: []SuKien{SKConTienPhaiTra, SKThanhToanThanhCong, SKMatVeHoacKhongKhop, SKXacMinhConTien},
			muonTT: ChoThanhToan,
		},
	}
	for _, tt := range tests {
		t.Run(tt.ten, func(t *testing.T) {
			got, err := MayTrangThai.Run(DangGui, tt.suKien...)
			if err != nil || got != tt.muonTT {
				t.Fatalf("muốn %q, nhận %q, %v", tt.muonTT, got, err)
			}
		})
	}
}

// Barrier chỉ được mở khi lượt gửi đã thanh toán: xe chưa trả tiền không thể
// được camera xác nhận đã qua cổng.
func TestChuaThanhToanThiKhongTheHoanTat(t *testing.T) {
	for _, s := range []TrangThai{DangGui, ChoThanhToan, SuCo} {
		if MayTrangThai.Can(s, SKXeDaQuaCong) {
			t.Errorf("lượt gửi ở %q không được hoàn tất", s)
		}
	}
}
