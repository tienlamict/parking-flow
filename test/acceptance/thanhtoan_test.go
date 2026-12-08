package acceptance

import (
	"errors"
	"sync"
	"testing"

	"parking-flow/internal/boundary"
	"parking-flow/internal/control"
	"parking-flow/internal/entity/datcho"
	"parking-flow/internal/entity/thanhtoan"
)

// NT10: cổng thanh toán gửi cùng một thông báo nhiều lần, kể cả cùng lúc →
// chỉ ghi nhận một thanh toán (UC10 4c, PCN5).
func TestNT10_ThongBaoTrung_ChiGhiNhanMotLan(t *testing.T) {
	m := moi(t)
	dc, gd := m.datCho("30A-11111", "A")
	m.khachTra(gd, true)

	var wg sync.WaitGroup
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := m.cong.GuiThongBao(m.ctx, gd); err != nil {
				t.Errorf("thông báo trùng phải được chấp nhận và bỏ qua, nhận %v", err)
			}
		}()
	}
	wg.Wait()

	if n := len(m.he.ThanhToan.GiaoDichThanhCong(thanhtoan.LoaiTienCoc, dc.Ma)); n != 1 {
		t.Fatalf("muốn 1 thanh toán thành công, nhận %d", n)
	}
	if got := m.layDatCho(dc.Ma).TrangThai; got != datcho.DaXacNhan {
		t.Fatalf("muốn %q, nhận %q", datcho.DaXacNhan, got)
	}
	// Nếu thông báo bị xử lý hai lần, lần thứ hai không xác nhận được đặt chỗ
	// và hệ thống sẽ hoàn tiền: không được có khoản hoàn nào.
	if len(m.cong.DaHoan) != 0 {
		t.Fatalf("không được hoàn tiền, nhận %v", m.cong.DaHoan)
	}
}

// UC10 bước 5: thông báo có số tiền khác giao dịch bị từ chối.
func TestUC10_SaiSoTien(t *testing.T) {
	m := moi(t)
	dc, gd := m.datCho("30A-11111", "A")
	err := m.he.ThanhToan.XuLyThongBao(m.ctx, boundary.ThongBaoGiaoDich{
		MaGiaoDich: gd, SoTien: dc.TienCoc - 1, KetQua: boundary.GDThanhCong,
	})
	if !errors.Is(err, control.ErrSaiSoTien) {
		t.Fatalf("muốn ErrSaiSoTien, nhận %v", err)
	}
	if got := m.layDatCho(dc.Ma).TrangThai; got != datcho.ChoDatCoc {
		t.Fatalf("đặt chỗ không được xác nhận, nhận %q", got)
	}
}

// UC10 4b: không nhận được phản hồi → truy vấn lại trước khi cho tạo giao dịch mới.
func TestUC10_4b_TruyVanLaiTruocKhiTaoMoi(t *testing.T) {
	m := moi(t)
	dc, gd := m.datCho("30A-11111", "A")
	if err := m.cong.KhachTraNhungMatThongBao(gd); err != nil {
		t.Fatal(err)
	}
	if err := m.he.ThanhToan.BaoKhongPhanHoi(gd); err != nil {
		t.Fatal(err)
	}

	// Tài xế bấm thanh toán lại: hệ thống phát hiện khoản đã được trả.
	_, err := m.he.DatCho.ThanhToanLaiCoc(m.ctx, dc.Ma)
	if !errors.Is(err, control.ErrDaThanhToan) {
		t.Fatalf("muốn ErrDaThanhToan, nhận %v", err)
	}
	if got := m.layDatCho(dc.Ma).TrangThai; got != datcho.DaXacNhan {
		t.Fatalf("muốn %q sau đối soát, nhận %q", datcho.DaXacNhan, got)
	}
	if n := len(m.cong.DaHoan); n != 0 {
		t.Fatalf("không được hoàn tiền, nhận %d", n)
	}
}

// UC10 4b: cổng vẫn chưa có kết quả thì không cho tạo giao dịch mới.
func TestUC10_4b_ChuaCoKetQua(t *testing.T) {
	m := moi(t)
	dc, gd := m.datCho("30A-11111", "A")
	if err := m.he.ThanhToan.BaoKhongPhanHoi(gd); err != nil {
		t.Fatal(err)
	}
	if _, err := m.he.DatCho.ThanhToanLaiCoc(m.ctx, dc.Ma); !errors.Is(err, control.ErrDangDoiSoat) {
		t.Fatalf("muốn ErrDangDoiSoat, nhận %v", err)
	}
}

// UC10 4b: bộ định thời đối soát giao dịch chưa rõ kết quả.
func TestUC10_4b_BoDinhThoiDoiSoat(t *testing.T) {
	m := moi(t)
	dc, gd := m.datCho("30A-11111", "A")
	_ = m.cong.KhachTraNhungMatThongBao(gd)
	_ = m.he.ThanhToan.BaoKhongPhanHoi(gd)
	if kq := m.chayBoDinhThoi(); kq.GiaoDichDaDoiSoat != 1 {
		t.Fatalf("muốn đối soát 1 giao dịch, nhận %d", kq.GiaoDichDaDoiSoat)
	}
	if got := m.layDatCho(dc.Ma).TrangThai; got != datcho.DaXacNhan {
		t.Fatalf("muốn %q, nhận %q", datcho.DaXacNhan, got)
	}
}

// UC10 4b: thông báo đến muộn khi giao dịch đã chuyển sang đối soát vẫn được
// xử lý, qua truy vấn lại.
func TestUC10_4b_ThongBaoDenMuon(t *testing.T) {
	m := moi(t)
	dc, gd := m.datCho("30A-11111", "A")
	_ = m.he.ThanhToan.BaoKhongPhanHoi(gd)
	m.khachTra(gd, true)
	if got := m.layDatCho(dc.Ma).TrangThai; got != datcho.DaXacNhan {
		t.Fatalf("muốn %q, nhận %q", datcho.DaXacNhan, got)
	}
}

// UC10 2a: tiền mặt không áp dụng cho tiền cọc đặt chỗ.
func TestUC10_2a_KhongThuCocBangTienMat(t *testing.T) {
	m := moi(t)
	dc, _ := m.datCho("30A-11111", "A")
	_, err := m.he.ThanhToan.ThuTienMat(m.ctx, control.KhoanPhaiTra{
		Loai: thanhtoan.LoaiTienCoc, MaDoiTuong: dc.Ma, SoTien: dc.TienCoc,
	})
	if !errors.Is(err, thanhtoan.ErrThanhToanKhongHopLe) {
		t.Fatalf("muốn bị từ chối, nhận %v", err)
	}
}
