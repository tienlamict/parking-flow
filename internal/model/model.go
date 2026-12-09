// Package model gom mọi biểu đồ trạng thái của hệ thống vào một danh sách, để
// test đối chiếu với spec và công cụ sinh tài liệu dùng chung.
package model

import (
	"parking-flow/internal/entity/datcho"
	"parking-flow/internal/entity/luotgui"
	"parking-flow/internal/entity/odo"
	"parking-flow/internal/entity/suco"
	"parking-flow/internal/entity/thanhtoan"
	"parking-flow/internal/entity/vethang"
	"parking-flow/internal/fsm"
)

// StateMachines trả về mọi biểu đồ trạng thái, theo thứ tự mục trong spec.
func StateMachines() []fsm.Model {
	return []fsm.Model{
		datcho.MayTrangThai,
		vethang.MayTrangThai,
		luotgui.MayTrangThai,
		odo.MayTrangThai,
		thanhtoan.MayTrangThai,
		thanhtoan.MayTrangThaiHoanTien,
		suco.MayTrangThai,
	}
}
