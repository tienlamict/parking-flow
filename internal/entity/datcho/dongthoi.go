package datcho

import (
	"slices"
	"time"

	"parking-flow/internal/entity/chung"
)

// SoChoCanDongThoi trả về số chỗ đặt trước bị chiếm cùng lúc nhiều nhất trong
// khung giờ, bởi các đặt chỗ còn giữ chỗ tại thời điểm now.
//
// Không thể chỉ đếm số đặt chỗ giao với khung giờ: hai đặt chỗ 8–9 giờ và 10–11
// giờ đều giao với khung 8–11 giờ nhưng chỉ cần một chỗ. Hàm quét các mốc bắt
// đầu, kết thúc để tìm số đặt chỗ chồng nhau lớn nhất.
//
// spec: QT2, QT3, PCN4
func SoChoCanDongThoi(ds []*DatCho, khung chung.KhoangThoiGian, now time.Time) int {
	type moc struct {
		t     time.Time
		delta int
	}
	var mocs []moc
	for _, d := range ds {
		if !d.DangGiuCho(now) || !d.KhungGio().Giao(khung) {
			continue
		}
		tu, den := d.GioDen, d.GioDiDuKien
		if tu.Before(khung.Tu) {
			tu = khung.Tu
		}
		if den.After(khung.Den) {
			den = khung.Den
		}
		mocs = append(mocs, moc{tu, +1}, moc{den, -1})
	}
	// Cùng thời điểm thì xử lý kết thúc trước bắt đầu: [8, 9) và [9, 10) không chồng nhau.
	slices.SortFunc(mocs, func(a, b moc) int {
		if c := a.t.Compare(b.t); c != 0 {
			return c
		}
		return a.delta - b.delta
	})
	dang, maxDang := 0, 0
	for _, m := range mocs {
		dang += m.delta
		maxDang = max(maxDang, dang)
	}
	return maxDang
}
