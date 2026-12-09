package luotgui

import (
	"fmt"
	"strings"
	"time"

	"parking-flow/internal/entity/banggia"
	"parking-flow/internal/entity/chung"
)

// ThoiGianRaSauThanhToan là thời gian xe được ra miễn phí sau khi thanh toán.
//
// spec: QT15 "Sau khi thanh toán, xe có 15 phút để ra khỏi bãi."
const ThoiGianRaSauThanhToan = 15 * time.Minute

// DauVaoTinhPhi là những gì LuotGui cần biết từ các đối tượng liên quan để tính
// phí. Lớp điều khiển thu thập các giá trị này (theo biểu đồ tuần tự §8.3).
type DauVaoTinhPhi struct {
	// ThoiDiem tính phí: lúc xe tới cổng ra, hoặc lúc tài xế xem phí trên ứng dụng.
	ThoiDiem time.Time
	// BangGia đã áp dụng lúc xe vào (QT14).
	BangGia banggia.BangGia
	// VeThangHetHan: ngày hết hạn của vé tháng dùng cho lượt gửi; rỗng nếu không dùng vé (QT10).
	VeThangHetHan time.Time
	// TienCoc của đặt chỗ, nếu có (QT6).
	TienCoc chung.VND
	// DaTra: tổng các thanh toán thành công trước đó cho lượt gửi này.
	DaTra chung.VND
	// ThanhToanGanNhat: thời điểm thanh toán thành công gần nhất; rỗng nếu chưa trả (QT15).
	ThanhToanGanNhat time.Time
}

// KetQuaPhi là kết quả tính phí, kèm diễn giải từng dòng.
type KetQuaPhi struct {
	PhiGui     chung.VND
	PhuThu     chung.VND
	TruCoc     chung.VND
	DaTra      chung.VND
	ConPhaiTra chung.VND // luôn ≥ 0
	HoanLai    chung.VND // cọc dư được hoàn (QT6)
	DienGiai   []banggia.DongPhi
	GhiChu     []string
}

// String in kết quả dạng bảng ngắn, dùng cho demo.
func (k KetQuaPhi) String() string {
	var b strings.Builder
	for _, g := range k.GhiChu {
		fmt.Fprintf(&b, "  * %s\n", g)
	}
	for _, d := range k.DienGiai {
		fmt.Fprintf(&b, "  %-45s %15s\n", d.MoTa, d.SoTien)
	}
	fmt.Fprintf(&b, "  %-45s %15s\n", "Còn phải trả", k.ConPhaiTra)
	if k.HoanLai > 0 {
		fmt.Fprintf(&b, "  %-45s %15s\n", "Hoàn lại", k.HoanLai)
	}
	return b.String()
}

// TinhPhi tính số tiền lượt gửi còn phải trả (phương thức tinhPhi() §6.1,
// UC09 bước 4). Hàm thuần: không đổi trạng thái lượt gửi.
//
// Cách tính: phí gửi cho toàn bộ thời gian (đã áp dụng QT10, QT13, QT15)
// + phụ thu (QT16) − tiền cọc (QT6) − các khoản đã trả. Phần âm là tiền hoàn.
//
// spec: QT6, QT10, QT13, QT14, QT15, QT16
func (l *LuotGui) TinhPhi(dv DauVaoTinhPhi) KetQuaPhi {
	var kq KetQuaPhi
	den := dv.ThoiDiem

	// QT15: trong 15 phút sau lần thanh toán gần nhất, phí gửi được tính như tại
	// thời điểm thanh toán, nên không phát sinh thêm (MF-09).
	if !dv.ThanhToanGanNhat.IsZero() && dv.ThoiDiem.Sub(dv.ThanhToanGanNhat) <= ThoiGianRaSauThanhToan {
		den = dv.ThanhToanGanNhat
		kq.GhiChu = append(kq.GhiChu, fmt.Sprintf(
			"Trong %s sau lần thanh toán lúc %s: không tính phát sinh (QT15)",
			chung.DocThoiLuong(ThoiGianRaSauThanhToan), dv.ThanhToanGanNhat.Format("15:04")))
	}

	tu := l.ThoiDiemVao
	if l.HinhThuc == HinhThucVeThang {
		// QT10: chỉ phần thời gian sau khi vé hết hạn tính theo giá vé lượt.
		if dv.VeThangHetHan.IsZero() || !dv.VeThangHetHan.Before(den) {
			tu = den
			kq.GhiChu = append(kq.GhiChu, "Vé tháng còn hiệu lực: không tính phí gửi")
		} else {
			if dv.VeThangHetHan.After(tu) {
				tu = dv.VeThangHetHan
			}
			kq.GhiChu = append(kq.GhiChu, fmt.Sprintf(
				"Vé tháng hết hạn lúc %s: tính giá vé lượt từ thời điểm đó (QT10)",
				dv.VeThangHetHan.Format("02/01 15:04")))
		}
	}

	kq.PhiGui, kq.DienGiai = dv.BangGia.TinhTien(tu, den)

	if l.MatVe {
		kq.PhuThu = dv.BangGia.PhuThuMatVe
		kq.DienGiai = append(kq.DienGiai, banggia.DongPhi{MoTa: "Phụ thu mất vé (QT16)", SoTien: kq.PhuThu})
	}

	if dv.TienCoc > 0 {
		kq.TruCoc = dv.TienCoc
		kq.DienGiai = append(kq.DienGiai, banggia.DongPhi{MoTa: "Trừ tiền cọc (QT6)", SoTien: -dv.TienCoc})
	}
	if dv.DaTra > 0 {
		kq.DaTra = dv.DaTra
		kq.DienGiai = append(kq.DienGiai, banggia.DongPhi{MoTa: "Đã thanh toán trước", SoTien: -dv.DaTra})
	}

	con := kq.PhiGui + kq.PhuThu - kq.TruCoc - kq.DaTra
	if con < 0 {
		kq.HoanLai = -con // QT6: cọc lớn hơn phí thực tế
		con = 0
	}
	kq.ConPhaiTra = con
	return kq
}
