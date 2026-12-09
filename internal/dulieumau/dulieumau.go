// Package dulieumau tạo bãi xe mẫu dùng chung cho test nghiệm thu và demo.
package dulieumau

import (
	"fmt"

	"parking-flow/internal/entity/baido"
	"parking-flow/internal/entity/banggia"
	"parking-flow/internal/entity/chung"
	"parking-flow/internal/entity/odo"
)

// BatDau là thời điểm bắt đầu các kịch bản demo: 08:00 ngày 08/12/2026.
var BatDau = chung.Luc(2026, 12, 8, 8, 0)

// BaiDo tạo bãi mẫu:
//
//	Khu A (ô tô) : 10 ô = 6 vãng lai (A-01..A-06), 2 đặt trước (A-07, A-08), 2 vé tháng (A-09, A-10)
//	Khu B (ô tô) :  5 ô = 3 vãng lai (B-01..B-03), 1 đặt trước (B-04), 1 vé tháng (B-05)
//	Khu XM (xe máy): sức chứa 100, trong đó 30 chỗ vé tháng
//
// Tỷ lệ 60/20/20 theo giá trị tạm ở plan.md §13.
func BaiDo() *baido.BaiDo {
	return &baido.BaiDo{
		Ten:    "Bãi xe mẫu",
		DiaChi: "Không có thật",
		KhuVuc: []*baido.KhuVuc{
			baido.NewKhuVucOTo("A", "Khu A", cacO("A", 6, 2, 2)),
			baido.NewKhuVucOTo("B", "Khu B", cacO("B", 3, 1, 1)),
			baido.NewKhuVucXeMay("XM", "Khu xe máy", 100, 30),
		},
	}
}

// BangGia trả về bảng giá mặc định cho hai loại xe, hiệu lực từ 01/01/2026.
func BangGia() []banggia.BangGia {
	tu := chung.Luc(2026, 1, 1, 0, 0)
	return []banggia.BangGia{
		banggia.MacDinh("BG-OTO-2026", chung.OTo, tu),
		banggia.MacDinh("BG-XM-2026", chung.XeMay, tu),
	}
}

func cacO(khu string, vangLai, datTruoc, veThang int) []*odo.ODo {
	var ds []*odo.ODo
	n := 0
	them := func(soLuong int, nhom odo.NhomO) {
		for range soLuong {
			n++
			ds = append(ds, odo.New(fmt.Sprintf("%s-%02d", khu, n), nhom))
		}
	}
	them(vangLai, odo.NhomVangLai)
	them(datTruoc, odo.NhomDatTruoc)
	them(veThang, odo.NhomVeThang)
	return ds
}
