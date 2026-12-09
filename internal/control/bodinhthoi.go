package control

import (
	"context"
	"errors"
)

// BoDinhThoi là tác nhân thời gian "Bộ định thời" (spec §2.2, UC03).
//
// Theo TK-09, các quy tắc thời gian đã được kiểm tra ngay khi dùng; Bộ định thời
// chỉ đưa trạng thái lưu trữ về đúng và chạy lại các việc chưa xong.
type BoDinhThoi struct {
	datCho    *DieuKhienDatCho
	veThang   *DieuKhienVeThang
	thanhToan *DieuKhienThanhToan
	odo       *QuanLyODo
}

// KetQuaChay tóm tắt một lần chạy.
type KetQuaChay struct {
	DatChoDoiTrangThai  int
	VeThangDoiTrangThai int
	GiaoDichDaDoiSoat   int
	YeuCauDaHoanTien    int
	OChoQuaLauDaTra     int
}

// Chay thực hiện một chu kỳ.
func (b *BoDinhThoi) Chay(ctx context.Context) (KetQuaChay, error) {
	var kq KetQuaChay
	var e1, e2, e3, e4 error
	kq.DatChoDoiTrangThai, e1 = b.datCho.XuLyQuaHan()     // UC03
	kq.VeThangDoiTrangThai, e2 = b.veThang.XuLyQuaHan()   // §7.2
	kq.GiaoDichDaDoiSoat, e3 = b.thanhToan.DoiSoat(ctx)   // UC10 4b
	kq.YeuCauDaHoanTien = b.thanhToan.ThuLaiHoanTien(ctx) // UC02 ngoại lệ
	kq.OChoQuaLauDaTra, e4 = b.odo.XuLyOChoQuaLau()       // MF-03
	return kq, errors.Join(e1, e2, e3, e4)
}
