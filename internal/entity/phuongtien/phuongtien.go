// Package phuongtien chứa thực thể PhuongTien (spec §6.1).
package phuongtien

import (
	"fmt"

	"parking-flow/internal/entity/chung"
)

// PhuongTien là một xe, nhận diện bằng biển số.
//
// spec: §6.1, §6.2 "PhuongTien của khách vãng lai có thể không gắn với TaiXe nào"
type PhuongTien struct {
	BienSo string
	LoaiXe chung.LoaiXe
	// TaiXeMa rỗng khi xe của khách vãng lai (quan hệ "sở hữu" 0..1 trong §6.1).
	TaiXeMa string
}

// New tạo phương tiện với biển số đã chuẩn hóa.
func New(bienSo string, loai chung.LoaiXe, taiXeMa string) (PhuongTien, error) {
	bs := chung.ChuanHoaBienSo(bienSo)
	if bs == "" {
		return PhuongTien{}, fmt.Errorf("%w: biển số", chung.ErrThieuThongTin)
	}
	if loai != chung.OTo && loai != chung.XeMay {
		return PhuongTien{}, fmt.Errorf("loại xe không hợp lệ: %q", loai)
	}
	return PhuongTien{BienSo: bs, LoaiXe: loai, TaiXeMa: taiXeMa}, nil
}

// LaVangLai cho biết xe không thuộc tài khoản tài xế nào.
func (p PhuongTien) LaVangLai() bool { return p.TaiXeMa == "" }
