package thanhtoan

import (
	"errors"
	"fmt"
	"time"

	"parking-flow/internal/entity/chung"
)

// Loai khoản thanh toán, ứng với ba đối tượng có thể phát sinh khoản phải trả.
type Loai string

const (
	LoaiTienCoc    Loai = "Tiền cọc đặt chỗ" // gắn với DatCho
	LoaiPhiGui     Loai = "Phí gửi xe"       // gắn với LuotGui
	LoaiPhiVeThang Loai = "Phí vé tháng"     // gắn với VeThang
)

// PhuongThuc thanh toán (spec §1.2).
type PhuongThuc string

const (
	TrucTuyen PhuongThuc = "Trực tuyến"
	TienMat   PhuongThuc = "Tiền mặt"
)

// ThanhToan là một giao dịch (spec §6.1). Hệ thống không lưu thông tin thẻ (PCN6).
type ThanhToan struct {
	MaGiaoDich string
	Loai       Loai
	SoTien     chung.VND
	PhuongThuc PhuongThuc
	ThoiDiem   time.Time // lúc tạo; cập nhật thành lúc ghi nhận kết quả
	TrangThai  TrangThai
	// Đúng một trong ba mã dưới đây khác rỗng (§6.2).
	LuotGuiMa string
	DatChoMa  string
	VeThangMa string
}

var (
	ErrThanhToanKhongHopLe = errors.New("thanh toán không hợp lệ")
	// ErrDaGhiNhan: thông báo trùng cho giao dịch đã có kết quả (UC10 4c, PCN5).
	ErrDaGhiNhan = errors.New("giao dịch đã được ghi nhận")
)

// Tao kiểm tra ràng buộc và tạo giao dịch "Chờ xử lý" (UC10 bước 3).
//
// spec: §6.2 "Mỗi ThanhToan thuộc về đúng một trong ba đối tượng: LuotGui,
// DatCho hoặc VeThang", UC10 2a "Không áp dụng [tiền mặt] cho tiền cọc đặt chỗ."
func Tao(t ThanhToan) (*ThanhToan, error) {
	sai := func(lyDo string) (*ThanhToan, error) {
		return nil, fmt.Errorf("%w: %s", ErrThanhToanKhongHopLe, lyDo)
	}
	soThamChieu := 0
	for _, ma := range []string{t.LuotGuiMa, t.DatChoMa, t.VeThangMa} {
		if ma != "" {
			soThamChieu++
		}
	}
	loaiDung := map[Loai]bool{
		LoaiTienCoc:    t.DatChoMa != "",
		LoaiPhiGui:     t.LuotGuiMa != "",
		LoaiPhiVeThang: t.VeThangMa != "",
	}
	switch {
	case t.MaGiaoDich == "":
		return sai("thiếu mã giao dịch")
	case t.SoTien <= 0:
		return sai("số tiền phải lớn hơn 0")
	case soThamChieu != 1:
		return sai("phải gắn với đúng một trong lượt gửi, đặt chỗ, vé tháng")
	case !loaiDung[t.Loai]:
		return sai(fmt.Sprintf("loại %q không khớp với đối tượng được gắn", t.Loai))
	case t.PhuongThuc != TrucTuyen && t.PhuongThuc != TienMat:
		return sai(fmt.Sprintf("phương thức %q", t.PhuongThuc))
	case t.PhuongThuc == TienMat && t.Loai == LoaiTienCoc:
		return sai("tiền cọc đặt chỗ không thu bằng tiền mặt")
	}
	t.TrangThai = MayTrangThai.Initial
	return &t, nil
}

// GhiNhan áp dụng một kết quả lên giao dịch (UC10 bước 5, 4a, 4b).
// Nếu giao dịch đã ở trạng thái kết thúc, trả về ErrDaGhiNhan để lớp điều khiển
// bỏ qua thông báo trùng mà không ghi nhận lần hai (UC10 4c, PCN5).
func (t *ThanhToan) GhiNhan(ev SuKien, now time.Time) error {
	if MayTrangThai.IsFinal(t.TrangThai) {
		return fmt.Errorf("giao dịch %s ở %q: %w", t.MaGiaoDich, t.TrangThai, ErrDaGhiNhan)
	}
	next, err := MayTrangThai.Fire(t.TrangThai, ev)
	if err != nil {
		return fmt.Errorf("giao dịch %s: %w", t.MaGiaoDich, err)
	}
	t.TrangThai = next
	t.ThoiDiem = now
	return nil
}

// ThanhCong cho biết giao dịch đã thành công.
func (t *ThanhToan) ThanhCong() bool { return t.TrangThai == ThanhCong }
