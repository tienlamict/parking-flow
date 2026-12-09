package repository

import (
	"parking-flow/internal/entity/baido"
	"parking-flow/internal/entity/banggia"
	"parking-flow/internal/entity/datcho"
	"parking-flow/internal/entity/luotgui"
	"parking-flow/internal/entity/suco"
	"parking-flow/internal/entity/thanhtoan"
	"parking-flow/internal/entity/vethang"
)

// Kho gom mọi repository của hệ thống.
//
// BaiDo cùng các KhuVuc và ODo của nó là một khối hợp thành (TK-04), được giữ
// nguyên dưới dạng đối tượng; mọi thay đổi trong một khu vực phải làm khi đang
// giữ khóa "khuvuc:<mã>".
type Kho struct {
	Khoa      *KhoaTheoTen
	BaiDo     *baido.BaiDo
	BangGia   Repo[banggia.BangGia]
	DatCho    Repo[datcho.DatCho]
	VeThang   Repo[vethang.VeThang]
	LuotGui   Repo[luotgui.LuotGui]
	ThanhToan Repo[thanhtoan.ThanhToan]
	HoanTien  Repo[thanhtoan.YeuCauHoanTien]
	SuCo      Repo[suco.SuCo]
	MoBarrier Repo[suco.NhatKyMoBarrier] // QT17, PCN8
}

// NewKhoBoNho tạo kho lưu trong bộ nhớ cho một bãi xe.
func NewKhoBoNho(bai *baido.BaiDo, bangGia []banggia.BangGia) *Kho {
	k := &Kho{
		Khoa:      NewKhoaTheoTen(),
		BaiDo:     bai,
		BangGia:   NewBoNho("bảng giá", func(b banggia.BangGia) string { return b.Ma }),
		DatCho:    NewBoNho("đặt chỗ", func(d datcho.DatCho) string { return d.Ma }),
		VeThang:   NewBoNho("vé tháng", func(v vethang.VeThang) string { return v.Ma }),
		LuotGui:   NewBoNho("lượt gửi", func(l luotgui.LuotGui) string { return l.Ma }),
		ThanhToan: NewBoNho("giao dịch", func(t thanhtoan.ThanhToan) string { return t.MaGiaoDich }),
		HoanTien:  NewBoNho("yêu cầu hoàn tiền", func(y thanhtoan.YeuCauHoanTien) string { return y.Ma }),
		SuCo:      NewBoNho("sự cố", func(s suco.SuCo) string { return s.Ma }),
		MoBarrier: NewBoNho("nhật ký mở barrier", func(n suco.NhatKyMoBarrier) string { return n.Ma }),
	}
	for _, bg := range bangGia {
		_ = k.BangGia.Them(bg)
	}
	return k
}
