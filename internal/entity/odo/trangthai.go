// Package odo chứa thực thể ODo (ô đỗ, spec §6.1) và vòng đời của nó (spec §7.4).
package odo

import "parking-flow/internal/fsm"

// TrangThai của một ô đỗ. Giá trị chuỗi trùng nhãn trong spec §7.4.
type TrangThai string

const (
	Trong  TrangThai = "Trống"
	DaGan  TrangThai = "Đã gán"
	CoXe   TrangThai = "Có xe"
	BaoTri TrangThai = "Bảo trì"
)

// SuKien làm ô đỗ đổi trạng thái.
type SuKien string

const (
	SKGanO             SuKien = "Xe qua cổng được gán ô"     // UC08 bước 4
	SKCamBienCoXe      SuKien = "Cảm biến báo có xe"         // UC08 bước 7
	SKXeDoOKhac        SuKien = "Xe đỗ ở ô khác"             // UC08 7a, ô đã gán
	SKXeKhacDoSaiO     SuKien = "Xe khác đỗ sai ô"           // UC08 7a, ô thực tế
	SKCamBienTrong     SuKien = "Cảm biến báo trống"         // UC09
	SKDatBaoTri        SuKien = "Quản lý đặt bảo trì"        // UC13
	SKKetThucBaoTri    SuKien = "Kết thúc bảo trì"           // UC13
	SKQuaThoiGianChoXe SuKien = "Quá thời gian chờ xe vào ô" // MF-03
)

// MayTrangThai là biểu đồ trạng thái spec §7.4 ở dạng chạy được.
// Ô đỗ không có trạng thái kết thúc: vòng đời của ô kéo dài như bãi xe.
//
// spec: §7.4, UC08, UC09, UC13
var MayTrangThai = fsm.Machine[TrangThai, SuKien]{
	Name:        "ODo",
	SpecSection: "7.4",
	Initial:     Trong,
	Transitions: []fsm.Transition[TrangThai, SuKien]{
		{From: Trong, Event: SKGanO, To: DaGan},
		{From: DaGan, Event: SKCamBienCoXe, To: CoXe},
		{From: DaGan, Event: SKXeDoOKhac, To: Trong},
		{From: DaGan, Event: SKQuaThoiGianChoXe, To: Trong},
		{From: Trong, Event: SKXeKhacDoSaiO, To: CoXe},
		{From: CoXe, Event: SKCamBienTrong, To: Trong},
		{From: Trong, Event: SKDatBaoTri, To: BaoTri},
		{From: BaoTri, Event: SKKetThucBaoTri, To: Trong},
	},
	Deviations: []fsm.Deviation{
		{
			Kind:     fsm.Added,
			Edge:     fsm.EdgeOf(DaGan, Trong, SKQuaThoiGianChoXe),
			Feedback: "MF-03",
			Reason:   "Nếu cảm biến không bao giờ báo có xe, ô bị kẹt ở Đã gán và mất chỗ vĩnh viễn",
		},
	},
}
