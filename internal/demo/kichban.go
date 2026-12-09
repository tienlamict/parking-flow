package demo

import (
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"parking-flow/internal/boundary"
	"parking-flow/internal/control"
	"parking-flow/internal/entity/chung"
	"parking-flow/internal/entity/datcho"
	"parking-flow/internal/entity/luotgui"
	"parking-flow/internal/entity/thanhtoan"
)

// KichBan là một kịch bản demo.
type KichBan struct {
	Ten  string
	MoTa string
	chay func(p *Phien) error
}

// Chay chạy kịch bản trên một hệ thống mới và in kết quả ra out.
func (k KichBan) Chay(out io.Writer) error {
	p := MoiPhien(out)
	fmt.Fprintf(out, "=== %s: %s ===\n", k.Ten, k.MoTa)
	err := k.chay(p)
	p.XongBuoc()
	if err != nil {
		fmt.Fprintf(out, "\n✗ %v\n", err)
		return err
	}
	fmt.Fprintln(out, "\n✓ Kịch bản chạy đúng như mong đợi")
	return nil
}

// DanhSach là các kịch bản theo plan.md §11.2.
var DanhSach = []KichBan{
	{"dat-cho", "Đặt chỗ, xe vào đúng giờ, xe ra trừ cọc (UC01, UC10, UC08, UC09)", datChoDayDu},
	{"vang-lai", "Hai xe vãng lai: trả tại cổng và trả trước qua ứng dụng (NT6, NT8)", vangLai},
	{"ve-thang", "Đăng ký vé tháng, gửi xe, vé hết hạn khi xe trong bãi, gia hạn muộn (UC04, NT7, QT9)", veThang},
	{"het-han-giu-cho", "Không cọc trong 10 phút: chỗ được trả, tiền về muộn được hoàn (NT2, UC01 6b)", hetHanGiuCho},
	{"su-co", "Nhập biển số thủ công, mất vé, barrier kẹt (UC12, QT16, QT17)", suCo},
	{"dat-cho-dong-thoi", "20 tài xế cùng đặt chỗ đặt trước cuối cùng của khu B (NT1, PCN4)", datChoDongThoi},
}

// Tim tìm kịch bản theo tên.
func Tim(ten string) (KichBan, bool) {
	for _, k := range DanhSach {
		if k.Ten == ten {
			return k, true
		}
	}
	return KichBan{}, false
}

const (
	vao = "VAO-1"
	ra  = "RA-1"
)

func (p *Phien) luc(gio, phut int) {
	n := p.dongHo.Now()
	p.dongHo.Set(time.Date(n.Year(), n.Month(), n.Day(), gio, phut, 0, 0, n.Location()))
}

func (p *Phien) camera(maCong, bienSo string, loai chung.LoaiXe) boundary.SuKienCamera {
	return boundary.SuKienCamera{MaCong: maCong, BienSo: bienSo, LoaiXe: loai, Anh: maCong + "-" + p.dongHo.Now().Format("1504") + ".jpg"}
}

func (p *Phien) ghiPhi(kq luotgui.KetQuaPhi) { p.Ghi("Tính phí:\n%s", kq) }

// ---------------------------------------------------------------------------

func datChoDayDu(p *Phien) error {
	bs := "30A-123.45"
	yc := control.YeuCauDatCho{BienSo: bs, LoaiXe: chung.OTo, KhuVucMa: "B",
		GioDen: chung.Luc(2026, 12, 8, 12, 0), GioDiDuKien: chung.Luc(2026, 12, 8, 14, 0)}

	p.Buoc("UC01 bước 1–3", "Tài xế "+bs+" chọn khu B, 12:00–14:00")
	bg, err := p.he.DatCho.KiemTraKhaDung(yc)
	if err != nil {
		return err
	}
	p.Ghi("Báo giá: phí dự kiến %s, cọc %s, còn %d chỗ", bg.PhiDuKien, bg.TienCoc, bg.ChoConLai)
	p.Ghi("Chính sách: %s", bg.ChinhSachHuy)

	p.Buoc("UC01 bước 4–6", "Tài xế xác nhận, hệ thống giữ chỗ và tạo giao dịch cọc")
	dc, trang, err := p.he.DatCho.TaoDatCho(p.ctx, yc)
	if err != nil {
		return err
	}
	p.Ghi("Trang thanh toán: %s", trang)

	p.dongHo.Advance(3 * time.Minute)
	p.Buoc("UC10 bước 4–5", "Cổng thanh toán báo thành công")
	if err := p.khachTra(trang, true); err != nil {
		return err
	}

	p.luc(12, 0)
	p.Buoc("UC08 bước 1–6", "Xe tới cổng vào đúng giờ hẹn")
	kq, err := p.he.RaVao.XeVao(p.ctx, p.camera(vao, bs, chung.OTo))
	if err != nil {
		return err
	}
	p.Ghi("Hình thức gửi: %s (QT11), vị trí: %s", kq.LuotGui.HinhThuc, kq.ViTri)
	p.dongHo.Advance(2 * time.Minute)
	p.Buoc("UC08 bước 7", "Cảm biến báo ô "+kq.LuotGui.ODoMa+" có xe")
	if err := p.CamBien(kq.LuotGui.ODoMa, true); err != nil {
		return err
	}

	p.luc(13, 38)
	p.Buoc("§7.4", "Xe rời ô, cảm biến báo trống (ô độc lập với lượt gửi, MF-04)")
	if err := p.CamBien(kq.LuotGui.ODoMa, false); err != nil {
		return err
	}
	p.luc(13, 40)
	p.Buoc("UC09 bước 1–4", "Xe tới cổng ra")
	r, err := p.he.RaVao.XeRa(p.ctx, p.camera(ra, bs, chung.OTo))
	if err != nil {
		return err
	}
	p.ghiPhi(r.Phi)
	if err := Phai(r.Phi.ConPhaiTra == 60_000-dc.TienCoc, "còn phải trả %s", r.Phi.ConPhaiTra); err != nil {
		return err
	}

	p.Buoc("UC10", "Tài xế trả trực tuyến tại cổng")
	trang, err = p.he.RaVao.ThanhToan(p.ctx, r.LuotGui.Ma, thanhtoan.TrucTuyen)
	if err == nil {
		err = p.khachTra(trang, true)
	}
	if err != nil {
		return err
	}

	p.dongHo.Advance(time.Minute)
	p.Buoc("UC09 bước 7", "Camera xác nhận xe đã qua cổng")
	lg, err := p.he.RaVao.XeDaQuaCong(p.ctx, ra)
	if err != nil {
		return err
	}
	return Phai(lg.TrangThai == luotgui.HoanTat, "lượt gửi ở %q", lg.TrangThai)
}

func vangLai(p *Phien) error {
	xe1, xe2 := "30A-111.11", "51F-222.22"
	p.Buoc("UC08", "Xe "+xe1+" vào bãi")
	v1, err := p.he.RaVao.XeVao(p.ctx, p.camera(vao, xe1, chung.OTo))
	if err == nil {
		err = p.CamBien(v1.LuotGui.ODoMa, true)
	}
	if err != nil {
		return err
	}
	p.dongHo.Advance(5 * time.Minute)
	p.Buoc("UC08", "Xe "+xe2+" vào bãi")
	v2, err := p.he.RaVao.XeVao(p.ctx, p.camera(vao, xe2, chung.OTo))
	if err == nil {
		err = p.CamBien(v2.LuotGui.ODoMa, true)
	}
	if err != nil {
		return err
	}

	p.luc(10, 5)
	p.Buoc("UC09 4a", "Tài xế "+xe2+" trả trước qua ứng dụng")
	phi, trang, err := p.he.RaVao.TraTruoc(p.ctx, xe2)
	if err != nil {
		return err
	}
	p.ghiPhi(phi)
	if err := p.khachTra(trang, true); err != nil {
		return err
	}

	p.luc(10, 10)
	p.Buoc("UC09 bước 1–3", "Xe "+xe1+" rời ô, tới cổng ra sau 2 giờ 10 phút, quét vé QR")
	if err := p.CamBien(v1.LuotGui.ODoMa, false); err != nil {
		return err
	}
	if _, err := p.he.RaVao.XeRa(p.ctx, p.camera(ra, xe1, chung.OTo)); err != nil {
		return err
	}
	r, err := p.he.RaVao.QuetVeQR(p.ctx, ra, v1.LuotGui.MaVeQR)
	if err != nil {
		return err
	}
	p.ghiPhi(r.Phi)
	if err := Phai(r.Phi.ConPhaiTra == 90_000, "NT6: muốn 90.000 đ, nhận %s", r.Phi.ConPhaiTra); err != nil {
		return err
	}
	p.Buoc("UC10 2a", "Tài xế trả tiền mặt cho nhân viên")
	if _, err := p.he.RaVao.ThanhToan(p.ctx, r.LuotGui.Ma, thanhtoan.TienMat); err != nil {
		return err
	}
	p.Buoc("UC09 bước 7", "Xe qua cổng")
	if _, err := p.he.RaVao.XeDaQuaCong(p.ctx, ra); err != nil {
		return err
	}

	p.luc(10, 15)
	p.Buoc("UC09 4a", "Xe "+xe2+" tới cổng ra 10 phút sau khi trả trước (NT8)")
	if err := p.CamBien(v2.LuotGui.ODoMa, false); err != nil {
		return err
	}
	if _, err := p.he.RaVao.XeRa(p.ctx, p.camera(ra, xe2, chung.OTo)); err != nil {
		return err
	}
	r, err = p.he.RaVao.QuetVeQR(p.ctx, ra, v2.LuotGui.MaVeQR)
	if err != nil {
		return err
	}
	p.ghiPhi(r.Phi)
	if err := Phai(r.BarrierDaMo && r.Phi.ConPhaiTra == 0, "NT8: barrier phải mở, không thu thêm"); err != nil {
		return err
	}
	_, err = p.he.RaVao.XeDaQuaCong(p.ctx, ra)
	return err
}

func veThang(p *Phien) error {
	bs := "30A-999.99"
	p.Buoc("UC04", "Tài xế "+bs+" đăng ký vé tháng ô tô, trả trực tuyến")
	v, trang, err := p.he.VeThang.DangKy(p.ctx, bs, chung.OTo, thanhtoan.TrucTuyen)
	if err == nil {
		err = p.khachTra(trang, true)
	}
	if err != nil {
		return err
	}
	v, _ = p.he.Kho.VeThang.Lay(v.Ma)
	p.Ghi("Vé %s hiệu lực đến %s (QT7)", v.Ma, v.NgayHetHan.Format("02/01/2006 15:04"))

	p.luc(8, 30)
	p.Buoc("UC08", "Xe vào bãi bằng vé tháng")
	kq, err := p.he.RaVao.XeVao(p.ctx, p.camera(vao, bs, chung.OTo))
	if err != nil {
		return err
	}
	p.Ghi("Hình thức gửi: %s, vị trí: %s (ô nhóm vé tháng, QT8)", kq.LuotGui.HinhThuc, kq.ViTri)
	if err := p.CamBien(kq.LuotGui.ODoMa, true); err != nil {
		return err
	}
	p.luc(18, 0)
	p.Buoc("UC09 4b", "Xe ra, vé còn hiệu lực")
	if err := p.CamBien(kq.LuotGui.ODoMa, false); err != nil {
		return err
	}
	r, err := p.he.RaVao.XeRa(p.ctx, p.camera(ra, bs, chung.OTo))
	if err != nil {
		return err
	}
	if err := Phai(r.BarrierDaMo && r.Phi.ConPhaiTra == 0, "vé còn hiệu lực thì không thu tiền"); err != nil {
		return err
	}
	if _, err := p.he.RaVao.XeDaQuaCong(p.ctx, ra); err != nil {
		return err
	}

	p.dongHo.Set(v.NgayHetHan.Add(-24 * time.Hour))
	p.Buoc("UC08", "Một ngày trước khi vé hết hạn, xe vào bãi và ở qua đêm")
	kq, err = p.he.RaVao.XeVao(p.ctx, p.camera(vao, bs, chung.OTo))
	if err == nil {
		err = p.CamBien(kq.LuotGui.ODoMa, true)
	}
	if err != nil {
		return err
	}
	p.dongHo.Set(v.NgayHetHan.Add(time.Minute))
	p.Buoc("Bộ định thời", "Vé đến ngày hết hạn")
	if _, err := p.he.BoDinhThoi.Chay(p.ctx); err != nil {
		return err
	}
	p.dongHo.Set(v.NgayHetHan.Add(2*time.Hour + 30*time.Minute))
	p.Buoc("UC09 (NT7)", "Xe ra 2 giờ 30 phút sau khi vé hết hạn")
	if err := p.CamBien(kq.LuotGui.ODoMa, false); err != nil {
		return err
	}
	r, err = p.he.RaVao.XeRa(p.ctx, p.camera(ra, bs, chung.OTo))
	if err != nil {
		return err
	}
	p.ghiPhi(r.Phi)
	if err := Phai(r.Phi.ConPhaiTra == 90_000, "NT7: chỉ tính 3 giờ sau khi hết hạn, nhận %s", r.Phi.ConPhaiTra); err != nil {
		return err
	}
	if _, err := p.he.RaVao.ThanhToan(p.ctx, r.LuotGui.Ma, thanhtoan.TienMat); err != nil {
		return err
	}
	if _, err := p.he.RaVao.XeDaQuaCong(p.ctx, ra); err != nil {
		return err
	}

	p.dongHo.Advance(time.Hour)
	p.Buoc("UC05 (QT9)", "Gia hạn muộn tại quầy, trả tiền mặt")
	v, _, err = p.he.VeThang.GiaHan(p.ctx, v.Ma, thanhtoan.TienMat)
	if err != nil {
		return err
	}
	p.Ghi("Gia hạn muộn: 30 ngày tính từ ngày thanh toán, hết hạn mới %s", v.NgayHetHan.Format("02/01/2006 15:04"))
	return Phai(v.NgayHetHan.Equal(p.dongHo.Now().AddDate(0, 0, 30)), "QT9: hạn mới %s", v.NgayHetHan)
}

func hetHanGiuCho(p *Phien) error {
	yc := func(bs string) control.YeuCauDatCho {
		return control.YeuCauDatCho{BienSo: bs, LoaiXe: chung.OTo, KhuVucMa: "B",
			GioDen: chung.Luc(2026, 12, 8, 12, 0), GioDiDuKien: chung.Luc(2026, 12, 8, 14, 0)}
	}
	p.Buoc("UC01", "Tài xế 1 đặt chỗ đặt trước duy nhất của khu B nhưng chưa trả cọc")
	dc1, trang1, err := p.he.DatCho.TaoDatCho(p.ctx, yc("30A-100.01"))
	if err != nil {
		return err
	}

	p.dongHo.Advance(5 * time.Minute)
	p.Buoc("UC01 2a", "Tài xế 2 đặt cùng khung giờ")
	_, _, err = p.he.DatCho.TaoDatCho(p.ctx, yc("30A-200.02"))
	p.Ghi("Bị từ chối: %v", err)
	if err := Phai(errors.Is(err, control.ErrHetChoDatTruoc), "muốn hết chỗ, nhận %v", err); err != nil {
		return err
	}

	p.dongHo.Advance(6 * time.Minute)
	p.Buoc("NT2 (TK-09)", "11 phút sau, bộ định thời chưa chạy; tài xế 2 thử lại")
	_, trang2, err := p.he.DatCho.TaoDatCho(p.ctx, yc("30A-200.02"))
	if err != nil {
		return err
	}
	p.Ghi("Đặt được: đặt chỗ chưa cọc quá 10 phút không còn giữ chỗ, kể cả khi chưa đổi trạng thái")
	if err := p.khachTra(trang2, true); err != nil {
		return err
	}

	p.Buoc("UC03", "Bộ định thời chạy")
	if _, err := p.he.BoDinhThoi.Chay(p.ctx); err != nil {
		return err
	}

	p.dongHo.Advance(time.Minute)
	p.Buoc("UC01 6b", "Tiền cọc của tài xế 1 về muộn")
	if err := p.khachTra(trang1, true); err != nil {
		return err
	}
	dc1, _ = p.he.Kho.DatCho.Lay(dc1.Ma)
	return Phai(dc1.TrangThai == datcho.HetHan && len(p.cong.DaHoan) == 1, "đặt chỗ 1 ở %q, %d lần hoàn", dc1.TrangThai, len(p.cong.DaHoan))
}

func suCo(p *Phien) error {
	bs := "30A-555.55"
	p.Buoc("UC08 1a", "Camera cổng vào không đọc được biển số")
	_, err := p.he.RaVao.XeVao(p.ctx, p.camera(vao, "", chung.OTo))
	if err := Phai(errors.Is(err, control.ErrCanNhanVien), "muốn chờ nhân viên, nhận %v", err); err != nil {
		return err
	}
	p.Buoc("UC12 (PCN9)", "Nhân viên mở sự cố, nhập biển số")
	ds := p.he.SuCo.DanhSachChoXuLy()
	kq, err := p.he.SuCo.NhapBienSo(p.ctx, ds[0].Ma, bs, chung.OTo, "NV-01")
	if err != nil {
		return err
	}
	p.Ghi("Xe tiếp tục vào bãi: %s", kq.Vao.ViTri)
	if err := p.CamBien(kq.Vao.LuotGui.ODoMa, true); err != nil {
		return err
	}

	p.luc(10, 0)
	p.Buoc("UC09 3b", "Xe tới cổng ra, tài xế báo mất vé")
	if err := p.CamBien(kq.Vao.LuotGui.ODoMa, false); err != nil {
		return err
	}
	if _, err := p.he.RaVao.XeRa(p.ctx, p.camera(ra, bs, chung.OTo)); err != nil {
		return err
	}
	_, err = p.he.RaVao.BaoMatVe(p.ctx, ra)
	var loi *control.LoiSuCo
	if !errors.As(err, &loi) {
		return fmt.Errorf("muốn sự cố mất vé, nhận %v", err)
	}
	p.Buoc("UC12 (QT16)", "Nhân viên đối chiếu giấy tờ xe")
	r, err := p.he.SuCo.XacMinhChuXe(p.ctx, loi.SuCo.Ma, "NV-01", true, "Đăng ký xe khớp biển số")
	if err != nil {
		return err
	}
	p.ghiPhi(r.Phi)
	if err := Phai(r.Phi.ConPhaiTra == 60_000+200_000, "phụ thu QT16: nhận %s", r.Phi.ConPhaiTra); err != nil {
		return err
	}

	p.tb.LamLoiBarrier(ra, 1)
	p.Buoc("UC09 6a", "Tài xế trả tiền mặt nhưng barrier kẹt")
	if _, err := p.he.RaVao.ThanhToan(p.ctx, r.LuotGui.Ma, thanhtoan.TienMat); err != nil {
		return err
	}
	ds = p.he.SuCo.DanhSachChoXuLy()
	p.dongHo.Advance(4 * time.Minute)
	p.Buoc("UC12 (QT17)", "Nhân viên mở barrier bằng tay, nhập lý do")
	if _, err := p.he.SuCo.MoBarrierThuCong(p.ctx, ra, "NV-01", "Motor barrier kẹt", ds[0].Ma, true); err != nil {
		return err
	}
	p.Buoc("UC09 bước 7", "Xe qua cổng, không thu thêm tiền")
	lg, err := p.he.RaVao.XeDaQuaCong(p.ctx, ra)
	if err != nil {
		return err
	}
	return Phai(lg.TrangThai == luotgui.HoanTat && len(p.he.Kho.ThanhToan.Loc(nil)) == 1, "6a: không được thu thêm")
}

func datChoDongThoi(p *Phien) error {
	p.Buoc("NT1, PCN4", "20 tài xế cùng bấm đặt chỗ đặt trước duy nhất của khu B, 12:00–14:00")
	var (
		wg                sync.WaitGroup
		mu                sync.Mutex
		thanhCong, hetCho int
	)
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, err := p.he.DatCho.TaoDatCho(p.ctx, control.YeuCauDatCho{
				BienSo: fmt.Sprintf("30A-%03d.00", i), LoaiXe: chung.OTo, KhuVucMa: "B",
				GioDen: chung.Luc(2026, 12, 8, 12, 0), GioDiDuKien: chung.Luc(2026, 12, 8, 14, 0),
			})
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				thanhCong++
			case errors.Is(err, control.ErrHetChoDatTruoc):
				hetCho++
			}
		}()
	}
	wg.Wait()
	p.Ghi("Kết quả: %d người giữ được chỗ, %d người nhận thông báo hết chỗ (gợi ý khu A)", thanhCong, hetCho)
	p.Ghi("Lý do: kiểm tra và giữ chỗ chạy trong khóa \"khuvuc:B\" (TK-11)")
	return Phai(thanhCong == 1 && hetCho == 19, "muốn 1 thành công, 19 hết chỗ")
}
