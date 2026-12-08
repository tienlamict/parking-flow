package control

import (
	"context"
	"errors"
	"fmt"
	"time"

	"parking-flow/internal/boundary"
	"parking-flow/internal/entity/banggia"
	"parking-flow/internal/entity/chung"
	"parking-flow/internal/entity/odo"
	"parking-flow/internal/entity/thanhtoan"
	"parking-flow/internal/entity/vethang"
	"parking-flow/internal/repository"
)

var (
	ErrBienSoDaCoVe   = errors.New("biển số đã có vé tháng còn hiệu lực")
	ErrHetSuatVeThang = errors.New("hết chỗ dành cho vé tháng")
	ErrVeBiKhoa       = errors.New("vé đang bị khóa")
)

// DieuKhienVeThang hiện thực UC04, UC05 (rút gọn) và phần vé tháng của Bộ định thời.
type DieuKhienVeThang struct {
	kho   *repository.Kho
	clock boundary.Clock
	tt    *DieuKhienThanhToan
	ma    *SinhMa
	// HanThanhToan của vé mới (giá trị tạm ở plan.md §13).
	HanThanhToan time.Duration
}

func NewDieuKhienVeThang(kho *repository.Kho, clock boundary.Clock, tt *DieuKhienThanhToan, ma *SinhMa) *DieuKhienVeThang {
	d := &DieuKhienVeThang{kho: kho, clock: clock, tt: tt, ma: ma, HanThanhToan: 24 * time.Hour}
	tt.DangKyXuLy(thanhtoan.LoaiPhiVeThang, d.khiDaTra)
	return d
}

// DangKy là UC04: kiểm tra QT7, QT8, tạo vé "Chờ thanh toán" và thu tiền.
// Với tiền mặt (nhân viên thu), vé được kích hoạt ngay; với trực tuyến, trả về
// trang thanh toán.
func (d *DieuKhienVeThang) DangKy(ctx context.Context, bienSo string, loai chung.LoaiXe, pt thanhtoan.PhuongThuc) (vethang.VeThang, string, error) {
	moKhoa := d.kho.Khoa.Khoa(khoaVeThang(loai))
	now := d.clock.Now()
	bs := chung.ChuanHoaBienSo(bienSo)
	if len(d.kho.VeThang.Loc(func(v vethang.VeThang) bool { return v.BienSo == bs && v.DangChiemSuat(now) })) > 0 {
		moKhoa()
		return vethang.VeThang{}, "", fmt.Errorf("%w: %s", ErrBienSoDaCoVe, bs) // QT7
	}
	if err := d.conSuat(loai, now, ""); err != nil { // QT8
		moKhoa()
		return vethang.VeThang{}, "", err
	}
	v, err := vethang.Tao(d.ma.Moi("VT"), bs, loai, now, d.HanThanhToan)
	if err == nil {
		err = d.kho.VeThang.Them(*v)
	}
	moKhoa()
	if err != nil {
		return vethang.VeThang{}, "", err
	}
	trang, err := d.thu(ctx, *v, pt)
	sau, _ := d.kho.VeThang.Lay(v.Ma)
	return sau, trang, err
}

// GiaHan là UC05: thu tiền gia hạn; ngày hết hạn mới tính theo QT9 khi tiền về.
func (d *DieuKhienVeThang) GiaHan(ctx context.Context, maVe string, pt thanhtoan.PhuongThuc) (vethang.VeThang, string, error) {
	v, err := d.kho.VeThang.Lay(maVe)
	if err != nil {
		return v, "", err
	}
	switch v.TrangThai {
	case vethang.BiKhoa: // UC05 ngoại lệ
		return v, "", fmt.Errorf("%w: %s", ErrVeBiKhoa, v.Ma)
	case vethang.ChoThanhToan, vethang.DaHuy:
		return v, "", fmt.Errorf("vé %s ở %q, không gia hạn được", v.Ma, v.TrangThai)
	}
	if !v.DangChiemSuat(d.clock.Now()) {
		// Vé đã hết hạn không còn giữ suất: kiểm tra lại QT8 (UC05 ngoại lệ).
		moKhoa := d.kho.Khoa.Khoa(khoaVeThang(v.LoaiXe))
		err := d.conSuat(v.LoaiXe, d.clock.Now(), v.Ma)
		moKhoa()
		if err != nil {
			return v, "", err
		}
	}
	trang, err := d.thu(ctx, v, pt)
	sau, _ := d.kho.VeThang.Lay(v.Ma)
	return sau, trang, err
}

func (d *DieuKhienVeThang) thu(ctx context.Context, v vethang.VeThang, pt thanhtoan.PhuongThuc) (string, error) {
	bg, err := banggia.ChonBangGia(d.kho.BangGia.Loc(nil), v.LoaiXe, d.clock.Now())
	if err != nil {
		return "", err
	}
	k := KhoanPhaiTra{
		Loai: thanhtoan.LoaiPhiVeThang, MaDoiTuong: v.Ma, SoTien: bg.GiaVeThang,
		NoiDung: fmt.Sprintf("Vé tháng %s, xe %s", v.Ma, v.BienSo),
	}
	if pt == thanhtoan.TienMat {
		_, err := d.tt.ThuTienMat(ctx, k)
		return "", err
	}
	_, trang, err := d.tt.TaoGiaoDichTrucTuyen(ctx, k)
	return trang, err
}

// khiDaTra được gọi khi tiền vé tháng về: kích hoạt vé mới (UC04) hoặc gia hạn
// (UC05, QT9). Nếu vé không nhận được tiền (quá hạn thanh toán, hết suất), tiền
// được hoàn toàn bộ.
func (d *DieuKhienVeThang) khiDaTra(ctx context.Context, gd thanhtoan.ThanhToan) error {
	v, err := d.kho.VeThang.Lay(gd.VeThangMa)
	if err != nil {
		return err
	}
	moKhoa := d.kho.Khoa.Khoa(khoaVeThang(v.LoaiXe))
	v, _ = d.kho.VeThang.Lay(gd.VeThangMa)
	now := d.clock.Now()
	var loi error
	switch {
	case v.TrangThai == vethang.ChoThanhToan:
		loi = v.KichHoat(now)
	case !v.DangChiemSuat(now) && d.conSuat(v.LoaiXe, now, v.Ma) != nil:
		loi = ErrHetSuatVeThang
	default:
		loi = v.GiaHan(now)
	}
	luuErr := d.kho.VeThang.Luu(v)
	moKhoa()
	if luuErr != nil {
		return luuErr
	}
	if loi != nil {
		_, err := d.tt.YeuCauHoanTien(ctx, gd.MaGiaoDich, gd.SoTien, fmt.Sprintf("Vé tháng %s không nhận được tiền: %v", v.Ma, loi))
		return err
	}
	return nil
}

// XuLyQuaHan là phần vé tháng của Bộ định thời: vé quá hạn thanh toán chuyển
// sang "Đã hủy", vé đến ngày hết hạn chuyển sang "Hết hạn".
func (d *DieuKhienVeThang) XuLyQuaHan() (soDoi int, err error) {
	var errs []error
	for _, x := range d.kho.VeThang.Loc(func(v vethang.VeThang) bool { return !vethang.MayTrangThai.IsFinal(v.TrangThai) }) {
		moKhoa := d.kho.Khoa.Khoa(khoaVeThang(x.LoaiXe))
		v, e := d.kho.VeThang.Lay(x.Ma)
		if e == nil {
			var doi bool
			if doi, e = v.XuLyQuaHan(d.clock.Now()); doi && e == nil {
				e = d.kho.VeThang.Luu(v)
				soDoi++
			}
		}
		moKhoa()
		if e != nil {
			errs = append(errs, e)
		}
	}
	return soDoi, errors.Join(errs...)
}

// conSuat kiểm tra QT8: số vé đang chiếm suất (trừ vé tru) nhỏ hơn tổng số chỗ
// vé tháng của loại xe. Phải gọi khi đang giữ khóa vé tháng của loại xe.
func (d *DieuKhienVeThang) conSuat(loai chung.LoaiXe, now time.Time, tru string) error {
	sucChua := 0
	for _, kv := range d.kho.BaiDo.KhuVuc {
		if kv.LoaiXe == loai {
			moKhoa := d.kho.Khoa.Khoa(khoaKhuVuc(kv.Ma))
			sucChua += kv.SoChoTheoNhom(odo.NhomVeThang)
			moKhoa()
		}
	}
	dang := len(d.kho.VeThang.Loc(func(v vethang.VeThang) bool {
		return v.LoaiXe == loai && v.Ma != tru && v.DangChiemSuat(now)
	}))
	if dang >= sucChua {
		return fmt.Errorf("%w: %s đã có %d/%d vé", ErrHetSuatVeThang, loai, dang, sucChua)
	}
	return nil
}

func khoaVeThang(loai chung.LoaiXe) string { return "vethang:" + string(loai) }
