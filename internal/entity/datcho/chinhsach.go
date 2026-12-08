package datcho

import (
	"errors"
	"fmt"
	"time"

	"parking-flow/internal/entity/chung"
)

// ChinhSachDatCho chứa các tham số của QT1, QT5, QT12 và thời gian giữ chỗ UC01.
// Các giá trị là cấu hình (UC14), không viết cứng trong quy tắc.
//
// spec: §6.1 ChinhSachDatCho
type ChinhSachDatCho struct {
	// ThoiGianGiu: đặt chỗ chưa cọc được giữ bao lâu (UC01 bước 5, UC03).
	ThoiGianGiu time.Duration
	// TyLeCocPhanTram: tiền cọc bằng bao nhiêu phần trăm phí dự kiến.
	TyLeCocPhanTram int64
	// HanHuy: hủy trước giờ hẹn ít nhất bao lâu thì được hoàn cọc (QT5).
	HanHuy time.Duration
	// GiuChoSauGioHen: chỗ được giữ bao lâu sau giờ hẹn (QT12).
	GiuChoSauGioHen time.Duration
	// DatTruocToiThieu, DatTruocToiDa: khoảng cách từ lúc đặt tới giờ đến (QT1).
	DatTruocToiThieu time.Duration
	DatTruocToiDa    time.Duration
}

// ChinhSachMacDinh theo spec và giá trị tạm ở plan.md §13.
func ChinhSachMacDinh() ChinhSachDatCho {
	return ChinhSachDatCho{
		ThoiGianGiu:      10 * time.Minute,
		TyLeCocPhanTram:  30,
		HanHuy:           time.Hour,
		GiuChoSauGioHen:  30 * time.Minute,
		DatTruocToiThieu: time.Hour,
		DatTruocToiDa:    7 * 24 * time.Hour,
	}
}

var (
	ErrChiApDungOTo     = errors.New("chỉ ô tô được đặt chỗ trước")
	ErrNgoaiKhoangDat   = errors.New("giờ đến nằm ngoài khoảng được đặt trước")
	ErrKhungGioKhongHop = errors.New("giờ đi dự kiến phải sau giờ đến")
)

// KiemTraHopLe kiểm tra một yêu cầu đặt chỗ theo QT1.
//
// spec: QT1 "Chỉ áp dụng cho ô tô, đặt trước từ 1 giờ đến 7 ngày."
func (c ChinhSachDatCho) KiemTraHopLe(loai chung.LoaiXe, now, gioDen, gioDi time.Time) error {
	if loai != chung.OTo {
		return ErrChiApDungOTo
	}
	if !gioDi.After(gioDen) {
		return ErrKhungGioKhongHop
	}
	truoc := gioDen.Sub(now)
	if truoc < c.DatTruocToiThieu || truoc > c.DatTruocToiDa {
		return fmt.Errorf("%w: đặt trước %s, cho phép từ %s đến %s",
			ErrNgoaiKhoangDat, truoc.Round(time.Minute), c.DatTruocToiThieu, c.DatTruocToiDa)
	}
	return nil
}

// TinhTienCoc tính tiền cọc từ phí dự kiến (phương thức tinhTienCoc() §6.1).
func (c ChinhSachDatCho) TinhTienCoc(phiDuKien chung.VND) chung.VND {
	return phiDuKien * chung.VND(c.TyLeCocPhanTram) / 100
}

// TinhTienHoan tính tiền hoàn khi khách hủy (phương thức tinhTienHoan() §6.1).
//
// spec: QT5 "Hủy trước giờ hẹn ít nhất 1 giờ được hoàn cọc. Hủy muộn hơn hoặc
// không đến thì mất cọc."
func (c ChinhSachDatCho) TinhTienHoan(tienCoc chung.VND, thoiDiemHuy, gioDen time.Time) chung.VND {
	if gioDen.Sub(thoiDiemHuy) >= c.HanHuy {
		return tienCoc
	}
	return 0
}
