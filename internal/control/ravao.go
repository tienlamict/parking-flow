package control

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"parking-flow/internal/boundary"
	"parking-flow/internal/entity/baido"
	"parking-flow/internal/entity/banggia"
	"parking-flow/internal/entity/chung"
	"parking-flow/internal/entity/datcho"
	"parking-flow/internal/entity/luotgui"
	"parking-flow/internal/entity/odo"
	"parking-flow/internal/entity/suco"
	"parking-flow/internal/entity/thanhtoan"
	"parking-flow/internal/entity/vethang"
	"parking-flow/internal/repository"
)

var (
	// ErrCanNhanVien: luồng dừng lại, barrier giữ đóng, chờ nhân viên (UC12).
	ErrCanNhanVien = errors.New("cần nhân viên xử lý")
	// ErrBaiDay: UC08 3a, và UC08 3b khi không còn ô nào.
	ErrBaiDay = errors.New("bãi đầy")
	// ErrDenSomHetCho: QT12, xe đặt chỗ đến sớm khi nhóm ô đặt trước không còn trống (MF-16).
	ErrDenSomHetCho     = errors.New("xe đến sớm hơn giờ hẹn nhưng nhóm ô đặt trước không còn trống (QT12)")
	ErrKhongCoXeTaiCong = errors.New("không có xe đang chờ ở cổng")
)

// LoiSuCo báo luồng ra vào dừng vì một sự cố đã được ghi nhận và chuyển cho
// nhân viên. errors.Is(err, ErrCanNhanVien) đúng với lỗi này.
type LoiSuCo struct{ SuCo suco.SuCo }

func (e *LoiSuCo) Error() string {
	return fmt.Sprintf("sự cố %s tại %s: %s", e.SuCo.Ma, e.SuCo.MaCong, e.SuCo.Loai)
}

func (e *LoiSuCo) Is(target error) bool { return target == ErrCanNhanVien }

// KetQuaVao là những gì cổng vào hiển thị cho tài xế (UC08 bước 5).
type KetQuaVao struct {
	LuotGui  luotgui.LuotGui
	ViTri    string
	ThongBao []string
}

// KetQuaRa là trạng thái của xe ở cổng ra sau mỗi bước của UC09.
type KetQuaRa struct {
	LuotGui luotgui.LuotGui
	Phi     luotgui.KetQuaPhi
	// CanQuetVe: khách vãng lai phải quét vé QR trước khi tính phí (UC09 bước 3).
	CanQuetVe   bool
	BarrierDaMo bool
	// HoanTien: yêu cầu hoàn phần cọc dư, nếu có (UC09 4c).
	HoanTien *thanhtoan.YeuCauHoanTien
}

// DieuKhienRaVao là "Điều khiển ra vào" trong biểu đồ tuần tự §8.2, §8.3.
// Hiện thực UC08 và UC09; các bước cần nhân viên chuyển sang DieuKhienSuCo.
//
// Thứ tự khóa: "bienso:<bs>" → "luotgui:<mã>" → "khuvuc:<mã>". Không gọi cổng
// thanh toán khi đang giữ khóa khu vực (TK-11).
type DieuKhienRaVao struct {
	kho   *repository.Kho
	clock boundary.Clock
	tb    boundary.ThietBiCong
	tt    *DieuKhienThanhToan
	dc    *DieuKhienDatCho
	odo   *QuanLyODo
	sc    *DieuKhienSuCo
	ma    *SinhMa

	mu sync.Mutex
	// xeTaiCong: xe nào đang dừng ở cổng ra nào, để khi tiền về hoặc nhân
	// viên xử lý xong thì mở đúng barrier (TK-14).
	xeTaiCong map[string]string
}

func NewDieuKhienRaVao(kho *repository.Kho, clock boundary.Clock, tb boundary.ThietBiCong, tt *DieuKhienThanhToan,
	dc *DieuKhienDatCho, qlo *QuanLyODo, sc *DieuKhienSuCo, ma *SinhMa) *DieuKhienRaVao {
	d := &DieuKhienRaVao{kho: kho, clock: clock, tb: tb, tt: tt, dc: dc, odo: qlo, sc: sc, ma: ma, xeTaiCong: map[string]string{}}
	tt.DangKyXuLy(thanhtoan.LoaiPhiGui, d.khiDaTraPhiGui)
	return d
}

// ---------------------------------------------------------------------------
// UC08: Xe vào bãi

// XeVao xử lý sự kiện camera cổng vào (UC08 bước 1–6).
func (d *DieuKhienRaVao) XeVao(ctx context.Context, sk boundary.SuKienCamera) (KetQuaVao, error) {
	if strings.TrimSpace(sk.BienSo) == "" { // 1a
		d.tb.HienThi(sk.MaCong, "Không đọc được biển số, vui lòng chờ nhân viên")
		return KetQuaVao{}, d.sc.tao(suco.SuCo{
			Loai: suco.KhongDocDuocBienSo, Chieu: suco.CongVao, MaCong: sk.MaCong, MoTa: "Ảnh: " + sk.Anh,
		})
	}
	bs := chung.ChuanHoaBienSo(sk.BienSo)
	// Khóa theo biển số: hai sự kiện camera cho cùng một xe không tạo hai lượt gửi.
	moKhoa := d.kho.Khoa.Khoa("bienso:" + bs)
	defer moKhoa()
	now := d.clock.Now()

	if cu, ok := d.luotGuiDangMo(bs); ok { // 2b
		d.tb.HienThi(sk.MaCong, "Xe đang có lượt gửi chưa kết thúc, vui lòng chờ nhân viên")
		return KetQuaVao{}, d.sc.tao(suco.SuCo{
			Loai: suco.LuotGuiChuaKetThuc, Chieu: suco.CongVao, MaCong: sk.MaCong, BienSo: bs, LuotGuiMa: cu.Ma,
			MoTa: fmt.Sprintf("Lượt gửi %s vào lúc %s chưa hoàn tất", cu.Ma, cu.ThoiDiemVao.Format("02/01 15:04")),
		})
	}

	bg, err := banggia.ChonBangGia(d.kho.BangGia.Loc(nil), sk.LoaiXe, now) // QT14
	if err != nil {
		return KetQuaVao{}, err
	}
	lg := luotgui.LuotGui{Ma: d.ma.Moi("LG"), BienSo: bs, LoaiXe: sk.LoaiXe, ThoiDiemVao: now, BangGiaMa: bg.Ma}

	// QT11: đặt chỗ, rồi vé tháng, rồi vãng lai.
	if dc, ok := d.timDatCho(bs, now); ok && sk.LoaiXe == chung.OTo {
		return d.vaoTheoDatCho(ctx, sk, lg, dc, now)
	}
	var kq KetQuaVao
	nhom := []odo.NhomO{odo.NhomVangLai}
	if v, ok := d.timVeThang(bs, sk.LoaiXe); ok {
		if v.ConHieuLuc(now) {
			lg.HinhThuc, lg.VeThangMa = luotgui.HinhThucVeThang, v.Ma
			// QT8: vé tháng không giữ ô cố định; hết chỗ vé tháng thì dùng chỗ vãng lai.
			nhom = []odo.NhomO{odo.NhomVeThang, odo.NhomVangLai}
		} else { // 2a
			kq.ThongBao = append(kq.ThongBao, fmt.Sprintf("Vé tháng %s %s: tính phí như khách vãng lai", v.Ma, lyDoVeKhongDung(v, now)))
		}
	}
	if lg.HinhThuc == "" {
		lg.HinhThuc, lg.MaVeQR = luotgui.HinhThucVangLai, d.ma.Moi("QR")
	}
	moi, err := d.chiemCho(lg, d.cacKhu(sk.LoaiXe, ""), nhom, now) // bước 3–4
	if errors.Is(err, ErrBaiDay) {                                 // 3a
		d.tb.HienThi(sk.MaCong, "Bãi đầy")
	}
	if err != nil {
		return kq, err
	}
	return d.moCongVao(ctx, sk, moi, kq)
}

// vaoTheoDatCho là nhánh "Có đặt chỗ" của UC08, gồm QT12 và ngoại lệ 3b.
func (d *DieuKhienRaVao) vaoTheoDatCho(ctx context.Context, sk boundary.SuKienCamera, lg luotgui.LuotGui, dc datcho.DatCho, now time.Time) (KetQuaVao, error) {
	var kq KetQuaVao
	kv, ok := d.kho.BaiDo.TimKhuVuc(dc.KhuVucMa)
	if !ok {
		return kq, fmt.Errorf("khu vực %q: %w", dc.KhuVucMa, repository.ErrKhongTimThay)
	}
	lg.HinhThuc, lg.DatChoMa = luotgui.HinhThucDatCho, dc.Ma

	moKhoa := d.kho.Khoa.Khoa(khoaKhuVuc(kv.Ma))
	moi, err := d.chiemChoTrongKhu(lg, kv, odo.NhomDatTruoc, now)
	moKhoa()

	if errors.Is(err, baido.ErrHetCho) {
		if dc.DenSom(now) { // QT12, MF-16
			d.tb.HienThi(sk.MaCong, fmt.Sprintf("Chưa đến giờ hẹn %s và nhóm ô đặt trước đã đầy", dc.GioDen.Format("15:04")))
			return kq, ErrDenSomHetCho
		}
		// 3b: gán ô vãng lai, ưu tiên khu đã đặt.
		moi, err = d.chiemCho(lg, d.cacKhu(chung.OTo, kv.Ma), []odo.NhomO{odo.NhomVangLai}, now)
		if errors.Is(err, ErrBaiDay) {
			yc, e := d.dc.HuyDoHetCho(ctx, dc.Ma)
			if e != nil {
				return kq, errors.Join(err, e)
			}
			d.tb.HienThi(sk.MaCong, fmt.Sprintf("Bãi đầy. Đặt chỗ %s đã được hủy và hoàn %s", dc.Ma, yc.SoTien))
			return kq, fmt.Errorf("%w: đã hủy đặt chỗ %s và hoàn toàn bộ cọc %s (UC08 3b)", ErrBaiDay, dc.Ma, yc.SoTien)
		}
		if err == nil {
			kq.ThongBao = append(kq.ThongBao, "Nhóm ô đặt trước đã đầy, xe được gán ô vãng lai (UC08 3b)")
		}
	}
	if err != nil {
		return kq, err
	}
	if err := d.dc.NhanCho(dc.Ma); err != nil { // §8.2 "Chuyển sang Đã nhận chỗ"
		return kq, err
	}
	return d.moCongVao(ctx, sk, moi, kq)
}

// chiemCho thử lần lượt từng nhóm, trong mỗi nhóm thử từng khu. Mỗi khu được
// khóa riêng, không giữ hai khóa khu vực cùng lúc.
func (d *DieuKhienRaVao) chiemCho(lg luotgui.LuotGui, cacKhu []*baido.KhuVuc, nhom []odo.NhomO, now time.Time) (luotgui.LuotGui, error) {
	for _, n := range nhom {
		for _, kv := range cacKhu {
			moKhoa := d.kho.Khoa.Khoa(khoaKhuVuc(kv.Ma))
			moi, err := d.chiemChoTrongKhu(lg, kv, n, now)
			moKhoa()
			if !errors.Is(err, baido.ErrHetCho) {
				return moi, err
			}
		}
	}
	return luotgui.LuotGui{}, fmt.Errorf("%w cho %s", ErrBaiDay, lg.LoaiXe)
}

// chiemChoTrongKhu là UC08 bước 3–4 trong một khu: tìm chỗ, gán ô (ô tô) hoặc
// tính thêm một xe (xe máy), và tạo lượt gửi. Phải gọi khi đang giữ khóa khu.
func (d *DieuKhienRaVao) chiemChoTrongKhu(lg luotgui.LuotGui, kv *baido.KhuVuc, nhom odo.NhomO, now time.Time) (luotgui.LuotGui, error) {
	lg.KhuVucMa, lg.NhomO = kv.Ma, nhom
	var o *odo.ODo
	if kv.LoaiXe == chung.OTo {
		var err error
		if o, err = kv.TimOTrong(nhom); err != nil {
			return luotgui.LuotGui{}, err
		}
		lg.ODoMa = o.Ma
	} else if kv.DemChoTrong(nhom) <= 0 {
		return luotgui.LuotGui{}, baido.ErrHetCho
	}
	moi, err := luotgui.Moi(lg) // kiểm tra ràng buộc §6.2 trước khi đổi ô
	if err != nil {
		return luotgui.LuotGui{}, err
	}
	if o != nil {
		err = o.Gan(now)
	} else {
		err = kv.NhanXeMay(nhom)
	}
	if err == nil {
		err = d.kho.LuotGui.Them(*moi)
	}
	if err != nil {
		return luotgui.LuotGui{}, err
	}
	d.odo.daCapNhat(kv.Ma, now)
	return *moi, nil
}

// moCongVao là UC08 bước 5–6.
func (d *DieuKhienRaVao) moCongVao(ctx context.Context, sk boundary.SuKienCamera, lg luotgui.LuotGui, kq KetQuaVao) (KetQuaVao, error) {
	kq.LuotGui, kq.ViTri = lg, d.viTri(lg)
	for _, tb := range kq.ThongBao {
		d.tb.HienThi(sk.MaCong, tb)
	}
	d.tb.HienThi(sk.MaCong, "Mời vào: "+kq.ViTri)
	if lg.MaVeQR != "" {
		d.tb.InVeQR(sk.MaCong, lg.MaVeQR)
	}
	if err := d.tb.MoBarrier(ctx, sk.MaCong); err != nil { // 6a
		return kq, d.sc.tao(suco.SuCo{
			Loai: suco.BarrierLoi, Chieu: suco.CongVao, MaCong: sk.MaCong, BienSo: lg.BienSo, LuotGuiMa: lg.Ma, MoTa: err.Error(),
		})
	}
	return kq, nil
}

// ---------------------------------------------------------------------------
// UC09: Xe ra bãi

// XeRa xử lý sự kiện camera cổng ra (UC09 bước 1–2). Khách vãng lai được yêu
// cầu quét vé; các trường hợp khác tính phí ngay.
func (d *DieuKhienRaVao) XeRa(ctx context.Context, sk boundary.SuKienCamera) (KetQuaRa, error) {
	if strings.TrimSpace(sk.BienSo) == "" { // 1a
		d.tb.HienThi(sk.MaCong, "Không đọc được biển số: mời quét vé QR hoặc chờ nhân viên")
		return KetQuaRa{CanQuetVe: true}, d.sc.tao(suco.SuCo{
			Loai: suco.KhongDocDuocBienSo, Chieu: suco.CongRa, MaCong: sk.MaCong, MoTa: "Ảnh: " + sk.Anh,
		})
	}
	bs := chung.ChuanHoaBienSo(sk.BienSo)
	lg, ok := d.luotGuiDangMo(bs)
	if !ok { // 2a
		d.tb.HienThi(sk.MaCong, "Không tìm thấy lượt gửi, vui lòng chờ nhân viên")
		return KetQuaRa{}, d.sc.tao(suco.SuCo{
			Loai: suco.KhongTimThayLuotGui, Chieu: suco.CongRa, MaCong: sk.MaCong, BienSo: bs, MoTa: "Ảnh: " + sk.Anh,
		})
	}
	d.datXeTaiCong(sk.MaCong, lg.Ma)
	if lg.TrangThai == luotgui.SuCo {
		d.tb.HienThi(sk.MaCong, "Lượt gửi đang có sự cố, vui lòng chờ nhân viên")
		return KetQuaRa{LuotGui: lg}, fmt.Errorf("lượt gửi %s: %w", lg.Ma, ErrCanNhanVien)
	}
	if lg.HinhThuc == luotgui.HinhThucVangLai { // bước 3
		d.tb.HienThi(sk.MaCong, "Mời quét vé QR")
		return KetQuaRa{LuotGui: lg, CanQuetVe: true}, nil
	}
	return d.tinhPhiTaiCong(ctx, sk.MaCong, lg.Ma, false)
}

// QuetVeQR là UC09 bước 3: đối chiếu vé với biển số. Nếu camera không đọc
// được biển số, vé QR được dùng để tìm lượt gửi (1a).
func (d *DieuKhienRaVao) QuetVeQR(ctx context.Context, maCong, maVe string) (KetQuaRa, error) {
	maLG := d.xeOCong(maCong)
	if maLG == "" { // 1a
		ds := d.kho.LuotGui.Loc(func(l luotgui.LuotGui) bool { return l.MaVeQR == maVe && !l.DaKetThuc() })
		if len(ds) == 0 {
			d.tb.HienThi(maCong, "Vé không hợp lệ, vui lòng chờ nhân viên")
			return KetQuaRa{}, d.sc.tao(suco.SuCo{
				Loai: suco.KhongTimThayLuotGui, Chieu: suco.CongRa, MaCong: maCong, MoTa: "Vé QR " + maVe,
			})
		}
		d.datXeTaiCong(maCong, ds[0].Ma)
		d.sc.dongTuDong(maCong, suco.KhongDocDuocBienSo, "Tìm thấy lượt gửi "+ds[0].Ma+" bằng vé QR (UC09 1a)")
		return d.tinhPhiTaiCong(ctx, maCong, ds[0].Ma, false)
	}

	lg, err := d.kho.LuotGui.Lay(maLG)
	if err != nil {
		return KetQuaRa{}, err
	}
	if !lg.DoiChieuVeQR(maVe) { // 3a, NT9
		lg, err = d.doiTrangThai(maLG, (*luotgui.LuotGui).BaoVeKhongKhop)
		if err != nil {
			return KetQuaRa{LuotGui: lg}, err
		}
		d.tb.HienThi(maCong, "Vé không khớp biển số, vui lòng chờ nhân viên")
		return KetQuaRa{LuotGui: lg}, d.sc.tao(suco.SuCo{
			Loai: suco.VeKhongKhop, Chieu: suco.CongRa, MaCong: maCong, BienSo: lg.BienSo, LuotGuiMa: lg.Ma,
			MoTa: fmt.Sprintf("Vé quét %q, vé của lượt gửi %q", maVe, lg.MaVeQR),
		})
	}
	return d.tinhPhiTaiCong(ctx, maCong, maLG, false)
}

// BaoMatVe là UC09 3b: tài xế báo mất vé ở cổng ra.
func (d *DieuKhienRaVao) BaoMatVe(ctx context.Context, maCong string) (KetQuaRa, error) {
	maLG := d.xeOCong(maCong)
	if maLG == "" {
		return KetQuaRa{}, fmt.Errorf("cổng %s: %w", maCong, ErrKhongCoXeTaiCong)
	}
	lg, err := d.doiTrangThai(maLG, (*luotgui.LuotGui).BaoMatVe)
	if err != nil {
		return KetQuaRa{LuotGui: lg}, err
	}
	d.tb.HienThi(maCong, "Mất vé: vui lòng xuất trình giấy tờ xe cho nhân viên")
	return KetQuaRa{LuotGui: lg}, d.sc.tao(suco.SuCo{
		Loai: suco.MatVe, Chieu: suco.CongRa, MaCong: maCong, BienSo: lg.BienSo, LuotGuiMa: lg.Ma,
	})
}

// XemPhi cho tài xế xem phí hiện tại trên ứng dụng. Không đổi trạng thái.
func (d *DieuKhienRaVao) XemPhi(bienSo string) (luotgui.KetQuaPhi, error) {
	lg, ok := d.luotGuiDangMo(chung.ChuanHoaBienSo(bienSo))
	if !ok {
		return luotgui.KetQuaPhi{}, fmt.Errorf("biển số %s không có lượt gửi: %w", bienSo, repository.ErrKhongTimThay)
	}
	dv, err := d.dauVao(lg, d.clock.Now())
	if err != nil {
		return luotgui.KetQuaPhi{}, err
	}
	return lg.TinhPhi(dv), nil
}

// TraTruoc là UC09 4a: tài xế trả trước qua ứng dụng khi xe còn trong bãi.
// Trả về trang thanh toán; rỗng nếu không còn gì phải trả.
func (d *DieuKhienRaVao) TraTruoc(ctx context.Context, bienSo string) (luotgui.KetQuaPhi, string, error) {
	lg, ok := d.luotGuiDangMo(chung.ChuanHoaBienSo(bienSo))
	if !ok {
		return luotgui.KetQuaPhi{}, "", fmt.Errorf("biển số %s không có lượt gửi: %w", bienSo, repository.ErrKhongTimThay)
	}
	lg, kq, err := d.capNhatPhi(ctx, lg.Ma, (*luotgui.LuotGui).GhiNhanPhi, false)
	if err != nil || kq.ConPhaiTra == 0 {
		return kq.KetQuaPhi, "", err
	}
	_, trang, err := d.tt.TaoGiaoDichTrucTuyen(ctx, khoanPhiGui(lg, kq.KetQuaPhi))
	return kq.KetQuaPhi, trang, err
}

// ThanhToan là UC10 cho lượt gửi "Chờ thanh toán", tại cổng hoặc trên ứng
// dụng. Tiền mặt (5a) được ghi nhận ngay; trực tuyến trả về trang thanh toán.
// Khi tiền về, barrier mở nếu xe đang ở cổng.
func (d *DieuKhienRaVao) ThanhToan(ctx context.Context, maLuotGui string, pt thanhtoan.PhuongThuc) (string, error) {
	lg, err := d.kho.LuotGui.Lay(maLuotGui)
	if err != nil {
		return "", err
	}
	if lg.TrangThai != luotgui.ChoThanhToan {
		return "", fmt.Errorf("lượt gửi %s ở %q, không có khoản chờ thanh toán", lg.Ma, lg.TrangThai)
	}
	dv, err := d.dauVao(lg, d.clock.Now())
	if err != nil {
		return "", err
	}
	k := khoanPhiGui(lg, lg.TinhPhi(dv))
	if pt == thanhtoan.TienMat {
		_, err := d.tt.ThuTienMat(ctx, k)
		return "", err
	}
	_, trang, err := d.tt.TaoGiaoDichTrucTuyen(ctx, k)
	return trang, err
}

// XeDaQuaCong là UC09 bước 7: camera cổng ra xác nhận xe đã đi qua.
func (d *DieuKhienRaVao) XeDaQuaCong(ctx context.Context, maCong string) (luotgui.LuotGui, error) {
	maLG := d.xeOCong(maCong)
	if maLG == "" {
		return luotgui.LuotGui{}, fmt.Errorf("cổng %s: %w", maCong, ErrKhongCoXeTaiCong)
	}
	now := d.clock.Now()
	moKhoa := d.kho.Khoa.Khoa("luotgui:" + maLG)
	defer moKhoa()
	lg, err := d.kho.LuotGui.Lay(maLG)
	if err == nil {
		err = lg.HoanTat(now)
	}
	if err == nil {
		err = d.kho.LuotGui.Luu(lg)
	}
	if err != nil {
		return lg, err
	}
	// Xe máy không có cảm biến ô: trả chỗ khi xe qua cổng. Ô tô trả ô khi cảm
	// biến báo trống, độc lập với lượt gửi (MF-04).
	if kv, ok := d.kho.BaiDo.TimKhuVuc(lg.KhuVucMa); ok && kv.LoaiXe == chung.XeMay {
		mo := d.kho.Khoa.Khoa(khoaKhuVuc(kv.Ma))
		kv.TraXeMay(lg.NhomO)
		d.odo.daCapNhat(kv.Ma, now)
		mo()
	}
	d.xoaXeTaiCong(maCong)
	return lg, nil
}

// tinhPhiTaiCong là UC09 bước 4–6 ở cổng ra.
func (d *DieuKhienRaVao) tinhPhiTaiCong(ctx context.Context, maCong, maLG string, sauSuCo bool) (KetQuaRa, error) {
	apDung := (*luotgui.LuotGui).GhiNhanPhi
	if sauSuCo {
		apDung = (*luotgui.LuotGui).KetThucSuCo // UC12 bước 4
	}
	lg, kq, err := d.capNhatPhi(ctx, maLG, apDung, true)
	kqr := KetQuaRa{LuotGui: lg, Phi: kq.KetQuaPhi, HoanTien: kq.yeuCauHoan}
	if err != nil {
		return kqr, err
	}
	if lg.TrangThai != luotgui.DaThanhToan { // bước 5
		d.tb.HienThi(maCong, fmt.Sprintf("Phí gửi xe còn phải trả: %s. Mời thanh toán", kq.ConPhaiTra))
		return kqr, nil
	}
	return d.moCongRa(ctx, maCong, kqr)
}

// moCongRa là UC09 bước 6 và ngoại lệ 6a.
func (d *DieuKhienRaVao) moCongRa(ctx context.Context, maCong string, kqr KetQuaRa) (KetQuaRa, error) {
	if err := d.tb.MoBarrier(ctx, maCong); err != nil { // 6a
		lg, e := d.doiTrangThai(kqr.LuotGui.Ma, (*luotgui.LuotGui).BaoBarrierKhongMo)
		kqr.LuotGui = lg
		if e != nil {
			return kqr, errors.Join(err, e)
		}
		d.tb.HienThi(maCong, "Barrier không mở, vui lòng chờ nhân viên")
		return kqr, d.sc.tao(suco.SuCo{
			Loai: suco.BarrierLoi, Chieu: suco.CongRa, MaCong: maCong, BienSo: lg.BienSo, LuotGuiMa: lg.Ma, MoTa: err.Error(),
		})
	}
	kqr.BarrierDaMo = true
	d.tb.HienThi(maCong, "Mời ra. Hẹn gặp lại")
	return kqr, nil
}

// ketQuaPhiCoHoan gắn yêu cầu hoàn tiền (4c) vào kết quả tính phí.
type ketQuaPhiCoHoan struct {
	luotgui.KetQuaPhi
	yeuCauHoan *thanhtoan.YeuCauHoanTien
}

// capNhatPhi tính phí, áp kết quả lên lượt gửi và lưu, trong khóa của lượt gửi.
// Nếu taiCong, phí là cuối cùng nên phần cọc dư được hoàn ngay (4c); hoàn trong
// khóa để hai lần tính phí không hoàn hai lần.
func (d *DieuKhienRaVao) capNhatPhi(ctx context.Context, maLG string, apDung func(*luotgui.LuotGui, luotgui.KetQuaPhi) error, taiCong bool) (luotgui.LuotGui, ketQuaPhiCoHoan, error) {
	moKhoa := d.kho.Khoa.Khoa("luotgui:" + maLG)
	defer moKhoa()
	var kq ketQuaPhiCoHoan
	lg, err := d.kho.LuotGui.Lay(maLG)
	if err != nil {
		return lg, kq, err
	}
	dv, err := d.dauVao(lg, d.clock.Now())
	if err != nil {
		return lg, kq, err
	}
	kq.KetQuaPhi = lg.TinhPhi(dv)
	if err := apDung(&lg, kq.KetQuaPhi); err != nil {
		return lg, kq, err
	}
	if err := d.kho.LuotGui.Luu(lg); err != nil {
		return lg, kq, err
	}
	if taiCong && kq.HoanLai > 0 && lg.DatChoMa != "" { // 4c
		yc, err := d.dc.hoanCoc(ctx, lg.DatChoMa, kq.HoanLai, "UC09 4c: tiền cọc lớn hơn phí gửi (QT6)")
		if err != nil {
			return lg, kq, err
		}
		kq.yeuCauHoan = &yc
	}
	return lg, kq, nil
}

// dauVao thu thập dữ liệu tính phí từ các đối tượng liên quan (§8.3).
// Tiền cọc và tiền đã trả là số thực nhận: đã trừ các khoản đã hoàn.
func (d *DieuKhienRaVao) dauVao(lg luotgui.LuotGui, now time.Time) (luotgui.DauVaoTinhPhi, error) {
	bg, err := d.kho.BangGia.Lay(lg.BangGiaMa)
	if err != nil {
		return luotgui.DauVaoTinhPhi{}, err
	}
	dv := luotgui.DauVaoTinhPhi{ThoiDiem: now, BangGia: bg}
	if lg.VeThangMa != "" {
		v, err := d.kho.VeThang.Lay(lg.VeThangMa)
		if err != nil {
			return dv, err
		}
		dv.VeThangHetHan = v.NgayHetHan
	}
	if lg.DatChoMa != "" {
		dv.TienCoc = d.tt.TienThucNhan(thanhtoan.LoaiTienCoc, lg.DatChoMa)
	}
	dv.DaTra = d.tt.TienThucNhan(thanhtoan.LoaiPhiGui, lg.Ma)
	for _, gd := range d.tt.GiaoDichThanhCong(thanhtoan.LoaiPhiGui, lg.Ma) {
		if gd.ThoiDiem.After(dv.ThanhToanGanNhat) {
			dv.ThanhToanGanNhat = gd.ThoiDiem
		}
	}
	return dv, nil
}

// khiDaTraPhiGui được gọi khi giao dịch phí gửi thành công (UC10 → UC09 bước 6).
func (d *DieuKhienRaVao) khiDaTraPhiGui(ctx context.Context, gd thanhtoan.ThanhToan) error {
	moKhoa := d.kho.Khoa.Khoa("luotgui:" + gd.LuotGuiMa)
	lg, err := d.kho.LuotGui.Lay(gd.LuotGuiMa)
	if err != nil {
		moKhoa()
		return err
	}
	dv, err := d.dauVao(lg, d.clock.Now())
	if err != nil {
		moKhoa()
		return err
	}
	kq := lg.TinhPhi(dv)
	var hoan chung.VND
	switch {
	case lg.TrangThai == luotgui.ChoThanhToan && kq.ConPhaiTra == 0:
		err = lg.GhiNhanThanhToan()
	case (lg.TrangThai == luotgui.DaThanhToan || lg.TrangThai == luotgui.HoanTat) && kq.HoanLai > 0:
		hoan = min(kq.HoanLai, gd.SoTien) // trả hai lần cho cùng khoản (MF-15)
	}
	if err == nil {
		err = d.kho.LuotGui.Luu(lg)
	}
	moKhoa()
	if err != nil {
		return err
	}
	if hoan > 0 {
		_, err := d.tt.YeuCauHoanTien(ctx, gd.MaGiaoDich, hoan, fmt.Sprintf("Lượt gửi %s đã được thanh toán", lg.Ma))
		return err
	}
	if maCong := d.congCua(lg.Ma); maCong != "" && lg.TrangThai == luotgui.DaThanhToan {
		_, err := d.moCongRa(ctx, maCong, KetQuaRa{LuotGui: lg, Phi: kq})
		if errors.Is(err, ErrCanNhanVien) {
			return nil // sự cố barrier đã được ghi nhận; giao dịch vẫn thành công
		}
		return err
	}
	return nil
}

// ketThucSuCoBarrier là UC09 6a sau khi nhân viên mở barrier thủ công: lượt
// gửi trở về "Đã thanh toán" mà không thu thêm tiền.
func (d *DieuKhienRaVao) ketThucSuCoBarrier(maLG string) error {
	_, err := d.doiTrangThai(maLG, func(l *luotgui.LuotGui) error {
		if l.TrangThai != luotgui.SuCo {
			return nil
		}
		return l.KetThucSuCo(luotgui.KetQuaPhi{})
	})
	return err
}

func (d *DieuKhienRaVao) doiTrangThai(maLG string, f func(*luotgui.LuotGui) error) (luotgui.LuotGui, error) {
	moKhoa := d.kho.Khoa.Khoa("luotgui:" + maLG)
	defer moKhoa()
	lg, err := d.kho.LuotGui.Lay(maLG)
	if err != nil {
		return lg, err
	}
	if err := f(&lg); err != nil {
		return lg, err
	}
	return lg, d.kho.LuotGui.Luu(lg)
}

// ---------------------------------------------------------------------------
// Tra cứu

func (d *DieuKhienRaVao) luotGuiDangMo(bs string) (luotgui.LuotGui, bool) {
	ds := d.kho.LuotGui.Loc(func(l luotgui.LuotGui) bool { return l.BienSo == bs && !l.DaKetThuc() })
	if len(ds) == 0 {
		return luotgui.LuotGui{}, false
	}
	return ds[0], true
}

// timDatCho tìm đặt chỗ "Đã xác nhận" còn trong thời gian giữ chỗ (QT11, QT12).
func (d *DieuKhienRaVao) timDatCho(bs string, now time.Time) (datcho.DatCho, bool) {
	giu := d.dc.ChinhSach().GiuChoSauGioHen
	ds := d.kho.DatCho.Loc(func(x datcho.DatCho) bool {
		return x.BienSo == bs && x.TrangThai == datcho.DaXacNhan && !now.After(x.GioDen.Add(giu))
	})
	if len(ds) == 0 {
		return datcho.DatCho{}, false
	}
	slices.SortFunc(ds, func(a, b datcho.DatCho) int { return a.GioDen.Compare(b.GioDen) })
	return ds[0], true
}

// timVeThang tìm vé mới nhất của biển số (vé đã hủy không tính).
func (d *DieuKhienRaVao) timVeThang(bs string, loai chung.LoaiXe) (vethang.VeThang, bool) {
	ds := d.kho.VeThang.Loc(func(v vethang.VeThang) bool {
		return v.BienSo == bs && v.LoaiXe == loai && v.TrangThai != vethang.DaHuy
	})
	if len(ds) == 0 {
		return vethang.VeThang{}, false
	}
	slices.SortFunc(ds, func(a, b vethang.VeThang) int { return b.NgayHetHan.Compare(a.NgayHetHan) })
	return ds[0], true
}

func lyDoVeKhongDung(v vethang.VeThang, now time.Time) string {
	switch {
	case v.TrangThai == vethang.BiKhoa:
		return "đang bị khóa"
	case v.TrangThai == vethang.ChoThanhToan:
		return "chưa thanh toán"
	case !v.NgayHetHan.After(now):
		return "đã hết hạn ngày " + v.NgayHetHan.Format("02/01/2006")
	}
	return "không dùng được"
}

// cacKhu trả về các khu của loại xe, khu uuTien (nếu có) đứng đầu.
func (d *DieuKhienRaVao) cacKhu(loai chung.LoaiXe, uuTien string) []*baido.KhuVuc {
	var ds []*baido.KhuVuc
	for _, kv := range d.kho.BaiDo.KhuVuc {
		if kv.LoaiXe == loai {
			ds = append(ds, kv)
		}
	}
	slices.SortStableFunc(ds, func(a, b *baido.KhuVuc) int {
		switch {
		case a.Ma == uuTien && b.Ma != uuTien:
			return -1
		case b.Ma == uuTien && a.Ma != uuTien:
			return 1
		}
		return 0
	})
	return ds
}

func (d *DieuKhienRaVao) viTri(lg luotgui.LuotGui) string {
	ten := lg.KhuVucMa
	if kv, ok := d.kho.BaiDo.TimKhuVuc(lg.KhuVucMa); ok {
		ten = kv.Ten
	}
	if lg.ODoMa == "" {
		return ten
	}
	return ten + ", ô " + lg.ODoMa
}

func khoanPhiGui(lg luotgui.LuotGui, kq luotgui.KetQuaPhi) KhoanPhaiTra {
	return KhoanPhaiTra{
		Loai: thanhtoan.LoaiPhiGui, MaDoiTuong: lg.Ma, SoTien: kq.ConPhaiTra,
		NoiDung: fmt.Sprintf("Phí gửi xe %s, lượt %s", lg.BienSo, lg.Ma),
	}
}

func (d *DieuKhienRaVao) datXeTaiCong(maCong, maLG string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.xeTaiCong[maCong] = maLG
}

func (d *DieuKhienRaVao) xoaXeTaiCong(maCong string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.xeTaiCong, maCong)
}

func (d *DieuKhienRaVao) xeOCong(maCong string) string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.xeTaiCong[maCong]
}

func (d *DieuKhienRaVao) congCua(maLG string) string {
	d.mu.Lock()
	defer d.mu.Unlock()
	for cong, ma := range d.xeTaiCong {
		if ma == maLG {
			return cong
		}
	}
	return ""
}
