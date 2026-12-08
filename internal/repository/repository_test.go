package repository

import (
	"errors"
	"sync"
	"testing"
)

type sp struct {
	ma  string
	gia int
}

func TestBoNho(t *testing.T) {
	k := NewBoNho("sản phẩm", func(s sp) string { return s.ma })
	if err := k.Them(sp{"a", 1}); err != nil {
		t.Fatal(err)
	}
	if err := k.Them(sp{"a", 2}); !errors.Is(err, ErrDaTonTai) {
		t.Fatalf("muốn ErrDaTonTai, nhận %v", err)
	}

	v, _ := k.Lay("a")
	v.gia = 99 // sửa bản sao chưa lưu thì không đổi dữ liệu trong kho
	if v2, _ := k.Lay("a"); v2.gia != 1 {
		t.Fatal("Lay phải trả về bản sao")
	}
	if err := k.Luu(v); err != nil {
		t.Fatal(err)
	}
	if v2, _ := k.Lay("a"); v2.gia != 99 {
		t.Fatal("Luu không ghi đè")
	}

	if _, err := k.Lay("b"); !errors.Is(err, ErrKhongTimThay) {
		t.Fatalf("muốn ErrKhongTimThay, nhận %v", err)
	}
	if err := k.Luu(sp{"b", 1}); !errors.Is(err, ErrKhongTimThay) {
		t.Fatalf("muốn ErrKhongTimThay, nhận %v", err)
	}
	_ = k.Them(sp{"c", 5})
	if ds := k.Loc(func(s sp) bool { return s.gia > 10 }); len(ds) != 1 || ds[0].ma != "a" {
		t.Fatalf("Loc sai: %v", ds)
	}
}

func TestKhoaTheoTen_LoaiTru(t *testing.T) {
	k := NewKhoaTheoTen()
	dem := 0
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mo := k.Khoa("x")
			defer mo()
			v := dem
			v++
			dem = v
		}()
	}
	wg.Wait()
	if dem != 100 {
		t.Fatalf("khóa không loại trừ: %d", dem)
	}
}
