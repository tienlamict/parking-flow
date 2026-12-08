// Package baido chứa thực thể BaiDo và KhuVuc (spec §6.1).
//
// Quan hệ hợp thành (composition) BaiDo *-- KhuVuc *-- ODo được hiện thực bằng
// con trỏ: khu vực sở hữu các ô của nó, ô không tồn tại ngoài khu vực. Các quan
// hệ kết hợp thông thường (ví dụ LuotGui -- KhuVuc) chỉ lưu mã, xem
// docs/design-model.md.
package baido

import (
	"errors"
	"fmt"

	"parking-flow/internal/entity/chung"
	"parking-flow/internal/entity/odo"
)

// BaiDo là bãi xe. Phạm vi spec §1.2 chỉ có một bãi.
type BaiDo struct {
	Ten    string
	DiaChi string
	KhuVuc []*KhuVuc
}

// TimKhuVuc tìm khu vực theo mã.
func (b *BaiDo) TimKhuVuc(ma string) (*KhuVuc, bool) {
	for _, kv := range b.KhuVuc {
		if kv.Ma == ma {
			return kv, true
		}
	}
	return nil, false
}

// KhuVuc là một khu trong bãi, phục vụ một loại xe.
//
// Ô tô: sức chứa là số ô, chia theo nhóm (QT2).
// Xe máy: không chia ô (§1.4); sức chứa là con số, trong đó SucChuaVeThang chỗ
// dành cho vé tháng (MF-07), phần còn lại cho khách vãng lai.
type KhuVuc struct {
	Ma     string
	Ten    string
	LoaiXe chung.LoaiXe
	// SucChua: với xe máy là sức chứa khai báo; với ô tô bằng số ô.
	SucChua int
	// SucChuaVeThang chỉ dùng cho xe máy (MF-07).
	SucChuaVeThang int
	DanhSachO      []*odo.ODo
	// xeMayDangGui đếm xe máy đang gửi theo nhóm (chỉ dùng cho khu xe máy).
	xeMayDangGui map[odo.NhomO]int
}

var ErrHetCho = errors.New("hết chỗ")

// NewKhuVucOTo tạo khu ô tô từ danh sách ô.
func NewKhuVucOTo(ma, ten string, cacO []*odo.ODo) *KhuVuc {
	return &KhuVuc{Ma: ma, Ten: ten, LoaiXe: chung.OTo, SucChua: len(cacO), DanhSachO: cacO}
}

// NewKhuVucXeMay tạo khu xe máy theo sức chứa.
func NewKhuVucXeMay(ma, ten string, sucChua, sucChuaVeThang int) *KhuVuc {
	return &KhuVuc{
		Ma: ma, Ten: ten, LoaiXe: chung.XeMay,
		SucChua: sucChua, SucChuaVeThang: sucChuaVeThang,
		xeMayDangGui: map[odo.NhomO]int{},
	}
}

// SoChoTheoNhom là tổng số chỗ của một nhóm, không kể ô đang bảo trì.
// Đây là trần cho QT2 (đặt chỗ) và QT8 (vé tháng).
func (k *KhuVuc) SoChoTheoNhom(nhom odo.NhomO) int {
	if k.LoaiXe == chung.XeMay {
		switch nhom {
		case odo.NhomVeThang:
			return k.SucChuaVeThang
		case odo.NhomVangLai:
			return k.SucChua - k.SucChuaVeThang
		default:
			return 0 // xe máy không đặt chỗ trước (QT1)
		}
	}
	n := 0
	for _, o := range k.DanhSachO {
		if o.NhomO == nhom && o.TrangThai != odo.BaoTri {
			n++
		}
	}
	return n
}

// DemChoTrong là số chỗ còn trống của một nhóm lúc này
// (phương thức demChoTrong() §6.1, UC11).
func (k *KhuVuc) DemChoTrong(nhom odo.NhomO) int {
	if k.LoaiXe == chung.XeMay {
		return k.SoChoTheoNhom(nhom) - k.xeMayDangGui[nhom]
	}
	n := 0
	for _, o := range k.DanhSachO {
		if o.NhomO == nhom && o.CoTheGan() {
			n++
		}
	}
	return n
}

// TimOTrong trả về ô trống đầu tiên của nhóm, hoặc ErrHetCho.
func (k *KhuVuc) TimOTrong(nhom odo.NhomO) (*odo.ODo, error) {
	if k.LoaiXe != chung.OTo {
		return nil, fmt.Errorf("khu %s không chia ô", k.Ma)
	}
	for _, o := range k.DanhSachO {
		if o.NhomO == nhom && o.CoTheGan() {
			return o, nil
		}
	}
	return nil, fmt.Errorf("khu %s, nhóm %s: %w", k.Ma, nhom, ErrHetCho)
}

// TimO tìm ô theo mã.
func (k *KhuVuc) TimO(ma string) (*odo.ODo, bool) {
	for _, o := range k.DanhSachO {
		if o.Ma == ma {
			return o, true
		}
	}
	return nil, false
}

// NhanXeMay ghi nhận một xe máy vào khu, theo nhóm.
func (k *KhuVuc) NhanXeMay(nhom odo.NhomO) error {
	if k.LoaiXe != chung.XeMay {
		return fmt.Errorf("khu %s không phải khu xe máy", k.Ma)
	}
	if k.DemChoTrong(nhom) <= 0 {
		return fmt.Errorf("khu %s, nhóm %s: %w", k.Ma, nhom, ErrHetCho)
	}
	k.xeMayDangGui[nhom]++
	return nil
}

// TraXeMay ghi nhận một xe máy rời khu.
func (k *KhuVuc) TraXeMay(nhom odo.NhomO) {
	if k.xeMayDangGui[nhom] > 0 {
		k.xeMayDangGui[nhom]--
	}
}
