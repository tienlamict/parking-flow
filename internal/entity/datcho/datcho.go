package datcho

import (
	"errors"
	"fmt"
	"time"

	"parking-flow/internal/entity/banggia"
	"parking-flow/internal/entity/chung"
)

// DatCho là yêu cầu giữ chỗ cho một ô tô trong một khung giờ (spec §1.3, §6.1).
// Khách đặt theo khu vực, ô cụ thể được gán khi xe vào (QT3), nên DatCho không
// tham chiếu ODo.
type DatCho struct {
	Ma          string
	BienSo      string
	KhuVucMa    string
	GioDen      time.Time
	GioDiDuKien time.Time
	PhiDuKien   chung.VND
	TienCoc     chung.VND
	TrangThai   TrangThai
	TaoLuc      time.Time
	// HetHanGiu: sau thời điểm này, đặt chỗ chưa cọc không còn giữ chỗ (UC01 bước 5).
	HetHanGiu time.Time
}

// YeuCau là thông tin tài xế nhập ở UC01 bước 1.
type YeuCau struct {
	Ma          string
	BienSo      string
	LoaiXe      chung.LoaiXe
	KhuVucMa    string
	GioDen      time.Time
	GioDiDuKien time.Time
}

var (
	// ErrHetThoiGianGiu: tiền cọc về sau khi hết thời gian giữ chỗ (UC01 6b).
	ErrHetThoiGianGiu = errors.New("đặt chỗ đã hết thời gian giữ")
	ErrChuaQuaHan     = errors.New("chưa tới thời điểm được đánh dấu")
)

// Tao tạo đặt chỗ "Chờ đặt cọc" (UC01 bước 2–5), tính sẵn phí dự kiến và tiền cọc.
// Việc kiểm tra còn chỗ và trùng giờ (QT2, QT4) cần biết các đặt chỗ khác, nên
// thuộc lớp điều khiển.
//
// spec: UC01, QT1
func Tao(yc YeuCau, bg banggia.BangGia, cs ChinhSachDatCho, now time.Time) (*DatCho, error) {
	if yc.Ma == "" || yc.BienSo == "" || yc.KhuVucMa == "" {
		return nil, fmt.Errorf("%w: mã, biển số, khu vực", chung.ErrThieuThongTin)
	}
	if err := cs.KiemTraHopLe(yc.LoaiXe, now, yc.GioDen, yc.GioDiDuKien); err != nil {
		return nil, err
	}
	phi, _ := bg.TinhTien(yc.GioDen, yc.GioDiDuKien)
	return &DatCho{
		Ma:          yc.Ma,
		BienSo:      chung.ChuanHoaBienSo(yc.BienSo),
		KhuVucMa:    yc.KhuVucMa,
		GioDen:      yc.GioDen,
		GioDiDuKien: yc.GioDiDuKien,
		PhiDuKien:   phi,
		TienCoc:     cs.TinhTienCoc(phi),
		TrangThai:   MayTrangThai.Initial,
		TaoLuc:      now,
		HetHanGiu:   now.Add(cs.ThoiGianGiu),
	}, nil
}

func (d *DatCho) chuyen(ev SuKien) error {
	next, err := MayTrangThai.Fire(d.TrangThai, ev)
	if err != nil {
		return fmt.Errorf("đặt chỗ %s: %w", d.Ma, err)
	}
	d.TrangThai = next
	return nil
}

// KhungGio là khoảng [giờ đến, giờ đi dự kiến).
func (d *DatCho) KhungGio() chung.KhoangThoiGian {
	return chung.KhoangThoiGian{Tu: d.GioDen, Den: d.GioDiDuKien}
}

// DangGiuCho cho biết đặt chỗ có đang chiếm một chỗ đặt trước không. Dùng để
// đếm chỗ còn lại (QT2, PCN4) và kiểm tra trùng giờ (QT4).
//
// Đặt chỗ "Chờ đặt cọc" chỉ giữ chỗ khi còn trong thời gian giữ. Điều kiện này
// được kiểm tra theo thời gian, không đợi bộ định thời chạy, xem TK-09.
func (d *DatCho) DangGiuCho(now time.Time) bool {
	switch d.TrangThai {
	case ChoDatCoc:
		return !now.After(d.HetHanGiu)
	case DaXacNhan:
		return true
	case DaNhanCho:
		// Xe đã vào và đang dùng ô đặt trước, nên đặt chỗ vẫn chiếm chỗ trong
		// khung giờ đã đặt (MF-17).
		return true
	}
	return false
}

// TrungGio cho biết hai đặt chỗ cùng biển số có khung giờ chồng nhau không.
//
// spec: QT4 "Một biển số không được có hai đặt chỗ trùng giờ."
func (d *DatCho) TrungGio(khac *DatCho) bool {
	return d.BienSo == khac.BienSo && d.KhungGio().Giao(khac.KhungGio())
}

// XacNhan ghi nhận tiền cọc đã về (phương thức xacNhan() §6.1, UC01 bước 7).
//
// Nếu tiền về khi đã quá thời gian giữ, kể cả khi bộ định thời chưa kịp chạy,
// đặt chỗ chuyển sang "Hết hạn" và trả về ErrHetThoiGianGiu để lớp điều khiển
// hoàn tiền (UC01 6b).
func (d *DatCho) XacNhan(now time.Time) error {
	if d.TrangThai == ChoDatCoc && now.After(d.HetHanGiu) {
		if err := d.chuyen(SKQua10PhutChuaCoc); err != nil {
			return err
		}
		return ErrHetThoiGianGiu
	}
	return d.chuyen(SKDatCocThanhCong)
}

// Huy là khách hủy đặt chỗ (phương thức huy() §6.1, UC02). Trả về số tiền hoàn
// theo QT5.
func (d *DatCho) Huy(now time.Time, cs ChinhSachDatCho) (chung.VND, error) {
	if err := d.chuyen(SKKhachHuy); err != nil {
		return 0, err
	}
	return cs.TinhTienHoan(d.TienCoc, now, d.GioDen), nil
}

// HuyDoHetCho hủy vì bãi không còn chỗ khi xe tới (UC08 3b). Luôn hoàn toàn bộ cọc.
func (d *DatCho) HuyDoHetCho() (chung.VND, error) {
	if err := d.chuyen(SKBaiKhongConCho); err != nil {
		return 0, err
	}
	return d.TienCoc, nil
}

// NhanCho ghi nhận xe đúng biển số đã vào bãi (UC08 bước 4).
func (d *DatCho) NhanCho() error { return d.chuyen(SKXeVaoBai) }

// DanhDauKhongDen chuyển đặt chỗ sang "Không đến" khi đã quá giờ hẹn
// (phương thức danhDauKhongDen() §6.1, UC03, QT12). Khách mất cọc theo QT5.
func (d *DatCho) DanhDauKhongDen(now time.Time, cs ChinhSachDatCho) error {
	if !now.After(d.GioDen.Add(cs.GiuChoSauGioHen)) {
		return ErrChuaQuaHan
	}
	return d.chuyen(SKQuaGioHen30Phut)
}

// XuLyQuaHan là việc bộ định thời làm với một đặt chỗ (UC03). Trả về true nếu
// trạng thái thay đổi.
func (d *DatCho) XuLyQuaHan(now time.Time, cs ChinhSachDatCho) (bool, error) {
	switch {
	case d.TrangThai == ChoDatCoc && now.After(d.HetHanGiu):
		return true, d.chuyen(SKQua10PhutChuaCoc)
	case d.TrangThai == DaXacNhan && now.After(d.GioDen.Add(cs.GiuChoSauGioHen)):
		return true, d.chuyen(SKQuaGioHen30Phut)
	}
	return false, nil
}

// DenSom cho biết xe đến trước giờ hẹn (QT12). Khi đó lớp điều khiển chỉ cho
// vào nếu nhóm ô đặt trước còn trống.
func (d *DatCho) DenSom(now time.Time) bool { return now.Before(d.GioDen) }
