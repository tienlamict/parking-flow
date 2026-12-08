// Package datcho chứa thực thể DatCho (spec §6.1) và vòng đời của nó (spec §7.1).
package datcho

import "parking-flow/internal/fsm"

// TrangThai của một đặt chỗ. Giá trị chuỗi trùng nhãn trong spec §7.1.
type TrangThai string

const (
	ChoDatCoc TrangThai = "Chờ đặt cọc"
	DaXacNhan TrangThai = "Đã xác nhận"
	DaNhanCho TrangThai = "Đã nhận chỗ"
	HetHan    TrangThai = "Hết hạn"
	DaHuy     TrangThai = "Đã hủy"
	KhongDen  TrangThai = "Không đến"
)

// SuKien làm đặt chỗ đổi trạng thái. Giá trị chuỗi trùng nhãn mũi tên.
type SuKien string

const (
	SKDatCocThanhCong  SuKien = "Đặt cọc thành công"      // UC01 bước 7
	SKQua10PhutChuaCoc SuKien = "Quá 10 phút chưa cọc"    // UC03
	SKXeVaoBai         SuKien = "Xe đúng biển số vào bãi" // UC08 bước 4
	SKKhachHuy         SuKien = "Khách hủy"               // UC02, hoàn cọc theo QT5
	SKBaiKhongConCho   SuKien = "Bãi không còn chỗ"       // UC08 3b, hoàn toàn bộ cọc
	SKQuaGioHen30Phut  SuKien = "Quá giờ hẹn 30 phút"     // UC03, QT12, mất cọc theo QT5
)

// MayTrangThai là biểu đồ trạng thái spec §7.1 ở dạng chạy được.
//
// spec: §7.1, UC01, UC02, UC03, UC08
var MayTrangThai = fsm.Machine[TrangThai, SuKien]{
	Name:        "DatCho",
	SpecSection: "7.1",
	Initial:     ChoDatCoc,
	Final:       []TrangThai{DaNhanCho, HetHan, DaHuy, KhongDen},
	Transitions: []fsm.Transition[TrangThai, SuKien]{
		{From: ChoDatCoc, Event: SKDatCocThanhCong, To: DaXacNhan},
		{From: ChoDatCoc, Event: SKQua10PhutChuaCoc, To: HetHan},
		{From: DaXacNhan, Event: SKXeVaoBai, To: DaNhanCho},
		{From: DaXacNhan, Event: SKKhachHuy, To: DaHuy},
		{From: DaXacNhan, Event: SKBaiKhongConCho, To: DaHuy},
		{From: DaXacNhan, Event: SKQuaGioHen30Phut, To: KhongDen},
	},
	Deviations: []fsm.Deviation{
		{
			Kind:     fsm.Removed,
			Edge:     fsm.Edge{From: string(DaXacNhan), To: string(DaHuy), Label: "Khách hủy hoặc bãi không còn chỗ"},
			Feedback: "MF-05",
			Reason:   "Một mũi tên gộp hai sự kiện có cách hoàn tiền khác nhau",
		},
		{
			Kind:     fsm.Added,
			Edge:     fsm.EdgeOf(DaXacNhan, DaHuy, SKKhachHuy),
			Feedback: "MF-05",
			Reason:   "Khách hủy: hoàn cọc theo QT5",
		},
		{
			Kind:     fsm.Added,
			Edge:     fsm.EdgeOf(DaXacNhan, DaHuy, SKBaiKhongConCho),
			Feedback: "MF-05",
			Reason:   "Bãi hết chỗ khi xe đến (UC08 3b): luôn hoàn toàn bộ cọc",
		},
	},
}
