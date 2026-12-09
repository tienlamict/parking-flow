package control

import (
	"context"
	"errors"
	"fmt"

	"parking-flow/internal/boundary"
	"parking-flow/internal/entity/chung"
	"parking-flow/internal/entity/thanhtoan"
	"parking-flow/internal/repository"
)

// KhoanPhaiTra là tiền điều kiện của UC10: một khoản tiền phát sinh từ lượt
// gửi, đặt chỗ hoặc vé tháng.
type KhoanPhaiTra struct {
	Loai       thanhtoan.Loai
	MaDoiTuong string // mã DatCho, LuotGui hoặc VeThang tùy Loai
	SoTien     chung.VND
	NoiDung    string
}

func (k KhoanPhaiTra) khoa() string { return "khoan:" + string(k.Loai) + ":" + k.MaDoiTuong }

func (k KhoanPhaiTra) thanhToan(ma string, pt thanhtoan.PhuongThuc) thanhtoan.ThanhToan {
	t := thanhtoan.ThanhToan{MaGiaoDich: ma, Loai: k.Loai, SoTien: k.SoTien, PhuongThuc: pt}
	switch k.Loai {
	case thanhtoan.LoaiTienCoc:
		t.DatChoMa = k.MaDoiTuong
	case thanhtoan.LoaiPhiGui:
		t.LuotGuiMa = k.MaDoiTuong
	case thanhtoan.LoaiPhiVeThang:
		t.VeThangMa = k.MaDoiTuong
	}
	return t
}

func thuocKhoan(t thanhtoan.ThanhToan, loai thanhtoan.Loai, ma string) bool {
	if t.Loai != loai {
		return false
	}
	switch loai {
	case thanhtoan.LoaiTienCoc:
		return t.DatChoMa == ma
	case thanhtoan.LoaiPhiGui:
		return t.LuotGuiMa == ma
	case thanhtoan.LoaiPhiVeThang:
		return t.VeThangMa == ma
	}
	return false
}

// XuLyThanhToanThanhCong được phân hệ sở hữu khoản phải trả đăng ký, để được
// gọi lại khi giao dịch thành công (ví dụ xác nhận đặt chỗ, kích hoạt vé).
type XuLyThanhToanThanhCong func(ctx context.Context, gd thanhtoan.ThanhToan) error

var (
	ErrSaiSoTien   = errors.New("số tiền trong thông báo không khớp giao dịch")
	ErrDangDoiSoat = errors.New("giao dịch trước chưa rõ kết quả, đang đối soát")
	ErrDaThanhToan = errors.New("khoản này đã được thanh toán")
)

// DieuKhienThanhToan hiện thực UC10 và việc hoàn tiền (MF-10).
//
// Phân hệ Thanh toán không biết gì về đặt chỗ hay vé tháng: phân hệ khác tạo
// KhoanPhaiTra và đăng ký hàm gọi lại theo loại khoản (TK-12).
type DieuKhienThanhToan struct {
	kho   *repository.Kho
	clock boundary.Clock
	cong  boundary.CongThanhToan
	ma    *SinhMa
	xuLy  map[thanhtoan.Loai]XuLyThanhToanThanhCong
}

func NewDieuKhienThanhToan(kho *repository.Kho, clock boundary.Clock, cong boundary.CongThanhToan, ma *SinhMa) *DieuKhienThanhToan {
	return &DieuKhienThanhToan{kho: kho, clock: clock, cong: cong, ma: ma, xuLy: map[thanhtoan.Loai]XuLyThanhToanThanhCong{}}
}

// DangKyXuLy đăng ký hàm được gọi khi một giao dịch loại loai thành công.
func (d *DieuKhienThanhToan) DangKyXuLy(loai thanhtoan.Loai, f XuLyThanhToanThanhCong) {
	d.xuLy[loai] = f
}

// TaoGiaoDichTrucTuyen tạo giao dịch và gửi sang cổng thanh toán (UC10 bước 1–3).
// Trả về địa chỉ trang thanh toán cho tài xế.
//
// UC10 4b: nếu khoản này còn giao dịch chưa rõ kết quả, hệ thống truy vấn lại
// trước khi cho tạo giao dịch mới, để khách không trả hai lần.
func (d *DieuKhienThanhToan) TaoGiaoDichTrucTuyen(ctx context.Context, k KhoanPhaiTra) (thanhtoan.ThanhToan, string, error) {
	moKhoa := d.kho.Khoa.Khoa(k.khoa())
	defer moKhoa()

	for _, cu := range d.kho.ThanhToan.Loc(func(t thanhtoan.ThanhToan) bool {
		return thuocKhoan(t, k.Loai, k.MaDoiTuong) && t.TrangThai == thanhtoan.ChoDoiSoat
	}) {
		gd, err := d.DoiSoatGiaoDich(ctx, cu.MaGiaoDich)
		if err != nil {
			return thanhtoan.ThanhToan{}, "", err
		}
		switch gd.TrangThai {
		case thanhtoan.ChoDoiSoat:
			return thanhtoan.ThanhToan{}, "", fmt.Errorf("%w: %s", ErrDangDoiSoat, gd.MaGiaoDich)
		case thanhtoan.ThanhCong:
			return gd, "", fmt.Errorf("%w (giao dịch %s)", ErrDaThanhToan, gd.MaGiaoDich)
		}
	}

	gd, err := thanhtoan.Tao(k.thanhToan(d.ma.Moi("GD"), thanhtoan.TrucTuyen))
	if err != nil {
		return thanhtoan.ThanhToan{}, "", err
	}
	gd.ThoiDiem = d.clock.Now()
	if err := d.kho.ThanhToan.Them(*gd); err != nil {
		return thanhtoan.ThanhToan{}, "", err
	}
	trang, err := d.cong.TaoGiaoDich(ctx, boundary.YeuCauGiaoDich{MaGiaoDich: gd.MaGiaoDich, SoTien: gd.SoTien, NoiDung: k.NoiDung})
	if err != nil {
		_ = gd.GhiNhan(thanhtoan.SKCongBaoThatBai, d.clock.Now())
		_ = d.kho.ThanhToan.Luu(*gd)
		return *gd, "", fmt.Errorf("không tạo được giao dịch: %w", err)
	}
	return *gd, trang, nil
}

// XuLyThongBao là nơi nhận thông báo (webhook) của cổng thanh toán
// (UC10 bước 4–5, 4a, 4c).
//
// Thông báo trùng cho giao dịch đã có kết quả bị bỏ qua và không lỗi, để cổng
// không gửi lại nữa (PCN5).
func (d *DieuKhienThanhToan) XuLyThongBao(ctx context.Context, tb boundary.ThongBaoGiaoDich) error {
	moKhoa := d.kho.Khoa.Khoa("giaodich:" + tb.MaGiaoDich)
	gd, err := d.kho.ThanhToan.Lay(tb.MaGiaoDich)
	if err != nil {
		moKhoa()
		return err
	}
	if thanhtoan.MayTrangThai.IsFinal(gd.TrangThai) { // UC10 4c
		moKhoa()
		return nil
	}
	if tb.SoTien != gd.SoTien { // UC10 bước 5: kiểm tra mã giao dịch và số tiền
		moKhoa()
		return fmt.Errorf("%w: %s, thông báo %s, giao dịch %s", ErrSaiSoTien, gd.MaGiaoDich, tb.SoTien, gd.SoTien)
	}
	if gd.TrangThai == thanhtoan.ChoDoiSoat {
		// Thông báo đến muộn khi đã chuyển sang đối soát: theo biểu đồ, chỉ
		// kết quả truy vấn lại mới đổi được trạng thái.
		moKhoa()
		_, err := d.DoiSoatGiaoDich(ctx, gd.MaGiaoDich)
		return err
	}

	var ev thanhtoan.SuKien
	switch tb.KetQua {
	case boundary.GDThanhCong:
		ev = thanhtoan.SKCongBaoThanhCong
	case boundary.GDThatBai:
		ev = thanhtoan.SKCongBaoThatBai
	default:
		moKhoa()
		return nil
	}
	if err := d.ghiNhan(&gd, ev); err != nil {
		moKhoa()
		return err
	}
	moKhoa()
	return d.goiXuLy(ctx, gd)
}

// BaoKhongPhanHoi ghi nhận đã chờ quá lâu mà cổng không báo kết quả (UC10 4b).
func (d *DieuKhienThanhToan) BaoKhongPhanHoi(maGiaoDich string) error {
	moKhoa := d.kho.Khoa.Khoa("giaodich:" + maGiaoDich)
	defer moKhoa()
	gd, err := d.kho.ThanhToan.Lay(maGiaoDich)
	if err != nil {
		return err
	}
	return d.ghiNhan(&gd, thanhtoan.SKKhongNhanDuocPhanHoi)
}

// DoiSoatGiaoDich truy vấn lại cổng thanh toán cho một giao dịch "Chờ đối soát"
// (UC10 4b). Nếu cổng vẫn chưa có kết quả, giao dịch giữ nguyên trạng thái.
func (d *DieuKhienThanhToan) DoiSoatGiaoDich(ctx context.Context, maGiaoDich string) (thanhtoan.ThanhToan, error) {
	moKhoa := d.kho.Khoa.Khoa("giaodich:" + maGiaoDich)
	gd, err := d.kho.ThanhToan.Lay(maGiaoDich)
	if err != nil || gd.TrangThai != thanhtoan.ChoDoiSoat {
		moKhoa()
		return gd, err
	}
	kq, err := d.cong.TruyVan(ctx, maGiaoDich)
	if err != nil {
		moKhoa()
		return gd, err
	}
	var ev thanhtoan.SuKien
	switch kq {
	case boundary.GDThanhCong:
		ev = thanhtoan.SKTruyVanLaiThanhCong
	case boundary.GDThatBai:
		ev = thanhtoan.SKTruyVanLaiThatBai
	default:
		moKhoa()
		return gd, nil
	}
	if err := d.ghiNhan(&gd, ev); err != nil {
		moKhoa()
		return gd, err
	}
	moKhoa()
	return gd, d.goiXuLy(ctx, gd)
}

// DoiSoat đối soát mọi giao dịch "Chờ đối soát" (Bộ định thời gọi định kỳ).
func (d *DieuKhienThanhToan) DoiSoat(ctx context.Context) (soDaCoKetQua int, err error) {
	var errs []error
	for _, gd := range d.kho.ThanhToan.Loc(func(t thanhtoan.ThanhToan) bool { return t.TrangThai == thanhtoan.ChoDoiSoat }) {
		sau, e := d.DoiSoatGiaoDich(ctx, gd.MaGiaoDich)
		if e != nil {
			errs = append(errs, e)
		}
		if sau.TrangThai != thanhtoan.ChoDoiSoat {
			soDaCoKetQua++
		}
	}
	return soDaCoKetQua, errors.Join(errs...)
}

// ThuTienMat ghi nhận nhân viên đã nhận tiền mặt (UC10 2a). Không áp dụng cho
// tiền cọc đặt chỗ; ràng buộc này nằm ở thực thể ThanhToan.
func (d *DieuKhienThanhToan) ThuTienMat(ctx context.Context, k KhoanPhaiTra) (thanhtoan.ThanhToan, error) {
	gd, err := thanhtoan.Tao(k.thanhToan(d.ma.Moi("GD"), thanhtoan.TienMat))
	if err != nil {
		return thanhtoan.ThanhToan{}, err
	}
	if err := gd.GhiNhan(thanhtoan.SKNhanVienXacNhanTienMat, d.clock.Now()); err != nil {
		return thanhtoan.ThanhToan{}, err
	}
	if err := d.kho.ThanhToan.Them(*gd); err != nil {
		return thanhtoan.ThanhToan{}, err
	}
	return *gd, d.goiXuLy(ctx, *gd)
}

// GiaoDichThanhCong liệt kê các giao dịch thành công của một khoản.
func (d *DieuKhienThanhToan) GiaoDichThanhCong(loai thanhtoan.Loai, maDoiTuong string) []thanhtoan.ThanhToan {
	return d.kho.ThanhToan.Loc(func(t thanhtoan.ThanhToan) bool {
		return thuocKhoan(t, loai, maDoiTuong) && t.ThanhCong()
	})
}

// TienThucNhan là số tiền thực nhận cho một khoản: tổng các giao dịch thành
// công trừ các yêu cầu hoàn tiền (kể cả yêu cầu còn chờ hoàn, vì sẽ được hoàn).
func (d *DieuKhienThanhToan) TienThucNhan(loai thanhtoan.Loai, maDoiTuong string) chung.VND {
	var tong chung.VND
	ma := map[string]bool{}
	for _, gd := range d.GiaoDichThanhCong(loai, maDoiTuong) {
		tong += gd.SoTien
		ma[gd.MaGiaoDich] = true
	}
	for _, y := range d.kho.HoanTien.Loc(func(y thanhtoan.YeuCauHoanTien) bool { return ma[y.MaGiaoDichGoc] }) {
		tong -= y.SoTien
	}
	return tong
}

// YeuCauHoanTien tạo yêu cầu hoàn tiền và thử hoàn ngay. Nếu cổng báo lỗi, yêu
// cầu được lưu ở "Chờ hoàn" để Bộ định thời thử lại (UC02 ngoại lệ); trường hợp
// này không trả về lỗi.
func (d *DieuKhienThanhToan) YeuCauHoanTien(ctx context.Context, maGiaoDichGoc string, soTien chung.VND, lyDo string) (thanhtoan.YeuCauHoanTien, error) {
	goc, err := d.kho.ThanhToan.Lay(maGiaoDichGoc)
	if err != nil {
		return thanhtoan.YeuCauHoanTien{}, err
	}
	y, err := thanhtoan.TaoYeuCauHoanTien(d.ma.Moi("HT"), &goc, soTien, lyDo, d.clock.Now())
	if err != nil {
		return thanhtoan.YeuCauHoanTien{}, err
	}
	if err := d.kho.HoanTien.Them(*y); err != nil {
		return thanhtoan.YeuCauHoanTien{}, err
	}
	return d.thuHoan(ctx, y.Ma)
}

// ThuLaiHoanTien thử lại các yêu cầu "Chờ hoàn" (Bộ định thời gọi định kỳ).
func (d *DieuKhienThanhToan) ThuLaiHoanTien(ctx context.Context) (soDaHoan int) {
	for _, y := range d.kho.HoanTien.Loc(func(y thanhtoan.YeuCauHoanTien) bool { return y.TrangThai == thanhtoan.ChoHoan }) {
		if sau, err := d.thuHoan(ctx, y.Ma); err == nil && sau.TrangThai == thanhtoan.DaHoan {
			soDaHoan++
		}
	}
	return soDaHoan
}

func (d *DieuKhienThanhToan) thuHoan(ctx context.Context, ma string) (thanhtoan.YeuCauHoanTien, error) {
	moKhoa := d.kho.Khoa.Khoa("hoantien:" + ma)
	defer moKhoa()
	y, err := d.kho.HoanTien.Lay(ma)
	if err != nil || y.TrangThai != thanhtoan.ChoHoan {
		return y, err
	}
	if err := y.GhiNhanKetQua(d.cong.HoanTien(ctx, y.MaGiaoDichGoc, y.SoTien)); err != nil {
		return y, err
	}
	return y, d.kho.HoanTien.Luu(y)
}

func (d *DieuKhienThanhToan) ghiNhan(gd *thanhtoan.ThanhToan, ev thanhtoan.SuKien) error {
	if err := gd.GhiNhan(ev, d.clock.Now()); err != nil {
		return err
	}
	return d.kho.ThanhToan.Luu(*gd)
}

func (d *DieuKhienThanhToan) goiXuLy(ctx context.Context, gd thanhtoan.ThanhToan) error {
	if !gd.ThanhCong() {
		return nil
	}
	if f := d.xuLy[gd.Loai]; f != nil {
		return f(ctx, gd)
	}
	return nil
}
