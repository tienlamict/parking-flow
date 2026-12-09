package baido

import (
	"errors"
	"testing"
	"time"

	"parking-flow/internal/entity/odo"
)

func khuOTo() *KhuVuc {
	return NewKhuVucOTo("A", "Khu A", []*odo.ODo{
		odo.New("A-01", odo.NhomVangLai),
		odo.New("A-02", odo.NhomVangLai),
		odo.New("A-03", odo.NhomDatTruoc),
		odo.New("A-04", odo.NhomVeThang),
	})
}

// UC11: đếm chỗ trống theo nhóm; ô đã gán, có xe hoặc bảo trì không tính.
func TestDemChoTrong_OTo(t *testing.T) {
	k := khuOTo()
	if n := k.DemChoTrong(odo.NhomVangLai); n != 2 {
		t.Fatalf("muốn 2, nhận %d", n)
	}
	o, err := k.TimOTrong(odo.NhomVangLai)
	if err != nil {
		t.Fatal(err)
	}
	_ = o.Gan(time.Now())
	a2, _ := k.TimO("A-02")
	_ = a2.CapNhatTrangThai(odo.SKDatBaoTri)
	if n := k.DemChoTrong(odo.NhomVangLai); n != 0 {
		t.Fatalf("muốn 0, nhận %d", n)
	}
	if n := k.SoChoTheoNhom(odo.NhomVangLai); n != 1 {
		t.Fatalf("ô bảo trì không tính vào sức chứa, muốn 1, nhận %d", n)
	}
	if _, err := k.TimOTrong(odo.NhomVangLai); !errors.Is(err, ErrHetCho) {
		t.Fatalf("muốn ErrHetCho, nhận %v", err)
	}
}

// MF-07: khu xe máy chia sức chứa giữa vé tháng và vãng lai.
func TestKhuXeMay(t *testing.T) {
	k := NewKhuVucXeMay("XM", "Khu xe máy", 3, 1)
	if k.SoChoTheoNhom(odo.NhomVangLai) != 2 || k.SoChoTheoNhom(odo.NhomVeThang) != 1 {
		t.Fatal("chia sức chứa sai")
	}
	for range 2 {
		if err := k.NhanXeMay(odo.NhomVangLai); err != nil {
			t.Fatal(err)
		}
	}
	if err := k.NhanXeMay(odo.NhomVangLai); !errors.Is(err, ErrHetCho) {
		t.Fatalf("khách vãng lai không dùng chỗ vé tháng, muốn ErrHetCho, nhận %v", err)
	}
	if err := k.NhanXeMay(odo.NhomVeThang); err != nil {
		t.Fatal(err)
	}
	k.TraXeMay(odo.NhomVangLai)
	if n := k.DemChoTrong(odo.NhomVangLai); n != 1 {
		t.Fatalf("muốn 1, nhận %d", n)
	}
}
