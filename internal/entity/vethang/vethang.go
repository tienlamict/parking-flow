package vethang

import (
	"errors"
	"fmt"
	"time"

	"parking-flow/internal/entity/chung"
)

// SoNgayHieuLuc của một vé tháng.
//
// spec: QT7 "Mỗi vé gắn với một biển số và có hiệu lực 30 ngày."
const SoNgayHieuLuc = 30

// VeThang là quyền gửi xe không giới hạn lượt trong 30 ngày (spec §1.3, §6.1).
// Vé không giữ ô cố định (QT8).
type VeThang struct {
	Ma           string
	BienSo       string
	LoaiXe       chung.LoaiXe
	NgayBatDau   time.Time
	NgayHetHan   time.Time
	TrangThai    TrangThai
	HanThanhToan time.Time // vé mới chưa thanh toán bị hủy sau thời điểm này
	LyDoKhoa     string
}

var (
	ErrCanLyDo    = errors.New("bắt buộc nhập lý do")
	ErrVeDaHetHan = errors.New("vé đã hết hạn")
	// ErrQuaHanThanhToan: tiền về khi vé mới đã quá hạn thanh toán.
	ErrQuaHanThanhToan = errors.New("vé đã quá hạn thanh toán")
)

// DangChiemSuat cho biết vé có đang chiếm một suất vé tháng không. Dùng cho cả
// QT7 (mỗi biển số tối đa một vé) và QT8 (số vé không vượt số chỗ vé tháng).
// Vé chờ thanh toán chiếm suất cho tới hạn thanh toán; vé hiệu lực hoặc bị khóa
// chiếm suất cho tới ngày hết hạn (TK-09).
func (v *VeThang) DangChiemSuat(now time.Time) bool {
	switch v.TrangThai {
	case ChoThanhToan:
		return !now.After(v.HanThanhToan)
	case HieuLuc, BiKhoa:
		return now.Before(v.NgayHetHan)
	}
	return false
}

// Tao tạo vé "Chờ thanh toán" (UC04).
func Tao(ma, bienSo string, loai chung.LoaiXe, now time.Time, hanThanhToan time.Duration) (*VeThang, error) {
	if ma == "" || bienSo == "" {
		return nil, fmt.Errorf("%w: mã, biển số", chung.ErrThieuThongTin)
	}
	return &VeThang{
		Ma:           ma,
		BienSo:       chung.ChuanHoaBienSo(bienSo),
		LoaiXe:       loai,
		TrangThai:    MayTrangThai.Initial,
		HanThanhToan: now.Add(hanThanhToan),
	}, nil
}

func (v *VeThang) chuyen(ev SuKien) error {
	next, err := MayTrangThai.Fire(v.TrangThai, ev)
	if err != nil {
		return fmt.Errorf("vé tháng %s: %w", v.Ma, err)
	}
	v.TrangThai = next
	return nil
}

// KichHoat ghi nhận thanh toán vé mới thành công (UC04): hiệu lực 30 ngày từ lúc trả.
// Tiền về sau hạn thanh toán thì vé bị hủy và trả về ErrQuaHanThanhToan để lớp
// điều khiển hoàn tiền (TK-09).
func (v *VeThang) KichHoat(now time.Time) error {
	if v.TrangThai == ChoThanhToan && now.After(v.HanThanhToan) {
		if err := v.chuyen(SKQuaHanThanhToan); err != nil {
			return err
		}
		return ErrQuaHanThanhToan
	}
	if err := v.chuyen(SKThanhToanThanhCong); err != nil {
		return err
	}
	v.NgayBatDau = now
	v.NgayHetHan = now.AddDate(0, 0, SoNgayHieuLuc)
	return nil
}

// ConHieuLuc cho biết vé có dùng được để gửi xe tại thời điểm t không
// (phương thức conHieuLuc() §6.1). Vé bị khóa không dùng được (UC08 2a).
func (v *VeThang) ConHieuLuc(t time.Time) bool {
	return v.TrangThai == HieuLuc && t.Before(v.NgayHetHan)
}

// GiaHan ghi nhận thanh toán gia hạn (phương thức giaHan() §6.1, UC05).
//
// spec: QT9 "Gia hạn sớm thì cộng tiếp từ ngày hết hạn cũ. Gia hạn muộn thì
// tính từ ngày thanh toán."
func (v *VeThang) GiaHan(now time.Time) error {
	// Bộ định thời có thể chưa kịp chuyển vé sang "Hết hạn" (TK-09).
	if v.TrangThai == HieuLuc && !now.Before(v.NgayHetHan) {
		if err := v.chuyen(SKDenNgayHetHan); err != nil {
			return err
		}
	}
	switch v.TrangThai {
	case HieuLuc: // gia hạn sớm
		if err := v.chuyen(SKGiaHanSom); err != nil {
			return err
		}
		v.NgayHetHan = v.NgayHetHan.AddDate(0, 0, SoNgayHieuLuc)
		return nil
	default: // gia hạn muộn; vé "Bị khóa" bị máy trạng thái từ chối (UC05 ngoại lệ)
		if err := v.chuyen(SKGiaHan); err != nil {
			return err
		}
		v.NgayBatDau = now
		v.NgayHetHan = now.AddDate(0, 0, SoNgayHieuLuc)
		return nil
	}
}

// Khoa khóa vé (phương thức khoa() §6.1, UC07). Bắt buộc có lý do.
func (v *VeThang) Khoa(lyDo string) error {
	if lyDo == "" {
		return ErrCanLyDo
	}
	if err := v.chuyen(SKKhoa); err != nil {
		return err
	}
	v.LyDoKhoa = lyDo
	return nil
}

// MoKhoa mở khóa vé (UC07). Điều kiện canh "vé còn hạn" trên biểu đồ §7.2.
func (v *VeThang) MoKhoa(now time.Time) error {
	if !now.Before(v.NgayHetHan) {
		return ErrVeDaHetHan
	}
	if err := v.chuyen(SKMoKhoa); err != nil {
		return err
	}
	v.LyDoKhoa = ""
	return nil
}

// XuLyQuaHan là việc bộ định thời làm với một vé. Trả về true nếu trạng thái đổi.
func (v *VeThang) XuLyQuaHan(now time.Time) (bool, error) {
	switch {
	case v.TrangThai == ChoThanhToan && now.After(v.HanThanhToan):
		return true, v.chuyen(SKQuaHanThanhToan)
	case (v.TrangThai == HieuLuc || v.TrangThai == BiKhoa) && !now.Before(v.NgayHetHan):
		return true, v.chuyen(SKDenNgayHetHan)
	}
	return false, nil
}
