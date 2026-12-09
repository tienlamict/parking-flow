// Package chung chứa các kiểu giá trị dùng chung cho mọi thực thể.
package chung

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// GioVietNam là múi giờ của bãi xe. Việt Nam không dùng giờ mùa hè nên dùng
// múi giờ cố định UTC+7, không phụ thuộc dữ liệu tzdata của hệ điều hành.
var GioVietNam = time.FixedZone("ICT", 7*60*60)

// Luc tạo thời điểm theo giờ Việt Nam, tiện cho test và kịch bản demo.
func Luc(nam int, thang time.Month, ngay, gio, phut int) time.Time {
	return time.Date(nam, thang, ngay, gio, phut, 0, 0, GioVietNam)
}

// LoaiXe là loại phương tiện bãi phục vụ (spec §1.2).
type LoaiXe string

const (
	OTo   LoaiXe = "Ô tô"
	XeMay LoaiXe = "Xe máy"
)

// VND là số tiền tính bằng đồng. Dùng số nguyên để không sai số làm tròn.
type VND int64

// String định dạng kiểu Việt Nam, ví dụ 1500000 → "1.500.000 đ".
func (v VND) String() string {
	s := strconv.FormatInt(int64(v), 10)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	if neg {
		return "-" + b.String() + " đ"
	}
	return b.String() + " đ"
}

// KhoangThoiGian là khoảng [Tu, Den).
type KhoangThoiGian struct {
	Tu  time.Time
	Den time.Time
}

// Giao cho biết hai khoảng có phần chung không.
func (k KhoangThoiGian) Giao(khac KhoangThoiGian) bool {
	return k.Tu.Before(khac.Den) && khac.Tu.Before(k.Den)
}

// ChuanHoaBienSo bỏ khoảng trắng, dấu chấm, gạch ngang và viết hoa, để biển số
// đọc từ camera, nhập tay và in trên vé so sánh được với nhau.
func ChuanHoaBienSo(bienSo string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(bienSo) {
		if r == ' ' || r == '.' || r == '-' {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// ErrThieuThongTin báo dữ liệu bắt buộc bị thiếu khi tạo thực thể.
var ErrThieuThongTin = errors.New("thiếu thông tin bắt buộc")

// DocThoiLuong in thời lượng cho người đọc, ví dụ "1 giờ", "1 giờ 30 phút", "15 phút".
func DocThoiLuong(d time.Duration) string {
	gio, phut := int(d.Hours()), int(d.Minutes())%60
	switch {
	case gio == 0:
		return fmt.Sprintf("%d phút", phut)
	case phut == 0:
		return fmt.Sprintf("%d giờ", gio)
	}
	return fmt.Sprintf("%d giờ %d phút", gio, phut)
}
