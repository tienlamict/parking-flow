// Package thanhtoan chứa thực thể ThanhToan (spec §6.1) và vòng đời của nó.
// Spec chưa có biểu đồ trạng thái cho ThanhToan; biểu đồ dưới đây là đề xuất
// mới, rút ra từ các luồng của UC10 (xem MF-11).
package thanhtoan

import "parking-flow/internal/fsm"

// TrangThai của một giao dịch thanh toán.
type TrangThai string

const (
	ChoXuLy    TrangThai = "Chờ xử lý"
	ThanhCong  TrangThai = "Thành công"
	ThatBai    TrangThai = "Thất bại"
	ChoDoiSoat TrangThai = "Chờ đối soát"
)

// SuKien làm giao dịch đổi trạng thái.
type SuKien string

const (
	SKCongBaoThanhCong       SuKien = "Cổng thanh toán báo thành công" // UC10 bước 4
	SKNhanVienXacNhanTienMat SuKien = "Nhân viên xác nhận tiền mặt"    // UC10 2a
	SKCongBaoThatBai         SuKien = "Cổng thanh toán báo thất bại"   // UC10 4a
	SKKhongNhanDuocPhanHoi   SuKien = "Không nhận được phản hồi"       // UC10 4b
	SKTruyVanLaiThanhCong    SuKien = "Truy vấn lại: thành công"       // UC10 4b
	SKTruyVanLaiThatBai      SuKien = "Truy vấn lại: thất bại"         // UC10 4b
)

// MayTrangThai là vòng đời đề xuất cho ThanhToan.
//
// UC10 4c (thông báo trùng) không có mũi tên: thông báo thứ hai đến khi giao
// dịch đã ở trạng thái kết thúc nên bị từ chối, lớp điều khiển bỏ qua nó (PCN5).
//
// spec: UC10, PCN5
var MayTrangThai = fsm.Machine[TrangThai, SuKien]{
	Name:    "ThanhToan",
	Initial: ChoXuLy,
	Final:   []TrangThai{ThanhCong, ThatBai},
	Transitions: []fsm.Transition[TrangThai, SuKien]{
		{From: ChoXuLy, Event: SKCongBaoThanhCong, To: ThanhCong},
		{From: ChoXuLy, Event: SKNhanVienXacNhanTienMat, To: ThanhCong},
		{From: ChoXuLy, Event: SKCongBaoThatBai, To: ThatBai},
		{From: ChoXuLy, Event: SKKhongNhanDuocPhanHoi, To: ChoDoiSoat},
		{From: ChoDoiSoat, Event: SKTruyVanLaiThanhCong, To: ThanhCong},
		{From: ChoDoiSoat, Event: SKTruyVanLaiThatBai, To: ThatBai},
	},
	Deviations: []fsm.Deviation{
		{
			Kind:     fsm.NewDiagram,
			Feedback: "MF-11",
			Reason:   "Spec có trạng thái \"Thành công\" cho ThanhToan nhưng chưa có biểu đồ; UC10 4b cần trạng thái chờ đối soát",
		},
	},
}
