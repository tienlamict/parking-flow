// Package vethang chứa thực thể VeThang (spec §6.1) và vòng đời của nó (spec §7.2).
package vethang

import "parking-flow/internal/fsm"

// TrangThai của một vé tháng. Giá trị chuỗi trùng nhãn trong spec §7.2.
type TrangThai string

const (
	ChoThanhToan TrangThai = "Chờ thanh toán"
	HieuLuc      TrangThai = "Hiệu lực"
	HetHan       TrangThai = "Hết hạn"
	BiKhoa       TrangThai = "Bị khóa"
	// DaHuy không có trong spec, xem MF-12.
	DaHuy TrangThai = "Đã hủy"
)

// SuKien làm vé tháng đổi trạng thái.
type SuKien string

const (
	SKThanhToanThanhCong SuKien = "Thanh toán thành công" // UC04
	SKQuaHanThanhToan    SuKien = "Quá hạn thanh toán"    // Bộ định thời
	SKGiaHanSom          SuKien = "Gia hạn sớm"           // UC05, QT9
	SKDenNgayHetHan      SuKien = "Đến ngày hết hạn"      // Bộ định thời
	SKGiaHan             SuKien = "Gia hạn"               // UC05, QT9
	SKKhoa               SuKien = "Quản lý khóa"          // UC07
	SKMoKhoa             SuKien = "Mở khóa, vé còn hạn"   // UC07
)

// MayTrangThai là biểu đồ trạng thái spec §7.2 ở dạng chạy được.
//
// spec: §7.2, UC04, UC05, UC07
var MayTrangThai = fsm.Machine[TrangThai, SuKien]{
	Name:        "VeThang",
	SpecSection: "7.2",
	Initial:     ChoThanhToan,
	Final:       []TrangThai{DaHuy},
	Transitions: []fsm.Transition[TrangThai, SuKien]{
		{From: ChoThanhToan, Event: SKThanhToanThanhCong, To: HieuLuc},
		{From: ChoThanhToan, Event: SKQuaHanThanhToan, To: DaHuy},
		{From: HieuLuc, Event: SKGiaHanSom, To: HieuLuc},
		{From: HieuLuc, Event: SKDenNgayHetHan, To: HetHan},
		{From: HetHan, Event: SKGiaHan, To: HieuLuc},
		{From: HieuLuc, Event: SKKhoa, To: BiKhoa},
		{From: BiKhoa, Event: SKMoKhoa, To: HieuLuc},
		{From: BiKhoa, Event: SKDenNgayHetHan, To: HetHan},
	},
	Deviations: []fsm.Deviation{
		{
			Kind:     fsm.Removed,
			Edge:     fsm.Edge{From: string(ChoThanhToan), To: fsm.PseudoState, Label: string(SKQuaHanThanhToan)},
			Feedback: "MF-12",
			Reason:   "Vé quá hạn thanh toán không bị xóa mà giữ lại để tra cứu và kiểm toán",
		},
		{
			Kind:     fsm.Added,
			Edge:     fsm.EdgeOf(ChoThanhToan, DaHuy, SKQuaHanThanhToan),
			Feedback: "MF-12",
			Reason:   "Thay mũi tên tới [*] bằng trạng thái Đã hủy",
		},
		{
			Kind:     fsm.Added,
			Edge:     fsm.Edge{From: string(DaHuy), To: fsm.PseudoState},
			Feedback: "MF-12",
			Reason:   "Đã hủy là trạng thái kết thúc",
		},
	},
}
