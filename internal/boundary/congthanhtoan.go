package boundary

import (
	"context"

	"parking-flow/internal/entity/chung"
)

// KetQuaGiaoDich là trạng thái giao dịch theo phía cổng thanh toán.
type KetQuaGiaoDich string

const (
	GDDangXuLy  KetQuaGiaoDich = "đang xử lý"
	GDThanhCong KetQuaGiaoDich = "thành công"
	GDThatBai   KetQuaGiaoDich = "thất bại"
)

// YeuCauGiaoDich gửi sang cổng thanh toán (UC10 bước 3). Không có thông tin thẻ (PCN6).
type YeuCauGiaoDich struct {
	MaGiaoDich string
	SoTien     chung.VND
	NoiDung    string
}

// ThongBaoGiaoDich là thông báo cổng thanh toán gửi về hệ thống (UC10 bước 4).
// Cổng có thể gửi một thông báo nhiều lần (UC10 4c).
type ThongBaoGiaoDich struct {
	MaGiaoDich string
	SoTien     chung.VND
	KetQua     KetQuaGiaoDich
}

// CongThanhToan là tác nhân "Cổng thanh toán" (spec §2.2, hệ thống ngoài).
type CongThanhToan interface {
	// TaoGiaoDich đăng ký giao dịch, trả về địa chỉ trang thanh toán cho tài xế.
	TaoGiaoDich(ctx context.Context, yc YeuCauGiaoDich) (trangThanhToan string, err error)
	// TruyVan hỏi lại trạng thái giao dịch (UC10 4b).
	TruyVan(ctx context.Context, maGiaoDich string) (KetQuaGiaoDich, error)
	// HoanTien trả lại một phần hoặc toàn bộ số tiền của giao dịch.
	HoanTien(ctx context.Context, maGiaoDich string, soTien chung.VND) error
}
