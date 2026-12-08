package datcho

import (
	"testing"
	"time"

	"parking-flow/internal/entity/chung"
)

func datChoTrongKhung(t *testing.T, ma string, tuGio, denGio int) *DatCho {
	t.Helper()
	d := &DatCho{
		Ma: ma, BienSo: ma, TrangThai: DaXacNhan,
		GioDen:      chung.Luc(2026, 12, 9, tuGio, 0),
		GioDiDuKien: chung.Luc(2026, 12, 9, denGio, 0),
	}
	return d
}

func TestSoChoCanDongThoi(t *testing.T) {
	ds := []*DatCho{
		datChoTrongKhung(t, "A", 8, 9),
		datChoTrongKhung(t, "B", 10, 11),
		datChoTrongKhung(t, "C", 9, 10),
	}
	khung := chung.KhoangThoiGian{Tu: chung.Luc(2026, 12, 9, 8, 0), Den: chung.Luc(2026, 12, 9, 11, 0)}
	if n := SoChoCanDongThoi(ds, khung, luc8); n != 1 {
		t.Fatalf("ba đặt chỗ nối tiếp chỉ cần 1 chỗ, nhận %d", n)
	}

	ds = append(ds, datChoTrongKhung(t, "D", 8, 11))
	if n := SoChoCanDongThoi(ds, khung, luc8); n != 2 {
		t.Fatalf("muốn 2, nhận %d", n)
	}

	// Đặt chỗ ngoài khung không tính.
	ngoai := []*DatCho{datChoTrongKhung(t, "E", 12, 14)}
	if n := SoChoCanDongThoi(ngoai, khung, luc8); n != 0 {
		t.Fatalf("muốn 0, nhận %d", n)
	}
}

// Đặt chỗ đã hết thời gian giữ không chiếm chỗ (TK-09).
func TestSoChoCanDongThoi_BoQuaDatChoHetGiu(t *testing.T) {
	d := datChoTrongKhung(t, "A", 8, 11)
	d.TrangThai = ChoDatCoc
	d.HetHanGiu = luc8.Add(10 * time.Minute)
	khung := d.KhungGio()
	if n := SoChoCanDongThoi([]*DatCho{d}, khung, luc8); n != 1 {
		t.Fatalf("còn trong thời gian giữ: muốn 1, nhận %d", n)
	}
	if n := SoChoCanDongThoi([]*DatCho{d}, khung, luc8.Add(11*time.Minute)); n != 0 {
		t.Fatalf("hết thời gian giữ: muốn 0, nhận %d", n)
	}
}
