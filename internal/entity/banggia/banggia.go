// Package banggia chứa thực thể BangGia (spec §6.1) và quy tắc tính tiền
// QT13, QT14.
package banggia

import (
	"errors"
	"fmt"
	"time"

	"parking-flow/internal/entity/chung"
)

// BangGia là bảng giá của một loại xe trong một khoảng hiệu lực.
//
// So với §6.1 (chỉ có donGia), bảng giá cần thêm thuộc tính để đủ cho QT13,
// QT16 và giá vé tháng; xem quyết định thiết kế TK-07 trong docs/design-model.md.
type BangGia struct {
	Ma     string
	LoaiXe chung.LoaiXe
	// HieuLucTu, HieuLucDen: khoảng [Tu, Den). HieuLucDen rỗng nghĩa là chưa có ngày kết thúc.
	HieuLucTu  time.Time
	HieuLucDen time.Time
	// DonGia: ô tô là giá mỗi giờ; xe máy là giá một lượt ban ngày.
	DonGia chung.VND
	// DonGiaQuaDem: giá một lượt qua đêm, chỉ dùng cho xe máy (QT13).
	DonGiaQuaDem chung.VND
	// GioBatDauNgay, GioKetThucNgay: khung ban ngày của xe máy, mặc định 6 và 18 (MF-06).
	GioBatDauNgay  int
	GioKetThucNgay int
	// PhuThuMatVe theo QT16.
	PhuThuMatVe chung.VND
	// GiaVeThang cho 30 ngày (QT7).
	GiaVeThang chung.VND
}

// DongPhi là một dòng diễn giải trong kết quả tính tiền.
type DongPhi struct {
	MoTa   string
	SoTien chung.VND
}

// MacDinh trả về bảng giá theo giá trị tạm trong plan.md §13.
func MacDinh(ma string, loai chung.LoaiXe, hieuLucTu time.Time) BangGia {
	bg := BangGia{Ma: ma, LoaiXe: loai, HieuLucTu: hieuLucTu, GioBatDauNgay: 6, GioKetThucNgay: 18}
	switch loai {
	case chung.OTo:
		bg.DonGia, bg.PhuThuMatVe, bg.GiaVeThang = 30_000, 200_000, 1_500_000
	case chung.XeMay:
		bg.DonGia, bg.DonGiaQuaDem, bg.PhuThuMatVe, bg.GiaVeThang = 5_000, 10_000, 50_000, 120_000
	}
	return bg
}

// KhoangHieuLuc trả về khoảng hiệu lực; HieuLucDen rỗng được coi là rất xa.
func (b BangGia) KhoangHieuLuc() chung.KhoangThoiGian {
	den := b.HieuLucDen
	if den.IsZero() {
		den = time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	return chung.KhoangThoiGian{Tu: b.HieuLucTu, Den: den}
}

// ApDungTai cho biết bảng giá có hiệu lực tại thời điểm t không.
func (b BangGia) ApDungTai(t time.Time) bool {
	k := b.KhoangHieuLuc()
	return !t.Before(k.Tu) && t.Before(k.Den)
}

// TinhTien tính phí gửi trong khoảng [tu, den) theo QT13, kèm diễn giải.
// Khoảng rỗng hoặc âm có phí bằng 0.
//
// spec: QT13
func (b BangGia) TinhTien(tu, den time.Time) (chung.VND, []DongPhi) {
	if !den.After(tu) {
		return 0, nil
	}
	switch b.LoaiXe {
	case chung.OTo:
		// Ô tô: theo giờ, làm tròn lên.
		soGio := int64((den.Sub(tu) + time.Hour - 1) / time.Hour)
		tien := chung.VND(soGio) * b.DonGia
		return tien, []DongPhi{{fmt.Sprintf("Ô tô %d giờ × %s", soGio, b.DonGia), tien}}
	case chung.XeMay:
		// Xe máy: theo lượt. Mỗi đêm đi qua tính một lượt qua đêm; nếu không
		// đi qua đêm nào thì tính một lượt ban ngày (MF-06).
		soDem := b.demSoDem(tu, den)
		if soDem == 0 {
			return b.DonGia, []DongPhi{{"Xe máy 1 lượt ban ngày", b.DonGia}}
		}
		tien := chung.VND(soDem) * b.DonGiaQuaDem
		return tien, []DongPhi{{fmt.Sprintf("Xe máy %d lượt qua đêm × %s", soDem, b.DonGiaQuaDem), tien}}
	}
	return 0, nil
}

// demSoDem đếm số khung đêm [GioKetThucNgay hôm nay, GioBatDauNgay hôm sau)
// có giao với [tu, den).
func (b BangGia) demSoDem(tu, den time.Time) int {
	tu, den = tu.In(chung.GioVietNam), den.In(chung.GioVietNam)
	y, m, d := tu.Date()
	// Khung đêm đầu tiên có thể giao: bắt đầu từ tối hôm trước.
	batDau := time.Date(y, m, d-1, b.GioKetThucNgay, 0, 0, 0, chung.GioVietNam)
	doDai := time.Duration(24-b.GioKetThucNgay+b.GioBatDauNgay) * time.Hour
	luot := chung.KhoangThoiGian{Tu: tu, Den: den}
	n := 0
	for !batDau.After(den) {
		if luot.Giao(chung.KhoangThoiGian{Tu: batDau, Den: batDau.Add(doDai)}) {
			n++
		}
		batDau = batDau.AddDate(0, 0, 1)
	}
	return n
}

var (
	ErrKhongCoBangGia = errors.New("không có bảng giá hiệu lực")
	ErrTrungHieuLuc   = errors.New("hai bảng giá trùng thời gian hiệu lực")
)

// ChonBangGia chọn bảng giá có hiệu lực tại thời điểm xe vào.
//
// spec: QT14 "Lượt gửi áp dụng bảng giá có hiệu lực tại thời điểm xe vào."
func ChonBangGia(ds []BangGia, loai chung.LoaiXe, thoiDiemVao time.Time) (BangGia, error) {
	for _, bg := range ds {
		if bg.LoaiXe == loai && bg.ApDungTai(thoiDiemVao) {
			return bg, nil
		}
	}
	return BangGia{}, fmt.Errorf("%w cho %s lúc %s", ErrKhongCoBangGia, loai, thoiDiemVao.Format("02/01/2006 15:04"))
}

// KiemTraTrungHieuLuc kiểm tra bảng giá mới không trùng thời gian hiệu lực
// với bảng giá cùng loại xe đã có.
//
// spec: UC14 ngoại lệ "Hai bảng giá trùng thời gian hiệu lực"
func KiemTraTrungHieuLuc(daCo []BangGia, moi BangGia) error {
	for _, bg := range daCo {
		if bg.LoaiXe == moi.LoaiXe && bg.KhoangHieuLuc().Giao(moi.KhoangHieuLuc()) {
			return fmt.Errorf("%w: %s và %s", ErrTrungHieuLuc, bg.Ma, moi.Ma)
		}
	}
	return nil
}
