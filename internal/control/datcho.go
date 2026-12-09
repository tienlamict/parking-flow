package control

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"parking-flow/internal/boundary"
	"parking-flow/internal/entity/baido"
	"parking-flow/internal/entity/banggia"
	"parking-flow/internal/entity/chung"
	"parking-flow/internal/entity/datcho"
	"parking-flow/internal/entity/odo"
	"parking-flow/internal/entity/thanhtoan"
	"parking-flow/internal/repository"
)

// YeuCauDatCho là thông tin tài xế chọn ở UC01 bước 1.
type YeuCauDatCho struct {
	BienSo      string
	LoaiXe      chung.LoaiXe
	KhuVucMa    string
	GioDen      time.Time
	GioDiDuKien time.Time
}

// BaoGia là thông tin hệ thống hiển thị ở UC01 bước 3.
type BaoGia struct {
	PhiDuKien    chung.VND
	TienCoc      chung.VND
	ChoConLai    int
	ChinhSachHuy string
}

var (
	ErrHetChoDatTruoc = errors.New("khu vực hết chỗ đặt trước trong khung giờ")
	ErrTrungDatCho    = errors.New("biển số đã có đặt chỗ trùng giờ")
)

// LoiHetCho là lỗi UC01 2a, kèm gợi ý khu vực khác còn chỗ.
type LoiHetCho struct {
	KhuVucMa string
	GoiY     []string
}

func (e *LoiHetCho) Error() string {
	s := fmt.Sprintf("khu %s hết chỗ đặt trước trong khung giờ", e.KhuVucMa)
	if len(e.GoiY) > 0 {
		s += "; khu còn chỗ: " + strings.Join(e.GoiY, ", ")
	}
	return s
}

func (e *LoiHetCho) Is(target error) bool { return target == ErrHetChoDatTruoc }

// DieuKhienDatCho là "Điều khiển đặt chỗ" trong biểu đồ tuần tự §8.1.
// Hiện thực UC01, UC02 và phần đặt chỗ của UC03.
type DieuKhienDatCho struct {
	kho   *repository.Kho
	clock boundary.Clock
	tt    *DieuKhienThanhToan
	ma    *SinhMa
	cs    datcho.ChinhSachDatCho
}

func NewDieuKhienDatCho(kho *repository.Kho, clock boundary.Clock, tt *DieuKhienThanhToan, ma *SinhMa, cs datcho.ChinhSachDatCho) *DieuKhienDatCho {
	d := &DieuKhienDatCho{kho: kho, clock: clock, tt: tt, ma: ma, cs: cs}
	tt.DangKyXuLy(thanhtoan.LoaiTienCoc, d.khiDaCoc)
	return d
}

// ChinhSach trả về chính sách đặt chỗ đang áp dụng.
func (d *DieuKhienDatCho) ChinhSach() datcho.ChinhSachDatCho { return d.cs }

// KiemTraKhaDung kiểm tra QT1, QT4 và số chỗ còn lại, rồi báo giá
// (UC01 bước 2–3, §8.1 "Kiểm tra khả dụng").
func (d *DieuKhienDatCho) KiemTraKhaDung(yc YeuCauDatCho) (BaoGia, error) {
	kv, ok := d.kho.BaiDo.TimKhuVuc(yc.KhuVucMa)
	if !ok {
		return BaoGia{}, fmt.Errorf("khu vực %q: %w", yc.KhuVucMa, repository.ErrKhongTimThay)
	}
	moKhoa := d.kho.Khoa.Khoa(khoaKhuVuc(kv.Ma))
	conLai, bg, err := d.kiemTra(kv, yc)
	moKhoa()
	if err != nil {
		return BaoGia{}, d.themGoiY(err, yc)
	}
	phi, _ := bg.TinhTien(yc.GioDen, yc.GioDiDuKien)
	return BaoGia{
		PhiDuKien: phi,
		TienCoc:   d.cs.TinhTienCoc(phi),
		ChoConLai: conLai,
		ChinhSachHuy: fmt.Sprintf("Hủy trước giờ hẹn ít nhất %s được hoàn cọc; hủy muộn hơn hoặc không đến thì mất cọc. Chỗ được giữ đến %s sau giờ hẹn.",
			chung.DocThoiLuong(d.cs.HanHuy), chung.DocThoiLuong(d.cs.GiuChoSauGioHen)),
	}, nil
}

// TaoDatCho tạo đặt chỗ "Chờ đặt cọc", giữ chỗ và yêu cầu thanh toán cọc
// (UC01 bước 4–6). Trả về trang thanh toán cho tài xế.
//
// "Kiểm tra lại và giữ chỗ trong một giao dịch" (§8.1): toàn bộ bước kiểm tra
// và ghi chạy khi đang giữ khóa khu vực, nên khi nhiều người cùng đặt chỗ cuối
// cùng, chỉ một người thành công (UC01 5a, PCN4, NT1).
func (d *DieuKhienDatCho) TaoDatCho(ctx context.Context, yc YeuCauDatCho) (datcho.DatCho, string, error) {
	kv, ok := d.kho.BaiDo.TimKhuVuc(yc.KhuVucMa)
	if !ok {
		return datcho.DatCho{}, "", fmt.Errorf("khu vực %q: %w", yc.KhuVucMa, repository.ErrKhongTimThay)
	}

	moKhoa := d.kho.Khoa.Khoa(khoaKhuVuc(kv.Ma))
	_, bg, err := d.kiemTra(kv, yc)
	if err != nil {
		moKhoa()
		return datcho.DatCho{}, "", d.themGoiY(err, yc)
	}
	dc, err := datcho.Tao(datcho.YeuCau{
		Ma: d.ma.Moi("DC"), BienSo: yc.BienSo, LoaiXe: yc.LoaiXe, KhuVucMa: kv.Ma,
		GioDen: yc.GioDen, GioDiDuKien: yc.GioDiDuKien,
	}, bg, d.cs, d.clock.Now())
	if err == nil {
		err = d.kho.DatCho.Them(*dc)
	}
	moKhoa()
	if err != nil {
		return datcho.DatCho{}, "", err
	}

	_, trang, err := d.yeuCauCoc(ctx, *dc)
	return *dc, trang, err
}

// ThanhToanLaiCoc cho tài xế thử thanh toán lại trong thời gian giữ chỗ (UC01 6a).
func (d *DieuKhienDatCho) ThanhToanLaiCoc(ctx context.Context, maDatCho string) (string, error) {
	dc, err := d.kho.DatCho.Lay(maDatCho)
	if err != nil {
		return "", err
	}
	if dc.TrangThai != datcho.ChoDatCoc || !dc.DangGiuCho(d.clock.Now()) {
		return "", fmt.Errorf("đặt chỗ %s ở %q: %w", dc.Ma, dc.TrangThai, datcho.ErrHetThoiGianGiu)
	}
	_, trang, err := d.yeuCauCoc(ctx, dc)
	return trang, err
}

func (d *DieuKhienDatCho) yeuCauCoc(ctx context.Context, dc datcho.DatCho) (thanhtoan.ThanhToan, string, error) {
	return d.tt.TaoGiaoDichTrucTuyen(ctx, KhoanPhaiTra{
		Loai: thanhtoan.LoaiTienCoc, MaDoiTuong: dc.Ma, SoTien: dc.TienCoc,
		NoiDung: fmt.Sprintf("Tiền cọc đặt chỗ %s, xe %s", dc.Ma, dc.BienSo),
	})
}

// khiDaCoc được gọi khi giao dịch tiền cọc thành công (UC01 bước 7).
//
// Nếu đặt chỗ không còn nhận cọc được, ví dụ đã hết thời gian giữ (UC01 6b,
// UC03 ngoại lệ) hoặc đã được xác nhận bởi một giao dịch khác, tiền được hoàn
// toàn bộ.
func (d *DieuKhienDatCho) khiDaCoc(ctx context.Context, gd thanhtoan.ThanhToan) error {
	dc, err := d.kho.DatCho.Lay(gd.DatChoMa)
	if err != nil {
		return err
	}
	moKhoa := d.kho.Khoa.Khoa(khoaKhuVuc(dc.KhuVucMa))
	dc, err = d.kho.DatCho.Lay(gd.DatChoMa)
	if err != nil {
		moKhoa()
		return err
	}
	loiXacNhan := dc.XacNhan(d.clock.Now())
	luuErr := d.kho.DatCho.Luu(dc)
	moKhoa()
	if luuErr != nil {
		return luuErr
	}
	if loiXacNhan != nil {
		_, err := d.tt.YeuCauHoanTien(ctx, gd.MaGiaoDich, gd.SoTien,
			fmt.Sprintf("Đặt chỗ %s không nhận được cọc: %v", dc.Ma, loiXacNhan))
		return err
	}
	return nil
}

// HuyDatCho là UC02: tài xế hủy đặt chỗ "Đã xác nhận". Tiền hoàn tính theo QT5;
// chỗ được trả lại ngay vì đặt chỗ "Đã hủy" không còn giữ chỗ.
func (d *DieuKhienDatCho) HuyDatCho(ctx context.Context, maDatCho string) (thanhtoan.YeuCauHoanTien, error) {
	dc, err := d.kho.DatCho.Lay(maDatCho)
	if err != nil {
		return thanhtoan.YeuCauHoanTien{}, err
	}
	moKhoa := d.kho.Khoa.Khoa(khoaKhuVuc(dc.KhuVucMa))
	dc, _ = d.kho.DatCho.Lay(maDatCho)
	tienHoan, err := dc.Huy(d.clock.Now(), d.cs)
	if err == nil {
		err = d.kho.DatCho.Luu(dc)
	}
	moKhoa()
	if err != nil || tienHoan == 0 {
		return thanhtoan.YeuCauHoanTien{}, err
	}
	return d.hoanCoc(ctx, dc.Ma, tienHoan, "UC02: khách hủy trước hạn hủy (QT5)")
}

// NhanCho chuyển đặt chỗ sang "Đã nhận chỗ" khi xe vào bãi (UC08 bước 4, §8.2).
func (d *DieuKhienDatCho) NhanCho(maDatCho string) error {
	dc, err := d.kho.DatCho.Lay(maDatCho)
	if err != nil {
		return err
	}
	moKhoa := d.kho.Khoa.Khoa(khoaKhuVuc(dc.KhuVucMa))
	defer moKhoa()
	dc, _ = d.kho.DatCho.Lay(maDatCho)
	if err := dc.NhanCho(); err != nil {
		return err
	}
	return d.kho.DatCho.Luu(dc)
}

// HuyDoHetCho là UC08 3b khi không còn ô nào: hủy đặt chỗ và hoàn toàn bộ cọc.
func (d *DieuKhienDatCho) HuyDoHetCho(ctx context.Context, maDatCho string) (thanhtoan.YeuCauHoanTien, error) {
	dc, err := d.kho.DatCho.Lay(maDatCho)
	if err != nil {
		return thanhtoan.YeuCauHoanTien{}, err
	}
	moKhoa := d.kho.Khoa.Khoa(khoaKhuVuc(dc.KhuVucMa))
	dc, _ = d.kho.DatCho.Lay(maDatCho)
	tienHoan, err := dc.HuyDoHetCho()
	if err == nil {
		err = d.kho.DatCho.Luu(dc)
	}
	moKhoa()
	if err != nil {
		return thanhtoan.YeuCauHoanTien{}, err
	}
	return d.hoanCoc(ctx, dc.Ma, tienHoan, "UC08 3b: bãi không còn chỗ khi xe tới")
}

func (d *DieuKhienDatCho) hoanCoc(ctx context.Context, maDatCho string, soTien chung.VND, lyDo string) (thanhtoan.YeuCauHoanTien, error) {
	ds := d.tt.GiaoDichThanhCong(thanhtoan.LoaiTienCoc, maDatCho)
	if len(ds) == 0 {
		return thanhtoan.YeuCauHoanTien{}, fmt.Errorf("đặt chỗ %s không có giao dịch cọc thành công", maDatCho)
	}
	return d.tt.YeuCauHoanTien(ctx, ds[0].MaGiaoDich, soTien, lyDo)
}

// XuLyQuaHan là phần đặt chỗ của UC03: chuyển đặt chỗ chưa cọc quá 10 phút
// sang "Hết hạn" và đặt chỗ quá giờ hẹn 30 phút sang "Không đến".
func (d *DieuKhienDatCho) XuLyQuaHan() (soDoi int, err error) {
	var errs []error
	conHieuLuc := func(x datcho.DatCho) bool { return !datcho.MayTrangThai.IsFinal(x.TrangThai) }
	for _, x := range d.kho.DatCho.Loc(conHieuLuc) {
		moKhoa := d.kho.Khoa.Khoa(khoaKhuVuc(x.KhuVucMa))
		dc, e := d.kho.DatCho.Lay(x.Ma)
		if e == nil {
			var doi bool
			if doi, e = dc.XuLyQuaHan(d.clock.Now(), d.cs); doi && e == nil {
				e = d.kho.DatCho.Luu(dc)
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

// kiemTra chạy các kiểm tra của UC01 bước 2. Phải gọi khi đang giữ khóa khu vực.
func (d *DieuKhienDatCho) kiemTra(kv *baido.KhuVuc, yc YeuCauDatCho) (conLai int, bg banggia.BangGia, err error) {
	now := d.clock.Now()
	if err := d.cs.KiemTraHopLe(yc.LoaiXe, now, yc.GioDen, yc.GioDiDuKien); err != nil {
		return 0, bg, err
	}
	if kv.LoaiXe != yc.LoaiXe {
		return 0, bg, fmt.Errorf("khu %s dành cho %s", kv.Ma, kv.LoaiXe)
	}
	bg, err = d.bangGia(yc.LoaiXe, yc.GioDen)
	if err != nil {
		return 0, bg, err
	}

	moi := datcho.DatCho{BienSo: chung.ChuanHoaBienSo(yc.BienSo), GioDen: yc.GioDen, GioDiDuKien: yc.GioDiDuKien}
	for _, x := range d.kho.DatCho.Loc(func(x datcho.DatCho) bool { return x.BienSo == moi.BienSo }) {
		if x.DangGiuCho(now) && x.TrungGio(&moi) { // QT4
			return 0, bg, fmt.Errorf("%w: %s", ErrTrungDatCho, x.Ma)
		}
	}

	conLai = d.choConLai(kv, moi.KhungGio(), now)
	if conLai <= 0 { // UC01 2a, 5a
		return 0, bg, &LoiHetCho{KhuVucMa: kv.Ma}
	}
	return conLai, bg, nil
}

// themGoiY điền các khu vực khác còn chỗ vào lỗi hết chỗ (UC01 2a). Gọi khi
// không giữ khóa nào: mỗi khu được khóa riêng, tránh giữ hai khóa khu vực cùng lúc.
func (d *DieuKhienDatCho) themGoiY(err error, yc YeuCauDatCho) error {
	var loi *LoiHetCho
	if !errors.As(err, &loi) {
		return err
	}
	khung := chung.KhoangThoiGian{Tu: yc.GioDen, Den: yc.GioDiDuKien}
	for _, khac := range d.kho.BaiDo.KhuVuc {
		if khac.Ma == loi.KhuVucMa || khac.LoaiXe != yc.LoaiXe {
			continue
		}
		moKhoa := d.kho.Khoa.Khoa(khoaKhuVuc(khac.Ma))
		con := d.choConLai(khac, khung, d.clock.Now())
		moKhoa()
		if con > 0 {
			loi.GoiY = append(loi.GoiY, khac.Ma)
		}
	}
	return loi
}

// choConLai = số ô nhóm đặt trước − số chỗ bị chiếm cùng lúc nhiều nhất (QT2, QT3).
func (d *DieuKhienDatCho) choConLai(kv *baido.KhuVuc, khung chung.KhoangThoiGian, now time.Time) int {
	var ds []*datcho.DatCho
	for _, x := range d.kho.DatCho.Loc(func(x datcho.DatCho) bool { return x.KhuVucMa == kv.Ma }) {
		ds = append(ds, &x)
	}
	return kv.SoChoTheoNhom(odo.NhomDatTruoc) - datcho.SoChoCanDongThoi(ds, khung, now)
}

func (d *DieuKhienDatCho) bangGia(loai chung.LoaiXe, t time.Time) (banggia.BangGia, error) {
	return banggia.ChonBangGia(d.kho.BangGia.Loc(nil), loai, t)
}

func khoaKhuVuc(ma string) string { return "khuvuc:" + ma }
