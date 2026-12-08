// Package luotgui chứa thực thể LuotGui (spec §6.1) và vòng đời của nó (spec §7.3).
package luotgui

import "parking-flow/internal/fsm"

// TrangThai của một lượt gửi. Giá trị chuỗi trùng nhãn trong spec §7.3.
type TrangThai string

const (
	DangGui      TrangThai = "Đang gửi"
	ChoThanhToan TrangThai = "Chờ thanh toán"
	DaThanhToan  TrangThai = "Đã thanh toán"
	SuCo         TrangThai = "Sự cố"
	HoanTat      TrangThai = "Hoàn tất"
)

// SuKien làm lượt gửi đổi trạng thái.
type SuKien string

const (
	SKConTienPhaiTra       SuKien = "Tính phí, còn tiền phải trả"       // UC09 bước 5
	SKKhongConTienPhaiTra  SuKien = "Tính phí, không còn tiền phải trả" // UC09 4a, 4b, 4c
	SKThanhToanThanhCong   SuKien = "Thanh toán thành công"             // UC10
	SKQua15PhutPhatSinh    SuKien = "Quá 15 phút, có phí phát sinh"     // QT15
	SKXeDaQuaCong          SuKien = "Camera xác nhận xe đã qua cổng"    // UC09 bước 7
	SKMatVeHoacKhongKhop   SuKien = "Mất vé hoặc không khớp biển số"    // UC09 3a, 3b
	SKXacMinhConTien       SuKien = "Đã xác minh, còn tiền phải trả"    // UC12
	SKBarrierKhongMo       SuKien = "Barrier không mở"                  // UC09 6a
	SKXuLyXongKhongConTien SuKien = "Đã xử lý, không còn tiền phải trả" // UC12
)

// MayTrangThai là biểu đồ trạng thái spec §7.3 ở dạng chạy được.
//
// spec: §7.3, UC08, UC09, UC10, UC12, QT15
var MayTrangThai = fsm.Machine[TrangThai, SuKien]{
	Name:        "LuotGui",
	SpecSection: "7.3",
	Initial:     DangGui,
	Final:       []TrangThai{HoanTat},
	Transitions: []fsm.Transition[TrangThai, SuKien]{
		{From: DangGui, Event: SKConTienPhaiTra, To: ChoThanhToan},
		{From: DangGui, Event: SKKhongConTienPhaiTra, To: DaThanhToan},
		{From: ChoThanhToan, Event: SKThanhToanThanhCong, To: DaThanhToan},
		{From: DaThanhToan, Event: SKQua15PhutPhatSinh, To: ChoThanhToan},
		{From: DaThanhToan, Event: SKXeDaQuaCong, To: HoanTat},
		{From: DangGui, Event: SKMatVeHoacKhongKhop, To: SuCo},
		{From: ChoThanhToan, Event: SKMatVeHoacKhongKhop, To: SuCo},
		{From: DaThanhToan, Event: SKMatVeHoacKhongKhop, To: SuCo},
		{From: SuCo, Event: SKXacMinhConTien, To: ChoThanhToan},
		{From: DaThanhToan, Event: SKBarrierKhongMo, To: SuCo},
		{From: SuCo, Event: SKXuLyXongKhongConTien, To: DaThanhToan},
	},
	Deviations: []fsm.Deviation{
		{
			Kind:     fsm.Added,
			Edge:     fsm.EdgeOf(ChoThanhToan, SuCo, SKMatVeHoacKhongKhop),
			Feedback: "MF-01",
			Reason:   "Tài xế xem phí trước qua ứng dụng nên lượt gửi đã ở Chờ thanh toán khi quét vé tại cổng",
		},
		{
			Kind:     fsm.Added,
			Edge:     fsm.EdgeOf(DaThanhToan, SuCo, SKMatVeHoacKhongKhop),
			Feedback: "MF-01",
			Reason:   "Tài xế trả trước qua ứng dụng (UC09 4a) nên lượt gửi đã ở Đã thanh toán khi quét vé tại cổng",
		},
	},
}
