package luotgui

import (
	"errors"
	"fmt"
	"time"

	"parking-flow/internal/entity/chung"
	"parking-flow/internal/entity/odo"
)

// HinhThuc gửi xe, xét theo thứ tự ở QT11.
type HinhThuc string

const (
	HinhThucDatCho  HinhThuc = "Đặt chỗ"
	HinhThucVeThang HinhThuc = "Vé tháng"
	HinhThucVangLai HinhThuc = "Vãng lai"
)

// LuotGui là một lần xe vào bãi cho đến khi ra (spec §1.3, §6.1).
//
// Các quan hệ kết hợp tới KhuVuc, ODo, DatCho, VeThang, BangGia được lưu bằng
// mã, không giữ con trỏ (TK-04).
type LuotGui struct {
	Ma          string
	BienSo      string
	LoaiXe      chung.LoaiXe
	HinhThuc    HinhThuc
	ThoiDiemVao time.Time
	ThoiDiemRa  time.Time // rỗng khi xe chưa ra
	MaVeQR      string    // chỉ khách vãng lai (UC08 bước 5)
	TrangThai   TrangThai
	KhuVucMa    string
	ODoMa       string // rỗng với xe máy (§6.2)
	// NhomO: nhóm chỗ xe đang dùng; với xe máy cần biết để trả đúng nhóm khi xe ra.
	NhomO     odo.NhomO
	DatChoMa  string
	VeThangMa string
	// BangGiaMa: bảng giá có hiệu lực lúc xe vào, dùng suốt lượt gửi (QT14).
	BangGiaMa string
	MatVe     bool
}

var (
	ErrLuotGuiKhongHopLe = errors.New("lượt gửi không hợp lệ")
	ErrKhongTheTinhPhi   = errors.New("không thể ghi nhận phí ở trạng thái này")
)

// Moi kiểm tra ràng buộc và tạo lượt gửi "Đang gửi" (UC08 bước 4).
//
// spec: §6.2 "LuotGui của xe máy không gắn với ODo"
func Moi(l LuotGui) (*LuotGui, error) {
	sai := func(lyDo string) (*LuotGui, error) {
		return nil, fmt.Errorf("%w: %s", ErrLuotGuiKhongHopLe, lyDo)
	}
	switch {
	case l.Ma == "" || l.BienSo == "" || l.KhuVucMa == "" || l.BangGiaMa == "" || l.ThoiDiemVao.IsZero():
		return sai("thiếu mã, biển số, khu vực, bảng giá hoặc thời điểm vào")
	case l.LoaiXe == chung.XeMay && l.ODoMa != "":
		return sai("lượt gửi xe máy không gắn với ô đỗ")
	case l.LoaiXe == chung.OTo && l.ODoMa == "":
		return sai("ô tô phải được gán ô khi vào (UC08 bước 4)")
	case l.HinhThuc == HinhThucDatCho && (l.DatChoMa == "" || l.LoaiXe != chung.OTo):
		return sai("gửi theo đặt chỗ cần mã đặt chỗ và chỉ áp dụng cho ô tô (QT1)")
	case l.HinhThuc == HinhThucVeThang && l.VeThangMa == "":
		return sai("gửi theo vé tháng cần mã vé")
	case l.HinhThuc == HinhThucVangLai && l.MaVeQR == "":
		return sai("khách vãng lai phải nhận vé QR (UC08 bước 5)")
	case l.HinhThuc != HinhThucDatCho && l.HinhThuc != HinhThucVeThang && l.HinhThuc != HinhThucVangLai:
		return sai(fmt.Sprintf("hình thức gửi %q", l.HinhThuc))
	}
	l.BienSo = chung.ChuanHoaBienSo(l.BienSo)
	l.TrangThai = MayTrangThai.Initial
	l.ThoiDiemRa = time.Time{}
	return &l, nil
}

func (l *LuotGui) chuyen(ev SuKien) error {
	next, err := MayTrangThai.Fire(l.TrangThai, ev)
	if err != nil {
		return fmt.Errorf("lượt gửi %s: %w", l.Ma, err)
	}
	l.TrangThai = next
	return nil
}

// DaKetThuc cho biết lượt gửi đã hoàn tất.
func (l *LuotGui) DaKetThuc() bool { return MayTrangThai.IsFinal(l.TrangThai) }

// DoiChieuVeQR so mã vé khách quét với lượt gửi (UC09 bước 3).
func (l *LuotGui) DoiChieuVeQR(maVe string) bool {
	return l.MaVeQR != "" && l.MaVeQR == maVe
}

// GhiNhanPhi cập nhật trạng thái theo kết quả tính phí (UC09 bước 4–5, QT15).
func (l *LuotGui) GhiNhanPhi(kq KetQuaPhi) error {
	conTien := kq.ConPhaiTra > 0
	switch {
	case l.TrangThai == DangGui && conTien:
		return l.chuyen(SKConTienPhaiTra)
	case l.TrangThai == DangGui && !conTien:
		return l.chuyen(SKKhongConTienPhaiTra)
	case l.TrangThai == DaThanhToan && conTien:
		return l.chuyen(SKQua15PhutPhatSinh)
	case l.TrangThai == DaThanhToan && !conTien,
		l.TrangThai == ChoThanhToan && conTien:
		return nil // trạng thái giữ nguyên, chỉ số tiền thay đổi
	}
	return fmt.Errorf("lượt gửi %s ở %q, còn phải trả %s: %w", l.Ma, l.TrangThai, kq.ConPhaiTra, ErrKhongTheTinhPhi)
}

// GhiNhanThanhToan ghi nhận khoản phải trả đã thanh toán (UC10).
func (l *LuotGui) GhiNhanThanhToan() error { return l.chuyen(SKThanhToanThanhCong) }

// BaoMatVe ghi nhận khách mất vé QR (UC09 3b). Phụ thu QT16 sẽ được cộng khi tính phí.
func (l *LuotGui) BaoMatVe() error {
	if err := l.chuyen(SKMatVeHoacKhongKhop); err != nil {
		return err
	}
	l.MatVe = true
	return nil
}

// BaoVeKhongKhop ghi nhận vé QR không khớp biển số (UC09 3a).
func (l *LuotGui) BaoVeKhongKhop() error { return l.chuyen(SKMatVeHoacKhongKhop) }

// BaoBarrierKhongMo ghi nhận barrier không mở sau khi đã thanh toán (UC09 6a).
func (l *LuotGui) BaoBarrierKhongMo() error { return l.chuyen(SKBarrierKhongMo) }

// KetThucSuCo đưa lượt gửi trở lại luồng chính sau khi nhân viên xử lý (UC12 bước 4).
func (l *LuotGui) KetThucSuCo(kq KetQuaPhi) error {
	if kq.ConPhaiTra > 0 {
		return l.chuyen(SKXacMinhConTien)
	}
	return l.chuyen(SKXuLyXongKhongConTien)
}

// HoanTat kết thúc lượt gửi khi camera xác nhận xe đã qua cổng ra
// (phương thức hoanTat() §6.1, UC09 bước 7).
func (l *LuotGui) HoanTat(now time.Time) error {
	if err := l.chuyen(SKXeDaQuaCong); err != nil {
		return err
	}
	l.ThoiDiemRa = now
	return nil
}
