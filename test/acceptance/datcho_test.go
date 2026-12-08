package acceptance

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"parking-flow/internal/control"
	"parking-flow/internal/entity/datcho"
	"parking-flow/internal/entity/thanhtoan"
)

// NT1: khu vực còn 1 chỗ đặt trước, nhiều người xác nhận cùng lúc → chỉ một
// người giữ được chỗ, những người khác nhận thông báo hết chỗ (UC01 5a, PCN4).
func TestNT1_NhieuNguoiCungDatChoCuoi(t *testing.T) {
	m := moi(t) // khu B có đúng 1 ô đặt trước
	const soNguoi = 20
	var thanhCong, hetCho atomic.Int32
	var wg sync.WaitGroup
	batDauDong := make(chan struct{})
	for i := range soNguoi {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-batDauDong
			_, _, err := m.he.DatCho.TaoDatCho(m.ctx, m.yeuCau(fmt.Sprintf("30A-%05d", i), "B"))
			switch {
			case err == nil:
				thanhCong.Add(1)
			case errors.Is(err, control.ErrHetChoDatTruoc):
				hetCho.Add(1)
			default:
				t.Errorf("lỗi không mong đợi: %v", err)
			}
		}()
	}
	close(batDauDong)
	wg.Wait()

	if thanhCong.Load() != 1 || hetCho.Load() != soNguoi-1 {
		t.Fatalf("muốn 1 thành công, %d hết chỗ; nhận %d, %d", soNguoi-1, thanhCong.Load(), hetCho.Load())
	}
	dangGiu := m.he.Kho.DatCho.Loc(func(d datcho.DatCho) bool { return d.KhuVucMa == "B" && d.DangGiuCho(batDau) })
	if len(dangGiu) != 1 {
		t.Fatalf("số đặt chỗ đang giữ ở khu B phải là 1, nhận %d", len(dangGiu))
	}
}

// NT2: đặt chỗ không được cọc trong 10 phút → "Hết hạn", chỗ được trả lại (UC03).
func TestNT2_DatChoChuaCocHetHan(t *testing.T) {
	m := moi(t)
	dc, _ := m.datCho("30A-11111", "B")

	m.dongHo.Advance(9 * time.Minute)
	if kq := m.chayBoDinhThoi(); kq.DatChoDoiTrangThai != 0 {
		t.Fatal("chưa quá 10 phút thì không đổi")
	}
	m.dongHo.Advance(2 * time.Minute)
	if kq := m.chayBoDinhThoi(); kq.DatChoDoiTrangThai != 1 {
		t.Fatalf("muốn 1 đặt chỗ đổi trạng thái, nhận %d", kq.DatChoDoiTrangThai)
	}
	if got := m.layDatCho(dc.Ma).TrangThai; got != datcho.HetHan {
		t.Fatalf("muốn %q, nhận %q", datcho.HetHan, got)
	}
	if _, _, err := m.he.DatCho.TaoDatCho(m.ctx, m.yeuCau("30A-22222", "B")); err != nil {
		t.Fatalf("chỗ phải được trả lại: %v", err)
	}
}

// TK-09, MF-13: chỗ được trả lại ngay khi quá 10 phút, không phải đợi bộ định thời.
func TestNT2_ChoDuocTraLaiTruocKhiBoDinhThoiChay(t *testing.T) {
	m := moi(t)
	m.datCho("30A-11111", "B")
	if _, _, err := m.he.DatCho.TaoDatCho(m.ctx, m.yeuCau("30A-22222", "B")); !errors.Is(err, control.ErrHetChoDatTruoc) {
		t.Fatalf("trong 10 phút, chỗ vẫn bị giữ: muốn hết chỗ, nhận %v", err)
	}
	m.dongHo.Advance(11 * time.Minute)
	if _, _, err := m.he.DatCho.TaoDatCho(m.ctx, m.yeuCau("30A-22222", "B")); err != nil {
		t.Fatalf("muốn đặt được, nhận %v", err)
	}
}

// UC01 luồng chính.
func TestUC01_LuongChinh(t *testing.T) {
	m := moi(t)
	bg, err := m.he.DatCho.KiemTraKhaDung(m.yeuCau("30A-11111", "A"))
	if err != nil {
		t.Fatal(err)
	}
	if bg.PhiDuKien != 60_000 || bg.TienCoc != 18_000 || bg.ChoConLai != 2 {
		t.Fatalf("báo giá sai: %+v", bg)
	}
	dc, gd := m.datCho("30A-11111", "A")
	if dc.TrangThai != datcho.ChoDatCoc || gd == "" {
		t.Fatalf("muốn Chờ đặt cọc kèm giao dịch, nhận %q, %q", dc.TrangThai, gd)
	}
	m.khachTra(gd, true)
	if got := m.layDatCho(dc.Ma).TrangThai; got != datcho.DaXacNhan {
		t.Fatalf("muốn %q, nhận %q", datcho.DaXacNhan, got)
	}
}

// UC01 2a: hết chỗ thì gợi ý khu vực khác.
func TestUC01_2a_HetChoGoiYKhuKhac(t *testing.T) {
	m := moi(t)
	m.datChoDaCoc("30A-11111", "B")
	_, err := m.he.DatCho.KiemTraKhaDung(m.yeuCau("30A-22222", "B"))
	var loi *control.LoiHetCho
	if !errors.As(err, &loi) {
		t.Fatalf("muốn LoiHetCho, nhận %v", err)
	}
	if !slices.Equal(loi.GoiY, []string{"A"}) {
		t.Fatalf("muốn gợi ý khu A, nhận %v", loi.GoiY)
	}
}

// QT4: một biển số không có hai đặt chỗ trùng giờ, kể cả ở hai khu khác nhau.
func TestQT4_TrungGioKhacKhu(t *testing.T) {
	m := moi(t)
	m.datChoDaCoc("30A-11111", "A")
	_, _, err := m.he.DatCho.TaoDatCho(m.ctx, m.yeuCau("30A-111.11", "B"))
	if !errors.Is(err, control.ErrTrungDatCho) {
		t.Fatalf("muốn ErrTrungDatCho, nhận %v", err)
	}
}

// UC01 6a: thanh toán thất bại, tài xế thử lại trong thời gian giữ chỗ.
func TestUC01_6a_ThanhToanLai(t *testing.T) {
	m := moi(t)
	dc, gd := m.datCho("30A-11111", "A")
	m.khachTra(gd, false)
	if got := m.layDatCho(dc.Ma).TrangThai; got != datcho.ChoDatCoc {
		t.Fatalf("thất bại thì vẫn chờ cọc, nhận %q", got)
	}
	m.dongHo.Advance(5 * time.Minute)
	trang, err := m.he.DatCho.ThanhToanLaiCoc(m.ctx, dc.Ma)
	if err != nil {
		t.Fatal(err)
	}
	m.khachTra(lastPath(trang), true)
	if got := m.layDatCho(dc.Ma).TrangThai; got != datcho.DaXacNhan {
		t.Fatalf("muốn %q, nhận %q", datcho.DaXacNhan, got)
	}

	// Hết thời gian giữ thì không cho thử lại.
	dc2, _ := m.datCho("30A-22222", "A")
	m.dongHo.Advance(11 * time.Minute)
	if _, err := m.he.DatCho.ThanhToanLaiCoc(m.ctx, dc2.Ma); !errors.Is(err, datcho.ErrHetThoiGianGiu) {
		t.Fatalf("muốn ErrHetThoiGianGiu, nhận %v", err)
	}
}

// UC01 6b, UC03 ngoại lệ: tiền về sau khi đặt chỗ đã hết hạn → tự động hoàn.
func TestUC01_6b_TienVeSauKhiHetHan_TuHoan(t *testing.T) {
	m := moi(t)
	dc, gd := m.datCho("30A-11111", "A")
	m.dongHo.Advance(11 * time.Minute)
	m.khachTra(gd, true)
	if got := m.layDatCho(dc.Ma).TrangThai; got != datcho.HetHan {
		t.Fatalf("muốn %q, nhận %q", datcho.HetHan, got)
	}
	if hoan := m.cong.TongDaHoan(gd); hoan != dc.TienCoc {
		t.Fatalf("muốn hoàn %s, nhận %s", dc.TienCoc, hoan)
	}
}

// NT3: hủy trước giờ hẹn 2 giờ → hoàn toàn bộ tiền cọc.
func TestNT3_HuyTruoc2Gio(t *testing.T) {
	m := moi(t)
	dc, gd := m.datCho("30A-11111", "A")
	m.khachTra(gd, true)
	m.dongHo.Set(dc.GioDen.Add(-2 * time.Hour))
	y, err := m.he.DatCho.HuyDatCho(m.ctx, dc.Ma)
	if err != nil {
		t.Fatal(err)
	}
	if y.TrangThai != thanhtoan.DaHoan || m.cong.TongDaHoan(gd) != dc.TienCoc {
		t.Fatalf("muốn đã hoàn %s, nhận %q, %s", dc.TienCoc, y.TrangThai, m.cong.TongDaHoan(gd))
	}
}

// NT4: hủy trước giờ hẹn 30 phút → không hoàn cọc, chỗ được trả lại.
func TestNT4_HuyTruoc30Phut(t *testing.T) {
	m := moi(t)
	dc, gd := m.datCho("30A-11111", "B")
	m.khachTra(gd, true)
	m.dongHo.Set(dc.GioDen.Add(-30 * time.Minute))
	if _, err := m.he.DatCho.HuyDatCho(m.ctx, dc.Ma); err != nil {
		t.Fatal(err)
	}
	if hoan := m.cong.TongDaHoan(gd); hoan != 0 {
		t.Fatalf("muốn không hoàn, nhận %s", hoan)
	}
	if got := m.layDatCho(dc.Ma).TrangThai; got != datcho.DaHuy {
		t.Fatalf("muốn %q, nhận %q", datcho.DaHuy, got)
	}
	// Khung 12:30–14:30 chồng lên khung vừa hủy; giờ đến cách lúc này đúng 1 giờ (QT1).
	yc := m.yeuCau("30A-22222", "B")
	yc.GioDen, yc.GioDiDuKien = m.dongHo.Now().Add(time.Hour), m.dongHo.Now().Add(3*time.Hour)
	if _, err := m.he.DatCho.KiemTraKhaDung(yc); err != nil {
		t.Fatalf("chỗ phải được trả lại: %v", err)
	}
}

// UC02 ngoại lệ: hoàn tiền thất bại thì lưu yêu cầu để xử lý lại.
func TestUC02_HoanTienThatBai_XuLyLai(t *testing.T) {
	m := moi(t)
	dc, gd := m.datCho("30A-11111", "A")
	m.khachTra(gd, true)
	m.cong.LamLoiHoanTien(1)
	y, err := m.he.DatCho.HuyDatCho(m.ctx, dc.Ma)
	if err != nil {
		t.Fatal(err)
	}
	if y.TrangThai != thanhtoan.ChoHoan || y.SoLanThu != 1 {
		t.Fatalf("muốn Chờ hoàn sau 1 lần thử, nhận %q, %d", y.TrangThai, y.SoLanThu)
	}
	if kq := m.chayBoDinhThoi(); kq.YeuCauDaHoanTien != 1 {
		t.Fatalf("bộ định thời phải hoàn được 1 yêu cầu, nhận %d", kq.YeuCauDaHoanTien)
	}
	if m.cong.TongDaHoan(gd) != dc.TienCoc {
		t.Fatal("chưa hoàn đủ tiền cọc")
	}
}

// UC03: quá giờ hẹn 30 phút mà xe không đến → "Không đến", mất cọc (QT5).
func TestUC03_KhongDen(t *testing.T) {
	m := moi(t)
	dc := m.datChoDaCoc("30A-11111", "A")
	m.dongHo.Set(dc.GioDen.Add(31 * time.Minute))
	m.chayBoDinhThoi()
	if got := m.layDatCho(dc.Ma).TrangThai; got != datcho.KhongDen {
		t.Fatalf("muốn %q, nhận %q", datcho.KhongDen, got)
	}
	if len(m.cong.DaHoan) != 0 {
		t.Fatal("không đến thì không hoàn cọc")
	}
}

func lastPath(url string) string {
	for i := len(url) - 1; i >= 0; i-- {
		if url[i] == '/' {
			return url[i+1:]
		}
	}
	return url
}
