package thanhtoan

import (
	"fmt"
	"time"

	"parking-flow/internal/entity/chung"
	"parking-flow/internal/fsm"
)

// TrangThaiHoanTien của một yêu cầu hoàn tiền.
type TrangThaiHoanTien string

const (
	ChoHoan TrangThaiHoanTien = "Chờ hoàn"
	DaHoan  TrangThaiHoanTien = "Đã hoàn"
)

// SuKienHoanTien làm yêu cầu hoàn tiền đổi trạng thái.
type SuKienHoanTien string

const (
	SKHoanThanhCong SuKienHoanTien = "Cổng thanh toán hoàn tiền thành công"
	SKHoanThatBai   SuKienHoanTien = "Hoàn tiền thất bại, chờ thử lại" // UC02 ngoại lệ
)

// MayTrangThaiHoanTien là vòng đời đề xuất cho YeuCauHoanTien (MF-10).
//
// spec: UC01 6b, UC02, UC03, UC08 3b, UC09 4c
var MayTrangThaiHoanTien = fsm.Machine[TrangThaiHoanTien, SuKienHoanTien]{
	Name:    "YeuCauHoanTien",
	Initial: ChoHoan,
	Final:   []TrangThaiHoanTien{DaHoan},
	Transitions: []fsm.Transition[TrangThaiHoanTien, SuKienHoanTien]{
		{From: ChoHoan, Event: SKHoanThanhCong, To: DaHoan},
		{From: ChoHoan, Event: SKHoanThatBai, To: ChoHoan},
	},
	Deviations: []fsm.Deviation{
		{
			Kind:     fsm.NewDiagram,
			Feedback: "MF-10",
			Reason:   "Spec không có lớp cho yêu cầu hoàn tiền, nhưng UC02 yêu cầu lưu lại để xử lý lại khi hoàn tiền thất bại",
		},
	},
}

// YeuCauHoanTien là một khoản tiền phải trả lại cho khách (lớp đề xuất ở MF-10).
// Mỗi yêu cầu gắn với giao dịch gốc, vì cổng thanh toán hoàn tiền theo giao dịch.
type YeuCauHoanTien struct {
	Ma            string
	MaGiaoDichGoc string
	SoTien        chung.VND
	LyDo          string
	TrangThai     TrangThaiHoanTien
	TaoLuc        time.Time
	SoLanThu      int
	LoiGanNhat    string
}

// TaoYeuCauHoanTien tạo yêu cầu "Chờ hoàn".
func TaoYeuCauHoanTien(ma string, goc *ThanhToan, soTien chung.VND, lyDo string, now time.Time) (*YeuCauHoanTien, error) {
	switch {
	case ma == "" || goc == nil:
		return nil, fmt.Errorf("%w: mã yêu cầu, giao dịch gốc", chung.ErrThieuThongTin)
	case !goc.ThanhCong():
		return nil, fmt.Errorf("%w: chỉ hoàn tiền cho giao dịch đã thành công", ErrThanhToanKhongHopLe)
	case soTien <= 0 || soTien > goc.SoTien:
		return nil, fmt.Errorf("%w: số tiền hoàn %s ngoài khoảng (0, %s]", ErrThanhToanKhongHopLe, soTien, goc.SoTien)
	}
	return &YeuCauHoanTien{
		Ma: ma, MaGiaoDichGoc: goc.MaGiaoDich, SoTien: soTien, LyDo: lyDo,
		TrangThai: MayTrangThaiHoanTien.Initial, TaoLuc: now,
	}, nil
}

// GhiNhanKetQua ghi nhận một lần thử hoàn tiền.
func (y *YeuCauHoanTien) GhiNhanKetQua(loi error) error {
	ev := SKHoanThanhCong
	if loi != nil {
		ev = SKHoanThatBai
		y.LoiGanNhat = loi.Error()
	}
	next, err := MayTrangThaiHoanTien.Fire(y.TrangThai, ev)
	if err != nil {
		return fmt.Errorf("yêu cầu hoàn tiền %s: %w", y.Ma, err)
	}
	y.SoLanThu++
	y.TrangThai = next
	return nil
}
