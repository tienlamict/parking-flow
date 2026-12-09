package control

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"parking-flow/internal/boundary"
	"parking-flow/internal/entity/chung"
	"parking-flow/internal/entity/suco"
	"parking-flow/internal/repository"
)

// NguoiXuLyHeThong là người xử lý ghi vào sự cố khi hệ thống tự đóng sự cố.
const NguoiXuLyHeThong = "Hệ thống"

var (
	ErrSaiLoaiSuCo = errors.New("thao tác không áp dụng cho loại sự cố này")
	ErrSuCoDaXuLy  = errors.New("sự cố không còn chờ nhân viên xử lý")
)

// KetQuaTiepTuc là kết quả khi xe được đưa trở lại luồng đang dở (UC12 bước 4):
// Vao khác nil nếu luồng là UC08, Ra khác nil nếu là UC09.
type KetQuaTiepTuc struct {
	Vao *KetQuaVao
	Ra  *KetQuaRa
}

// DieuKhienSuCo hiện thực UC12 (rút gọn). Mỗi thao tác của nhân viên ghi người
// xử lý và kết quả vào SuCo, rồi gọi lại DieuKhienRaVao để tiếp tục luồng.
type DieuKhienSuCo struct {
	kho   *repository.Kho
	clock boundary.Clock
	tb    boundary.ThietBiCong
	ma    *SinhMa
	rv    *DieuKhienRaVao
	odo   *QuanLyODo
}

func NewDieuKhienSuCo(kho *repository.Kho, clock boundary.Clock, tb boundary.ThietBiCong, ma *SinhMa) *DieuKhienSuCo {
	return &DieuKhienSuCo{kho: kho, clock: clock, tb: tb, ma: ma}
}

// tao ghi nhận sự cố và trả về *LoiSuCo (hoặc lỗi lưu trữ).
func (d *DieuKhienSuCo) tao(s suco.SuCo) error {
	s.Ma, s.ThoiDiem = d.ma.Moi("SC"), d.clock.Now()
	sc, err := suco.Tao(s)
	if err != nil {
		return err
	}
	if err := d.kho.SuCo.Them(*sc); err != nil {
		return err
	}
	return &LoiSuCo{SuCo: *sc}
}

// DanhSachChoXuLy là UC12 bước 1: các sự cố chưa xong, cũ nhất trước.
func (d *DieuKhienSuCo) DanhSachChoXuLy() []suco.SuCo {
	ds := d.kho.SuCo.Loc(func(s suco.SuCo) bool { return s.TrangThai != suco.DaXuLy })
	slices.SortFunc(ds, func(a, b suco.SuCo) int {
		if c := a.ThoiDiem.Compare(b.ThoiDiem); c != 0 {
			return c
		}
		return cmp.Compare(a.Ma, b.Ma)
	})
	return ds
}

// NhapBienSo là UC12 khi camera không đọc được biển số (UC08 1a, UC09 1a):
// nhân viên nhập biển số và loại xe, hệ thống tiếp tục luồng ở đúng cổng.
// Đây là thao tác duy nhất nhân viên phải làm sau khi mở sự cố (PCN9).
func (d *DieuKhienSuCo) NhapBienSo(ctx context.Context, maSuCo, bienSo string, loai chung.LoaiXe, nhanVien string) (KetQuaTiepTuc, error) {
	sc, err := d.dong(maSuCo, []suco.Loai{suco.KhongDocDuocBienSo}, func(s *suco.SuCo) error {
		if chung.ChuanHoaBienSo(bienSo) == "" {
			return fmt.Errorf("%w: biển số", chung.ErrThieuThongTin)
		}
		return s.XuLyXong(nhanVien, "Nhập biển số thủ công: "+chung.ChuanHoaBienSo(bienSo), d.clock.Now())
	})
	if err != nil {
		return KetQuaTiepTuc{}, err
	}
	sk := boundary.SuKienCamera{MaCong: sc.MaCong, BienSo: bienSo, LoaiXe: loai}
	if sc.Chieu == suco.CongVao {
		kq, err := d.rv.XeVao(ctx, sk)
		return KetQuaTiepTuc{Vao: &kq}, err
	}
	kq, err := d.rv.XeRa(ctx, sk)
	return KetQuaTiepTuc{Ra: &kq}, err
}

// XacMinhChuXe là UC12 cho vé không khớp (UC09 3a) và mất vé (3b, QT16):
// nhân viên đối chiếu giấy tờ xe. Nếu hợp lệ, phí được tính lại (cộng phụ thu
// nếu mất vé) và xe trở lại UC09 bước 5 hoặc 6. Nếu không, barrier giữ đóng và
// sự cố chuyển cho quản lý (UC12 3a).
func (d *DieuKhienSuCo) XacMinhChuXe(ctx context.Context, maSuCo, nhanVien string, hopLe bool, ghiChu string) (KetQuaRa, error) {
	loai := []suco.Loai{suco.VeKhongKhop, suco.MatVe}
	if !hopLe {
		sc, err := d.dong(maSuCo, loai, func(s *suco.SuCo) error {
			return s.ChuyenChoQuanLy(nhanVien, ghiChu, d.clock.Now())
		})
		if err == nil {
			d.tb.HienThi(sc.MaCong, "Chưa xác minh được chủ xe, vui lòng chờ quản lý")
		}
		return KetQuaRa{}, err
	}
	sc, err := d.layChoXuLy(maSuCo, loai)
	if err != nil {
		return KetQuaRa{}, err
	}
	d.rv.datXeTaiCong(sc.MaCong, sc.LuotGuiMa)
	kq, err := d.rv.tinhPhiTaiCong(ctx, sc.MaCong, sc.LuotGuiMa, true)
	if err != nil && !errors.Is(err, ErrCanNhanVien) {
		return kq, err
	}
	_, e := d.dong(maSuCo, loai, func(s *suco.SuCo) error {
		return s.XuLyXong(nhanVien, fmt.Sprintf("Đã đối chiếu giấy tờ xe (%s); còn phải trả %s", ghiChu, kq.Phi.ConPhaiTra), d.clock.Now())
	})
	return kq, errors.Join(err, e)
}

// GanLuotGui là UC12 khi không tìm thấy lượt gửi (UC09 2a): nhân viên tra ảnh
// lúc vào, gắn xe với đúng lượt gửi, rồi xe tiếp tục từ UC09 bước 4.
func (d *DieuKhienSuCo) GanLuotGui(ctx context.Context, maSuCo, maLuotGui, nhanVien string) (KetQuaRa, error) {
	loai := []suco.Loai{suco.KhongTimThayLuotGui}
	sc, err := d.layChoXuLy(maSuCo, loai)
	if err != nil {
		return KetQuaRa{}, err
	}
	lg, err := d.kho.LuotGui.Lay(maLuotGui)
	if err != nil {
		return KetQuaRa{}, err
	}
	if lg.DaKetThuc() {
		return KetQuaRa{}, fmt.Errorf("lượt gửi %s đã hoàn tất", lg.Ma)
	}
	d.rv.datXeTaiCong(sc.MaCong, lg.Ma)
	kq, err := d.rv.tinhPhiTaiCong(ctx, sc.MaCong, lg.Ma, false)
	if err != nil && !errors.Is(err, ErrCanNhanVien) {
		return kq, err
	}
	_, e := d.dong(maSuCo, loai, func(s *suco.SuCo) error {
		s.LuotGuiMa = lg.Ma
		return s.XuLyXong(nhanVien, "Đã gắn với lượt gửi "+lg.Ma+" theo ảnh lúc vào", d.clock.Now())
	})
	return kq, errors.Join(err, e)
}

// MoBarrierThuCong là UC12 khi barrier lỗi (UC08 6a, UC09 6a): gửi lại lệnh mở
// hoặc mở bằng tay. Mỗi lần mở đều ghi nhật ký QT17.
//
// Nếu gắn với sự cố barrier ở cổng ra, lượt gửi trở về "Đã thanh toán" mà không
// thu thêm tiền (UC09 6a); sau đó camera xác nhận xe qua cổng như bình thường.
func (d *DieuKhienSuCo) MoBarrierThuCong(ctx context.Context, maCong, nhanVien, lyDo, maSuCo string, bangTay bool) (suco.NhatKyMoBarrier, error) {
	nk, err := suco.TaoNhatKy(suco.NhatKyMoBarrier{
		Ma: d.ma.Moi("MB"), MaCong: maCong, NguoiThucHien: nhanVien, ThoiDiem: d.clock.Now(),
		LyDo: lyDo, SuCoMa: maSuCo, BangTay: bangTay,
	})
	if err != nil {
		return suco.NhatKyMoBarrier{}, err
	}
	if !bangTay {
		if err := d.tb.MoBarrier(ctx, maCong); err != nil {
			return suco.NhatKyMoBarrier{}, fmt.Errorf("gửi lại lệnh mở: %w", err)
		}
	}
	if err := d.kho.MoBarrier.Them(*nk); err != nil {
		return *nk, err
	}
	if maSuCo == "" {
		return *nk, nil
	}
	sc, err := d.lay(maSuCo, nil)
	if err != nil {
		return *nk, err
	}
	if sc.Loai == suco.BarrierLoi && sc.Chieu == suco.CongRa && sc.LuotGuiMa != "" {
		if err := d.rv.ketThucSuCoBarrier(sc.LuotGuiMa); err != nil {
			return *nk, err
		}
		d.rv.datXeTaiCong(maCong, sc.LuotGuiMa)
	}
	_, err = d.dong(maSuCo, nil, func(s *suco.SuCo) error {
		cach := "gửi lại lệnh mở"
		if bangTay {
			cach = "mở bằng tay"
		}
		return s.XuLyXong(nhanVien, fmt.Sprintf("Đã %s barrier (%s), nhật ký %s", cach, lyDo, nk.Ma), d.clock.Now())
	})
	return *nk, err
}

// XacNhanDoSaiO là UC08 7a: nhân viên xác nhận lượt gửi nào đang đỗ ở ô có
// sự cố. Ô đã gán cho lượt gửi đó trở về "Trống".
func (d *DieuKhienSuCo) XacNhanDoSaiO(ctx context.Context, maSuCo, maLuotGui, nhanVien string) error {
	loai := []suco.Loai{suco.DoSaiO}
	sc, err := d.layChoXuLy(maSuCo, loai)
	if err != nil {
		return err
	}
	if err := d.odo.chuyenO(maLuotGui, sc.ODoMa); err != nil {
		return err
	}
	_, err = d.dong(maSuCo, loai, func(s *suco.SuCo) error {
		s.LuotGuiMa = maLuotGui
		return s.XuLyXong(nhanVien, fmt.Sprintf("Lượt gửi %s đỗ ở ô %s", maLuotGui, sc.ODoMa), d.clock.Now())
	})
	return err
}

// DongSuCo ghi kết quả cho sự cố không cần thao tác riêng, ví dụ UC08 2b hoặc
// ô chờ quá lâu (MF-03).
func (d *DieuKhienSuCo) DongSuCo(ctx context.Context, maSuCo, nhanVien, ketQua string) error {
	_, err := d.dong(maSuCo, nil, func(s *suco.SuCo) error { return s.XuLyXong(nhanVien, ketQua, d.clock.Now()) })
	return err
}

// QuanLyXuLyXong: quản lý kết thúc sự cố đã được chuyển lên (UC12 3a, MF-02).
func (d *DieuKhienSuCo) QuanLyXuLyXong(ctx context.Context, maSuCo, quanLy, ketQua string) error {
	_, err := d.dong(maSuCo, nil, func(s *suco.SuCo) error { return s.QuanLyXuLyXong(quanLy, ketQua, d.clock.Now()) })
	return err
}

// dongTuDong đóng sự cố đang chờ ở cổng khi hệ thống tự giải quyết được, ví
// dụ tìm thấy lượt gửi bằng vé QR (UC09 1a).
func (d *DieuKhienSuCo) dongTuDong(maCong string, loai suco.Loai, ketQua string) {
	for _, s := range d.kho.SuCo.Loc(func(s suco.SuCo) bool {
		return s.MaCong == maCong && s.Loai == loai && s.TrangThai == suco.ChoXuLy
	}) {
		_ = d.DongSuCo(context.Background(), s.Ma, NguoiXuLyHeThong, ketQua)
	}
}

func (d *DieuKhienSuCo) lay(ma string, loai []suco.Loai) (suco.SuCo, error) {
	s, err := d.kho.SuCo.Lay(ma)
	if err != nil {
		return s, err
	}
	if loai != nil && !slices.Contains(loai, s.Loai) {
		return s, fmt.Errorf("sự cố %s (%s): %w", s.Ma, s.Loai, ErrSaiLoaiSuCo)
	}
	return s, nil
}

// layChoXuLy dùng trước các thao tác có tác dụng phụ (tính phí, đổi ô), để
// không làm lại khi sự cố đã được người khác xử lý.
func (d *DieuKhienSuCo) layChoXuLy(ma string, loai []suco.Loai) (suco.SuCo, error) {
	s, err := d.lay(ma, loai)
	if err == nil && s.TrangThai != suco.ChoXuLy {
		err = fmt.Errorf("sự cố %s ở %q: %w", s.Ma, s.TrangThai, ErrSuCoDaXuLy)
	}
	return s, err
}

// dong áp thao tác lên sự cố trong khóa của sự cố, để hai nhân viên không cùng
// xử lý một sự cố.
func (d *DieuKhienSuCo) dong(ma string, loai []suco.Loai, f func(*suco.SuCo) error) (suco.SuCo, error) {
	moKhoa := d.kho.Khoa.Khoa("suco:" + ma)
	defer moKhoa()
	s, err := d.lay(ma, loai)
	if err != nil {
		return s, err
	}
	if err := f(&s); err != nil {
		return s, err
	}
	return s, d.kho.SuCo.Luu(s)
}
