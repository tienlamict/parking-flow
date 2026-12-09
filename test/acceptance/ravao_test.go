package acceptance

import (
	"errors"
	"fmt"
	"path"
	"testing"
	"time"

	"parking-flow/internal/boundary"
	"parking-flow/internal/control"
	"parking-flow/internal/entity/chung"
	"parking-flow/internal/entity/datcho"
	"parking-flow/internal/entity/luotgui"
	"parking-flow/internal/entity/odo"
	"parking-flow/internal/entity/suco"
	"parking-flow/internal/entity/thanhtoan"
)

const (
	congVao = "VAO-1"
	congRa  = "RA-1"
)

// ---------------------------------------------------------------------------
// Tiện ích

func (m *moiTruong) xeVao(bienSo string, loai chung.LoaiXe) control.KetQuaVao {
	m.t.Helper()
	kq, err := m.he.RaVao.XeVao(m.ctx, boundary.SuKienCamera{MaCong: congVao, BienSo: bienSo, LoaiXe: loai})
	if err != nil {
		m.t.Fatalf("xe %s vào: %v", bienSo, err)
	}
	return kq
}

func (m *moiTruong) xeRa(bienSo string) control.KetQuaRa {
	m.t.Helper()
	kq, err := m.he.RaVao.XeRa(m.ctx, boundary.SuKienCamera{MaCong: congRa, BienSo: bienSo})
	if err != nil {
		m.t.Fatalf("xe %s ra: %v", bienSo, err)
	}
	return kq
}

func (m *moiTruong) quetVe(maVe string) control.KetQuaRa {
	m.t.Helper()
	kq, err := m.he.RaVao.QuetVeQR(m.ctx, congRa, maVe)
	if err != nil {
		m.t.Fatalf("quét vé %s: %v", maVe, err)
	}
	return kq
}

func (m *moiTruong) traTienMat(maLG string) {
	m.t.Helper()
	if _, err := m.he.RaVao.ThanhToan(m.ctx, maLG, thanhtoan.TienMat); err != nil {
		m.t.Fatalf("trả tiền mặt cho %s: %v", maLG, err)
	}
}

func (m *moiTruong) quaCong() luotgui.LuotGui {
	m.t.Helper()
	lg, err := m.he.RaVao.XeDaQuaCong(m.ctx, congRa)
	if err != nil {
		m.t.Fatalf("xe qua cổng: %v", err)
	}
	return lg
}

func (m *moiTruong) o(ma string) odo.ODo {
	m.t.Helper()
	for _, kv := range m.he.Kho.BaiDo.KhuVuc {
		if o, ok := kv.TimO(ma); ok {
			return *o
		}
	}
	m.t.Fatalf("không có ô %s", ma)
	return odo.ODo{}
}

func (m *moiTruong) layLuotGui(ma string) luotgui.LuotGui {
	m.t.Helper()
	lg, err := m.he.Kho.LuotGui.Lay(ma)
	if err != nil {
		m.t.Fatal(err)
	}
	return lg
}

func (m *moiTruong) laySuCo(ma string) suco.SuCo {
	m.t.Helper()
	s, err := m.he.Kho.SuCo.Lay(ma)
	if err != nil {
		m.t.Fatal(err)
	}
	return s
}

// loiSuCo kiểm tra err là sự cố loại loai và trả về sự cố đó.
func loiSuCo(t *testing.T, err error, loai suco.Loai) suco.SuCo {
	t.Helper()
	var l *control.LoiSuCo
	if !errors.As(err, &l) || !errors.Is(err, control.ErrCanNhanVien) {
		t.Fatalf("muốn sự cố %q, nhận %v", loai, err)
	}
	if l.SuCo.Loai != loai {
		t.Fatalf("muốn sự cố %q, nhận %q", loai, l.SuCo.Loai)
	}
	return l.SuCo
}

// chiemHetChoVangLai cho 9 xe vào, lấp hết ô vãng lai của khu A (6) và B (3).
func (m *moiTruong) chiemHetChoVangLai() {
	m.t.Helper()
	for i := range 9 {
		m.xeVao(fmt.Sprintf("29A-900.%02d", i), chung.OTo)
	}
}

// ---------------------------------------------------------------------------
// UC08: Xe vào bãi

// UC08 luồng chính, khách vãng lai, và PCN1.
func TestUC08_VangLai(t *testing.T) {
	m := moi(t)
	batDauDo := time.Now()
	kq := m.xeVao("30a-111.11", chung.OTo)
	if d := time.Since(batDauDo); d > 3*time.Second {
		t.Errorf("PCN1: lệnh mở barrier sau %s, muốn ≤ 3s", d)
	}

	lg := kq.LuotGui
	if lg.TrangThai != luotgui.DangGui || lg.HinhThuc != luotgui.HinhThucVangLai || lg.BienSo != chung.ChuanHoaBienSo("30A-111.11") {
		t.Fatalf("lượt gửi: %+v", lg)
	}
	if lg.ODoMa != "A-01" || m.o("A-01").TrangThai != odo.DaGan { // bước 4
		t.Fatalf("muốn ô A-01 Đã gán, nhận ô %s ở %q", lg.ODoMa, m.o(lg.ODoMa).TrangThai)
	}
	if lg.MaVeQR == "" || m.tb.VeQRCuoi(congVao) != lg.MaVeQR { // bước 5
		t.Fatalf("khách vãng lai phải nhận vé QR, lượt gửi %q, máy in %q", lg.MaVeQR, m.tb.VeQRCuoi(congVao))
	}
	if m.tb.SoLanMo(congVao) != 1 { // bước 6
		t.Fatal("barrier chưa mở")
	}
	if err := m.he.ODo.CamBienBao(m.ctx, "A-01", true); err != nil || m.o("A-01").TrangThai != odo.CoXe { // bước 7
		t.Fatalf("muốn ô A-01 Có xe, nhận %q, %v", m.o("A-01").TrangThai, err)
	}
}

// UC08 1a và PCN9: camera không đọc được biển số, nhân viên nhập thủ công.
func TestUC08_1a_PCN9(t *testing.T) {
	m := moi(t)
	_, err := m.he.RaVao.XeVao(m.ctx, boundary.SuKienCamera{MaCong: congVao, LoaiXe: chung.OTo, Anh: "vao-0800.jpg"})
	loiSuCo(t, err, suco.KhongDocDuocBienSo)
	if m.tb.SoLanMo(congVao) != 0 {
		t.Fatal("barrier phải giữ đóng")
	}

	thaoTac := 0
	ds := m.he.SuCo.DanhSachChoXuLy() // thao tác 1: mở sự cố
	thaoTac++
	if len(ds) != 1 {
		t.Fatalf("muốn 1 sự cố chờ xử lý, nhận %d", len(ds))
	}
	kq, err := m.he.SuCo.NhapBienSo(m.ctx, ds[0].Ma, "30A-222.22", chung.OTo, "NV-01") // thao tác 2: nhập và xác nhận
	thaoTac++
	if err != nil || kq.Vao == nil {
		t.Fatal(err)
	}
	if thaoTac > 3 {
		t.Errorf("PCN9: %d thao tác, muốn ≤ 3", thaoTac)
	}
	if kq.Vao.LuotGui.BienSo != chung.ChuanHoaBienSo("30A-222.22") || m.tb.SoLanMo(congVao) != 1 {
		t.Fatalf("xe phải tiếp tục vào bãi (UC12 bước 4): %+v", kq.Vao)
	}
	if s := m.laySuCo(ds[0].Ma); s.TrangThai != suco.DaXuLy || s.NguoiXuLy != "NV-01" {
		t.Fatalf("UC12 hậu điều kiện: %+v", s)
	}
}

// UC08 2a, QT11: vé tháng bị khóa thì xét tiếp hình thức vãng lai.
func TestUC08_2a_VeThangBiKhoa(t *testing.T) {
	m := moi(t)
	v, _, err := m.he.VeThang.DangKy(m.ctx, "30A-333.33", chung.OTo, thanhtoan.TienMat)
	if err != nil {
		t.Fatal(err)
	}
	_ = v.Khoa("Dùng vé cho xe khác")
	_ = m.he.Kho.VeThang.Luu(v)

	kq := m.xeVao("30A-333.33", chung.OTo)
	if kq.LuotGui.HinhThuc != luotgui.HinhThucVangLai || kq.LuotGui.MaVeQR == "" || kq.LuotGui.NhomO != odo.NhomVangLai {
		t.Fatalf("muốn gửi như vãng lai, nhận %+v", kq.LuotGui)
	}
	if len(kq.ThongBao) == 0 {
		t.Fatal("2a: hệ thống phải thông báo vé không dùng được")
	}
}

// UC08 2b: biển số đang có lượt gửi chưa kết thúc.
func TestUC08_2b(t *testing.T) {
	m := moi(t)
	dau := m.xeVao("30A-444.44", chung.OTo)
	_, err := m.he.RaVao.XeVao(m.ctx, boundary.SuKienCamera{MaCong: congVao, BienSo: "30A-444.44", LoaiXe: chung.OTo})
	s := loiSuCo(t, err, suco.LuotGuiChuaKetThuc)
	if s.LuotGuiMa != dau.LuotGui.Ma || m.tb.SoLanMo(congVao) != 1 {
		t.Fatalf("barrier phải giữ đóng và sự cố gắn lượt gửi cũ: %+v", s)
	}
	if n := len(m.he.Kho.LuotGui.Loc(nil)); n != 1 {
		t.Fatalf("không được tạo lượt gửi thứ hai, có %d", n)
	}
}

// UC08 3a: hết chỗ vãng lai. Ô đặt trước và ô vé tháng không dùng cho khách vãng lai (QT2).
func TestUC08_3a_BaiDay(t *testing.T) {
	m := moi(t)
	m.chiemHetChoVangLai()
	_, err := m.he.RaVao.XeVao(m.ctx, boundary.SuKienCamera{MaCong: congVao, BienSo: "30A-555.55", LoaiXe: chung.OTo})
	if !errors.Is(err, control.ErrBaiDay) {
		t.Fatalf("muốn ErrBaiDay, nhận %v", err)
	}
	if m.tb.SoLanMo(congVao) != 9 || m.tb.ThongDiepCuoi(congVao) != "Bãi đầy" {
		t.Fatalf("barrier mở %d lần, màn hình %q", m.tb.SoLanMo(congVao), m.tb.ThongDiepCuoi(congVao))
	}
	if m.o("A-07").TrangThai != odo.Trong || m.o("A-09").TrangThai != odo.Trong {
		t.Fatal("ô đặt trước, ô vé tháng phải còn trống")
	}
}

// UC08 có đặt chỗ (QT11 xét đặt chỗ trước): ô cụ thể được gán khi xe vào (QT3),
// thuộc nhóm đặt trước; đặt chỗ sang "Đã nhận chỗ".
func TestUC08_DatCho(t *testing.T) {
	m := moi(t)
	dc := m.datChoDaCoc("30A-666.66", "B")
	m.dongHo.Set(dc.GioDen)
	kq := m.xeVao("30A-666.66", chung.OTo)
	if kq.LuotGui.HinhThuc != luotgui.HinhThucDatCho || kq.LuotGui.ODoMa != "B-04" || kq.LuotGui.MaVeQR != "" {
		t.Fatalf("lượt gửi: %+v", kq.LuotGui)
	}
	if got := m.layDatCho(dc.Ma).TrangThai; got != datcho.DaNhanCho {
		t.Fatalf("muốn %q, nhận %q", datcho.DaNhanCho, got)
	}
}

// MF-17: đặt chỗ "Đã nhận chỗ" vẫn chiếm chỗ trong khung giờ, nên không nhận
// thêm đặt chỗ cho ô mà xe đang đỗ.
func TestMF17_DaNhanChoVanChiemCho(t *testing.T) {
	m := moi(t)
	dc := m.datChoDaCoc("30A-666.66", "B")
	m.dongHo.Set(dc.GioDen)
	m.xeVao("30A-666.66", chung.OTo)
	yc := m.yeuCau("30A-777.77", "B")
	yc.GioDen, yc.GioDiDuKien = dc.GioDen.Add(time.Hour), dc.GioDiDuKien
	if _, err := m.he.DatCho.KiemTraKhaDung(yc); !errors.Is(err, control.ErrHetChoDatTruoc) {
		t.Fatalf("muốn ErrHetChoDatTruoc, nhận %v", err)
	}
}

// UC08 3b: nhóm ô đặt trước đầy vì xe trước ở quá giờ; xe được gán ô vãng lai.
func TestUC08_3b_GanOVangLai(t *testing.T) {
	m := moi(t)
	dc := m.datChoDaCoc("30A-666.66", "B")
	m.chiemOTruoc("B-04")
	m.dongHo.Set(dc.GioDen.Add(5 * time.Minute))
	kq := m.xeVao("30A-666.66", chung.OTo)
	if kq.LuotGui.ODoMa != "B-01" || kq.LuotGui.HinhThuc != luotgui.HinhThucDatCho || len(kq.ThongBao) == 0 {
		t.Fatalf("muốn ô vãng lai B-01 kèm thông báo, nhận %+v", kq)
	}
}

// UC08 3b khi không còn ô nào: hủy đặt chỗ và hoàn toàn bộ cọc.
func TestUC08_3b_HetCho(t *testing.T) {
	m := moi(t)
	dc := m.datChoDaCoc("30A-666.66", "B")
	m.chiemHetChoVangLai()
	m.chiemOTruoc("B-04")
	m.dongHo.Set(dc.GioDen)
	_, err := m.he.RaVao.XeVao(m.ctx, boundary.SuKienCamera{MaCong: congVao, BienSo: "30A-666.66", LoaiXe: chung.OTo})
	if !errors.Is(err, control.ErrBaiDay) {
		t.Fatalf("muốn ErrBaiDay, nhận %v", err)
	}
	if got := m.layDatCho(dc.Ma).TrangThai; got != datcho.DaHuy {
		t.Fatalf("muốn %q, nhận %q", datcho.DaHuy, got)
	}
	if m.tongDaHoan() != dc.TienCoc {
		t.Fatalf("muốn hoàn %s, đã hoàn %s", dc.TienCoc, m.tongDaHoan())
	}
}

// QT12, MF-16: xe đặt chỗ đến sớm chỉ vào được khi nhóm ô đặt trước còn trống.
func TestQT12_DenSom(t *testing.T) {
	t.Run("nhóm đặt trước đầy", func(t *testing.T) {
		m := moi(t)
		dc := m.datChoDaCoc("30A-666.66", "B")
		m.chiemOTruoc("B-04")
		m.dongHo.Set(dc.GioDen.Add(-time.Hour))
		_, err := m.he.RaVao.XeVao(m.ctx, boundary.SuKienCamera{MaCong: congVao, BienSo: "30A-666.66", LoaiXe: chung.OTo})
		if !errors.Is(err, control.ErrDenSomHetCho) || m.tb.SoLanMo(congVao) != 0 {
			t.Fatalf("muốn ErrDenSomHetCho và barrier đóng, nhận %v", err)
		}
		if got := m.layDatCho(dc.Ma).TrangThai; got != datcho.DaXacNhan {
			t.Fatalf("đặt chỗ phải giữ nguyên, nhận %q", got)
		}
	})
	t.Run("nhóm đặt trước còn trống", func(t *testing.T) {
		m := moi(t)
		dc := m.datChoDaCoc("30A-666.66", "B")
		m.dongHo.Set(dc.GioDen.Add(-time.Hour))
		if kq := m.xeVao("30A-666.66", chung.OTo); kq.LuotGui.ODoMa != "B-04" {
			t.Fatalf("muốn ô B-04, nhận %s", kq.LuotGui.ODoMa)
		}
	})
}

// UC08 6a: barrier cổng vào không mở; nhân viên mở thủ công, có nhật ký QT17.
func TestUC08_6a(t *testing.T) {
	m := moi(t)
	m.tb.LamLoiBarrier(congVao, 1)
	kq, err := m.he.RaVao.XeVao(m.ctx, boundary.SuKienCamera{MaCong: congVao, BienSo: "30A-888.88", LoaiXe: chung.OTo})
	s := loiSuCo(t, err, suco.BarrierLoi)
	if kq.LuotGui.TrangThai != luotgui.DangGui {
		t.Fatal("lượt gửi vẫn được tạo, xe chờ nhân viên mở barrier")
	}
	nk, err := m.he.SuCo.MoBarrierThuCong(m.ctx, congVao, "NV-01", "Barrier kẹt", s.Ma, false)
	if err != nil || m.tb.SoLanMo(congVao) != 1 {
		t.Fatalf("gửi lại lệnh mở: %v", err)
	}
	if nk.NguoiThucHien != "NV-01" || nk.LyDo == "" || nk.ThoiDiem.IsZero() {
		t.Fatalf("QT17: %+v", nk)
	}
	if m.laySuCo(s.Ma).TrangThai != suco.DaXuLy {
		t.Fatal("sự cố phải được đóng")
	}
}

// UC08 7a: xe đỗ sai ô.
func TestUC08_7a_DoSaiO(t *testing.T) {
	m := moi(t)
	lg := m.xeVao("30A-111.11", chung.OTo).LuotGui // gán A-01
	s := loiSuCo(t, m.he.ODo.CamBienBao(m.ctx, "A-03", true), suco.DoSaiO)
	if m.o("A-03").TrangThai != odo.CoXe || m.o("A-01").TrangThai != odo.DaGan {
		t.Fatal("ô thực tế sang Có xe; ô đã gán chờ nhân viên xác nhận")
	}
	if err := m.he.SuCo.XacNhanDoSaiO(m.ctx, s.Ma, lg.Ma, "NV-01"); err != nil {
		t.Fatal(err)
	}
	if m.o("A-01").TrangThai != odo.Trong || m.layLuotGui(lg.Ma).ODoMa != "A-03" {
		t.Fatalf("ô đã gán phải trở về Trống, lượt gửi ghi ô thực tế: A-01 %q, lượt gửi ô %s",
			m.o("A-01").TrangThai, m.layLuotGui(lg.Ma).ODoMa)
	}
}

// MF-03: ô đã gán quá 15 phút mà không có xe được trả về "Trống".
func TestMF03_OChoQuaLau(t *testing.T) {
	m := moi(t)
	lg := m.xeVao("30A-111.11", chung.OTo).LuotGui
	m.dongHo.Advance(10 * time.Minute)
	if kq := m.chayBoDinhThoi(); kq.OChoQuaLauDaTra != 0 {
		t.Fatal("chưa quá thời gian chờ")
	}
	m.dongHo.Advance(6 * time.Minute)
	if kq := m.chayBoDinhThoi(); kq.OChoQuaLauDaTra != 1 || m.o("A-01").TrangThai != odo.Trong {
		t.Fatalf("muốn trả 1 ô, nhận %+v, A-01 %q", kq, m.o("A-01").TrangThai)
	}
	ds := m.he.SuCo.DanhSachChoXuLy()
	if len(ds) != 1 || ds[0].Loai != suco.OChoQuaLau || ds[0].LuotGuiMa != lg.Ma {
		t.Fatalf("nhân viên phải được báo: %+v", ds)
	}
}

// UC11: số chỗ trống theo khu vực, loại xe, nhóm, kèm thời điểm cập nhật.
func TestUC11_DemChoTrong(t *testing.T) {
	m := moi(t)
	tim := func(khu string, nhom odo.NhomO) control.ChoTrong {
		for _, c := range m.he.ODo.DemChoTrong() {
			if c.KhuVucMa == khu && c.Nhom == nhom {
				return c
			}
		}
		t.Fatalf("không có dòng %s/%s", khu, nhom)
		return control.ChoTrong{}
	}
	if c := tim("A", odo.NhomVangLai); c.SoChoTrong != 6 || c.SucChua != 6 {
		t.Fatalf("khu A: %+v", c)
	}
	m.dongHo.Advance(time.Minute)
	m.xeVao("30A-111.11", chung.OTo)
	m.xeVao("29B1-123.45", chung.XeMay)
	if c := tim("A", odo.NhomVangLai); c.SoChoTrong != 5 || !c.CapNhatLuc.Equal(m.dongHo.Now()) {
		t.Fatalf("khu A sau khi xe vào: %+v", c)
	}
	if c := tim("XM", odo.NhomVangLai); c.SoChoTrong != 69 {
		t.Fatalf("khu xe máy: %+v", c)
	}
	m.dongHo.Advance(time.Hour)
	ra := m.xeRa("29B1-123.45") // xe máy vãng lai: quét vé, trả tiền mặt, qua cổng
	m.quetVe(ra.LuotGui.MaVeQR)
	m.traTienMat(ra.LuotGui.Ma)
	m.quaCong()
	if c := tim("XM", odo.NhomVangLai); c.SoChoTrong != 70 {
		t.Fatalf("khu xe máy sau khi xe ra: %+v", c)
	}
}

// tongDaHoan là tổng tiền cổng thanh toán đã hoàn, cho mọi giao dịch.
func (m *moiTruong) tongDaHoan() chung.VND {
	var tong chung.VND
	for _, h := range m.cong.DaHoan {
		tong += h.SoTien
	}
	return tong
}

// PCN2: số chỗ trống đổi ngay khi cảm biến báo xe rời ô.
func TestPCN2_CapNhatChoTrong(t *testing.T) {
	m := moi(t)
	m.xeVao("30A-111.11", chung.OTo)
	_ = m.he.ODo.CamBienBao(m.ctx, "A-01", true)
	m.dongHo.Advance(3 * time.Hour)
	if err := m.he.ODo.CamBienBao(m.ctx, "A-01", false); err != nil {
		t.Fatal(err)
	}
	for _, c := range m.he.ODo.DemChoTrong() {
		if c.KhuVucMa == "A" && c.Nhom == odo.NhomVangLai && (c.SoChoTrong != 6 || !c.CapNhatLuc.Equal(m.dongHo.Now())) {
			t.Fatalf("muốn 6 chỗ, cập nhật lúc %s; nhận %+v", m.dongHo.Now().Format("15:04"), c)
		}
	}
}

// chiemOTruoc giả lập một xe trước ở quá giờ đang chiếm ô.
func (m *moiTruong) chiemOTruoc(maO string) {
	m.t.Helper()
	for _, kv := range m.he.Kho.BaiDo.KhuVuc {
		if o, ok := kv.TimO(maO); ok {
			if err := o.Gan(m.dongHo.Now()); err != nil {
				m.t.Fatal(err)
			}
			_ = o.CapNhatTrangThai(odo.SKCamBienCoXe)
			return
		}
	}
	m.t.Fatalf("không có ô %s", maO)
}

// ---------------------------------------------------------------------------
// UC09: Xe ra bãi

// NT6: ô tô vãng lai gửi 2 giờ 10 phút, tính phí 3 giờ. Đi hết UC09 luồng chính.
func TestNT6(t *testing.T) {
	m := moi(t)
	vao := m.xeVao("30A-111.11", chung.OTo)
	_ = m.he.ODo.CamBienBao(m.ctx, "A-01", true)
	m.dongHo.Advance(2*time.Hour + 10*time.Minute)
	_ = m.he.ODo.CamBienBao(m.ctx, "A-01", false) // xe rời ô trước khi tới cổng

	if kq := m.xeRa("30A-111.11"); !kq.CanQuetVe { // bước 1–2
		t.Fatal("khách vãng lai phải quét vé")
	}
	kq := m.quetVe(vao.LuotGui.MaVeQR) // bước 3–4
	if kq.Phi.ConPhaiTra != 90_000 || kq.LuotGui.TrangThai != luotgui.ChoThanhToan || kq.BarrierDaMo {
		t.Fatalf("muốn 90.000 đ, Chờ thanh toán, barrier đóng; nhận %s, %q\n%s", kq.Phi.ConPhaiTra, kq.LuotGui.TrangThai, kq.Phi)
	}
	m.traTienMat(kq.LuotGui.Ma)    // bước 5
	if m.tb.SoLanMo(congRa) != 1 { // bước 6
		t.Fatal("barrier phải mở khi tiền về")
	}
	if lg := m.quaCong(); lg.TrangThai != luotgui.HoanTat || lg.ThoiDiemRa.IsZero() { // bước 7
		t.Fatalf("muốn Hoàn tất, nhận %q", lg.TrangThai)
	}
	if m.o("A-01").TrangThai != odo.Trong {
		t.Fatal("ô phải trống")
	}
}

// NT7: vé tháng hết hạn khi xe còn trong bãi; chỉ tính giá vé lượt cho phần sau hạn.
func TestNT7(t *testing.T) {
	m := moi(t)
	v, _, err := m.he.VeThang.DangKy(m.ctx, "30A-999.99", chung.OTo, thanhtoan.TienMat)
	if err != nil {
		t.Fatal(err)
	}
	m.dongHo.Set(v.NgayHetHan.Add(-24 * time.Hour))
	if kq := m.xeVao("30A-999.99", chung.OTo); kq.LuotGui.HinhThuc != luotgui.HinhThucVeThang || kq.LuotGui.ODoMa != "A-09" {
		t.Fatalf("muốn gửi bằng vé tháng ở ô vé tháng, nhận %+v", kq.LuotGui)
	}
	m.dongHo.Set(v.NgayHetHan.Add(2*time.Hour + 30*time.Minute))
	kq := m.xeRa("30A-999.99")
	if kq.Phi.ConPhaiTra != 90_000 || kq.CanQuetVe { // 2 giờ 30 phút làm tròn 3 giờ
		t.Fatalf("muốn 90.000 đ, nhận %s\n%s", kq.Phi.ConPhaiTra, kq.Phi)
	}
}

// UC09 4b: vé tháng còn hiệu lực, phí bằng 0, barrier mở ngay.
func TestUC09_4b_VeThangConHieuLuc(t *testing.T) {
	m := moi(t)
	if _, _, err := m.he.VeThang.DangKy(m.ctx, "30A-999.99", chung.OTo, thanhtoan.TienMat); err != nil {
		t.Fatal(err)
	}
	m.xeVao("30A-999.99", chung.OTo)
	m.dongHo.Advance(5 * time.Hour)
	if kq := m.xeRa("30A-999.99"); kq.Phi.ConPhaiTra != 0 || !kq.BarrierDaMo {
		t.Fatalf("muốn mở barrier không thu tiền, nhận %+v", kq)
	}
}

// NT8: trả trước qua ứng dụng, ra cổng sau 10 phút: barrier mở, không thu thêm.
func TestNT8(t *testing.T) {
	m := moi(t)
	vao := m.xeVao("30A-111.11", chung.OTo)
	m.dongHo.Advance(2 * time.Hour)
	phi, trang, err := m.he.RaVao.TraTruoc(m.ctx, "30A-111.11")
	if err != nil || phi.ConPhaiTra != 60_000 {
		t.Fatalf("trả trước: %s, %v", phi.ConPhaiTra, err)
	}
	m.khachTra(path.Base(trang), true)
	if got := m.layLuotGui(vao.LuotGui.Ma).TrangThai; got != luotgui.DaThanhToan {
		t.Fatalf("muốn %q, nhận %q", luotgui.DaThanhToan, got)
	}

	m.dongHo.Advance(10 * time.Minute)
	m.xeRa("30A-111.11")
	kq := m.quetVe(vao.LuotGui.MaVeQR)
	if kq.Phi.ConPhaiTra != 0 || !kq.BarrierDaMo {
		t.Fatalf("muốn mở barrier, không thu thêm; nhận %s\n%s", kq.Phi.ConPhaiTra, kq.Phi)
	}
	if n := len(m.he.Kho.ThanhToan.Loc(nil)); n != 1 {
		t.Fatalf("không được tạo giao dịch mới, có %d", n)
	}
}

// QT15: quá 15 phút sau khi trả trước thì tính phần phát sinh.
func TestQT15_Qua15Phut(t *testing.T) {
	m := moi(t)
	vao := m.xeVao("30A-111.11", chung.OTo)
	m.dongHo.Advance(2 * time.Hour)
	_, trang, _ := m.he.RaVao.TraTruoc(m.ctx, "30A-111.11")
	m.khachTra(path.Base(trang), true)
	m.dongHo.Advance(20 * time.Minute)
	m.xeRa("30A-111.11")
	kq := m.quetVe(vao.LuotGui.MaVeQR)
	if kq.Phi.ConPhaiTra != 30_000 || kq.LuotGui.TrangThai != luotgui.ChoThanhToan || kq.BarrierDaMo {
		t.Fatalf("muốn thu thêm 30.000 đ, nhận %s, %q\n%s", kq.Phi.ConPhaiTra, kq.LuotGui.TrangThai, kq.Phi)
	}
}

// Khách đặt chỗ ra bãi: trừ cọc (QT6).
func TestUC09_DatCho_TruCoc(t *testing.T) {
	m := moi(t)
	dc := m.datChoDaCoc("30A-666.66", "B") // phí dự kiến 60.000 đ, cọc 18.000 đ
	m.dongHo.Set(dc.GioDen)
	m.xeVao("30A-666.66", chung.OTo)
	m.dongHo.Advance(90 * time.Minute)
	kq := m.xeRa("30A-666.66")
	if kq.Phi.ConPhaiTra != 60_000-dc.TienCoc || kq.CanQuetVe {
		t.Fatalf("muốn %s, nhận %s\n%s", 60_000-dc.TienCoc, kq.Phi.ConPhaiTra, kq.Phi)
	}
}

// UC09 4c: cọc lớn hơn phí thì hoàn phần dư, chỉ một lần.
func TestUC09_4c_HoanCocDu(t *testing.T) {
	m := moi(t)
	yc := m.yeuCau("30A-666.66", "B")
	yc.GioDiDuKien = yc.GioDen.Add(4 * time.Hour) // phí dự kiến 120.000 đ, cọc 36.000 đ
	dc, trang, err := m.he.DatCho.TaoDatCho(m.ctx, yc)
	if err != nil {
		t.Fatal(err)
	}
	m.khachTra(path.Base(trang), true)
	m.dongHo.Set(dc.GioDen)
	m.xeVao("30A-666.66", chung.OTo)
	m.dongHo.Advance(40 * time.Minute) // phí 30.000 đ

	kq := m.xeRa("30A-666.66")
	if !kq.BarrierDaMo || kq.HoanTien == nil || kq.HoanTien.SoTien != 6_000 {
		t.Fatalf("muốn hoàn 6.000 đ và mở barrier, nhận %+v", kq)
	}
	// Camera gửi lại sự kiện trước khi xe qua cổng: không hoàn lần hai.
	if kq2 := m.xeRa("30A-666.66"); kq2.HoanTien != nil || m.tongDaHoan() != 6_000 {
		t.Fatalf("hoàn hai lần: %+v, tổng %s", kq2.HoanTien, m.tongDaHoan())
	}
}

// NT9: vé QR không khớp biển số: barrier giữ đóng, nhân viên nhận cảnh báo.
func TestNT9(t *testing.T) {
	m := moi(t)
	vao := m.xeVao("30A-111.11", chung.OTo)
	m.xeVao("30A-222.22", chung.OTo)
	veKhac := m.he.Kho.LuotGui.Loc(func(l luotgui.LuotGui) bool { return l.BienSo == chung.ChuanHoaBienSo("30A-222.22") })[0].MaVeQR
	m.dongHo.Advance(time.Hour)

	m.xeRa("30A-111.11")
	kq, err := m.he.RaVao.QuetVeQR(m.ctx, congRa, veKhac)
	s := loiSuCo(t, err, suco.VeKhongKhop)
	if m.tb.SoLanMo(congRa) != 0 || kq.LuotGui.TrangThai != luotgui.SuCo {
		t.Fatalf("barrier phải giữ đóng, lượt gửi ở Sự cố; nhận %q", kq.LuotGui.TrangThai)
	}
	if ds := m.he.SuCo.DanhSachChoXuLy(); len(ds) != 1 || ds[0].Ma != s.Ma {
		t.Fatalf("nhân viên phải nhận cảnh báo: %+v", ds)
	}

	// UC12: nhân viên đối chiếu giấy tờ, xe trở lại luồng chính.
	kqr, err := m.he.SuCo.XacMinhChuXe(m.ctx, s.Ma, "NV-01", true, "Giấy đăng ký xe khớp")
	if err != nil || kqr.LuotGui.TrangThai != luotgui.ChoThanhToan || kqr.Phi.ConPhaiTra != 30_000 {
		t.Fatalf("sau xác minh: %q, %s, %v", kqr.LuotGui.TrangThai, kqr.Phi.ConPhaiTra, err)
	}
	m.traTienMat(vao.LuotGui.Ma)
	if m.tb.SoLanMo(congRa) != 1 || m.quaCong().TrangThai != luotgui.HoanTat {
		t.Fatal("xe phải ra được sau khi trả tiền")
	}
}

// UC12 3a, MF-02: không xác minh được chủ xe thì không cho ra, chuyển quản lý.
func TestUC12_3a_KhongXacMinhDuoc(t *testing.T) {
	m := moi(t)
	m.xeVao("30A-111.11", chung.OTo)
	m.xeRa("30A-111.11")
	_, err := m.he.RaVao.QuetVeQR(m.ctx, congRa, "QR-SAI")
	s := loiSuCo(t, err, suco.VeKhongKhop)
	if _, err := m.he.SuCo.XacMinhChuXe(m.ctx, s.Ma, "NV-01", false, "Không có giấy tờ xe"); err != nil {
		t.Fatal(err)
	}
	if m.laySuCo(s.Ma).TrangThai != suco.ChuyenQuanLy || m.tb.SoLanMo(congRa) != 0 {
		t.Fatal("sự cố phải chuyển quản lý, barrier giữ đóng")
	}
	if err := m.he.SuCo.QuanLyXuLyXong(m.ctx, s.Ma, "QL-01", "Chủ xe bổ sung giấy tờ"); err != nil {
		t.Fatal(err)
	}
}

// UC09 3b, QT16: mất vé, đối chiếu giấy tờ và trả phụ thu.
func TestUC09_3b_MatVe(t *testing.T) {
	m := moi(t)
	m.xeVao("30A-111.11", chung.OTo)
	m.dongHo.Advance(time.Hour)
	m.xeRa("30A-111.11")
	_, err := m.he.RaVao.BaoMatVe(m.ctx, congRa)
	s := loiSuCo(t, err, suco.MatVe)
	kq, err := m.he.SuCo.XacMinhChuXe(m.ctx, s.Ma, "NV-01", true, "Đối chiếu đăng ký xe")
	if err != nil || kq.Phi.ConPhaiTra != 30_000+200_000 || kq.Phi.PhuThu != 200_000 {
		t.Fatalf("muốn 230.000 đ gồm phụ thu 200.000 đ, nhận %s, %v\n%s", kq.Phi.ConPhaiTra, err, kq.Phi)
	}
}

// UC09 1a: camera cổng ra không đọc được biển số; tìm lượt gửi bằng vé QR.
func TestUC09_1a_TimBangVeQR(t *testing.T) {
	m := moi(t)
	vao := m.xeVao("30A-111.11", chung.OTo)
	m.dongHo.Advance(time.Hour)
	kq, err := m.he.RaVao.XeRa(m.ctx, boundary.SuKienCamera{MaCong: congRa})
	s := loiSuCo(t, err, suco.KhongDocDuocBienSo)
	if !kq.CanQuetVe {
		t.Fatal("phải mời quét vé QR")
	}
	if kq := m.quetVe(vao.LuotGui.MaVeQR); kq.LuotGui.Ma != vao.LuotGui.Ma || kq.Phi.ConPhaiTra != 30_000 {
		t.Fatalf("tìm bằng vé QR: %+v", kq)
	}
	if sc := m.laySuCo(s.Ma); sc.TrangThai != suco.DaXuLy || sc.NguoiXuLy != control.NguoiXuLyHeThong {
		t.Fatalf("sự cố phải được hệ thống đóng: %+v", sc)
	}
}

// UC09 2a: không tìm thấy lượt gửi; nhân viên tra ảnh lúc vào và gắn đúng lượt gửi.
func TestUC09_2a_KhongTimThayLuotGui(t *testing.T) {
	m := moi(t)
	if _, _, err := m.he.VeThang.DangKy(m.ctx, "30A-999.99", chung.OTo, thanhtoan.TienMat); err != nil {
		t.Fatal(err)
	}
	vao := m.xeVao("30A-999.99", chung.OTo)
	m.dongHo.Advance(time.Hour)
	_, err := m.he.RaVao.XeRa(m.ctx, boundary.SuKienCamera{MaCong: congRa, BienSo: "30A-999.98"}) // camera đọc sai
	s := loiSuCo(t, err, suco.KhongTimThayLuotGui)
	kq, err := m.he.SuCo.GanLuotGui(m.ctx, s.Ma, vao.LuotGui.Ma, "NV-01")
	if err != nil || !kq.BarrierDaMo {
		t.Fatalf("vé tháng còn hiệu lực, barrier phải mở: %+v, %v", kq, err)
	}
	if m.quaCong().TrangThai != luotgui.HoanTat {
		t.Fatal("lượt gửi phải hoàn tất")
	}
}

// UC09 6a: đã trả tiền nhưng barrier không mở; nhân viên mở bằng tay, không thu thêm.
// Lần mở được ghi nhật ký (QT17, PCN8).
func TestUC09_6a_QT17(t *testing.T) {
	m := moi(t)
	vao := m.xeVao("30A-111.11", chung.OTo)
	m.dongHo.Advance(time.Hour)
	m.xeRa("30A-111.11")
	m.quetVe(vao.LuotGui.MaVeQR)
	m.tb.LamLoiBarrier(congRa, 1)
	m.traTienMat(vao.LuotGui.Ma)

	if got := m.layLuotGui(vao.LuotGui.Ma).TrangThai; got != luotgui.SuCo {
		t.Fatalf("muốn %q, nhận %q", luotgui.SuCo, got)
	}
	ds := m.he.SuCo.DanhSachChoXuLy()
	if len(ds) != 1 || ds[0].Loai != suco.BarrierLoi {
		t.Fatalf("muốn sự cố barrier, nhận %+v", ds)
	}
	if _, err := m.he.SuCo.MoBarrierThuCong(m.ctx, congRa, "NV-01", "", ds[0].Ma, true); !errors.Is(err, suco.ErrThieuThongTinQT17) {
		t.Fatalf("QT17: thiếu lý do phải bị từ chối, nhận %v", err)
	}
	m.dongHo.Advance(30 * time.Minute) // nhân viên đến muộn: vẫn không thu thêm
	nk, err := m.he.SuCo.MoBarrierThuCong(m.ctx, congRa, "NV-01", "Motor barrier hỏng", ds[0].Ma, true)
	if err != nil || !nk.BangTay {
		t.Fatal(err)
	}
	if n := len(m.he.Kho.MoBarrier.Loc(nil)); n != 1 {
		t.Fatalf("QT17: muốn 1 bản ghi nhật ký, có %d", n)
	}
	if got := m.layLuotGui(vao.LuotGui.Ma).TrangThai; got != luotgui.DaThanhToan {
		t.Fatalf("muốn %q, nhận %q", luotgui.DaThanhToan, got)
	}
	if m.quaCong().TrangThai != luotgui.HoanTat || len(m.he.Kho.ThanhToan.Loc(nil)) != 1 {
		t.Fatal("xe ra được và không có giao dịch thu thêm")
	}
}
