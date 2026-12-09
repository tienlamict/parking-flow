package odo

import (
	"fmt"
	"time"
)

// NhomO là cách chia ô đỗ ô tô (spec §1.3, QT2).
type NhomO string

const (
	NhomVangLai  NhomO = "Vãng lai"
	NhomDatTruoc NhomO = "Đặt trước"
	NhomVeThang  NhomO = "Vé tháng"
)

// ODo là một ô đỗ ô tô có cảm biến (spec §6.1). Khu xe máy không chia ô.
//
// Trạng thái chỉ đổi qua MayTrangThai, nên mọi thao tác dưới đây đều bị từ
// chối nếu biểu đồ §7.4 không có mũi tên tương ứng.
type ODo struct {
	Ma        string
	NhomO     NhomO
	TrangThai TrangThai
	// GanLuc: lúc ô được gán cho xe, dùng cho MF-03.
	GanLuc time.Time
	// CapNhatLuc: lần cuối trạng thái ô thay đổi hoặc cảm biến báo tín hiệu (UC11).
	CapNhatLuc time.Time
}

// New tạo ô ở trạng thái khởi đầu "Trống".
func New(ma string, nhom NhomO) *ODo {
	return &ODo{Ma: ma, NhomO: nhom, TrangThai: MayTrangThai.Initial}
}

// CapNhatTrangThai áp dụng một sự kiện lên ô (phương thức capNhatTrangThai() §6.1).
func (o *ODo) CapNhatTrangThai(ev SuKien) error {
	next, err := MayTrangThai.Fire(o.TrangThai, ev)
	if err != nil {
		return fmt.Errorf("ô %s: %w", o.Ma, err)
	}
	o.TrangThai = next
	return nil
}

// Gan gán ô cho xe vừa qua cổng vào (phương thức gan() §6.1, UC08 bước 4).
func (o *ODo) Gan(now time.Time) error {
	if err := o.CapNhatTrangThai(SKGanO); err != nil {
		return err
	}
	o.GanLuc, o.CapNhatLuc = now, now
	return nil
}

// ChoXeQuaLau cho biết ô đã gán quá lâu mà cảm biến chưa báo có xe (MF-03).
func (o *ODo) ChoXeQuaLau(now time.Time, toiDa time.Duration) bool {
	return o.TrangThai == DaGan && now.Sub(o.GanLuc) > toiDa
}

// CoTheGan cho biết ô có đang trống để gán không.
func (o *ODo) CoTheGan() bool { return MayTrangThai.Can(o.TrangThai, SKGanO) }
