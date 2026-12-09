package boundary

import (
	"context"

	"parking-flow/internal/entity/chung"
)

// SuKienCamera là dữ liệu camera cổng gửi lên khi có xe dừng (UC08 bước 1,
// UC09 bước 1). BienSo rỗng nghĩa là camera không đọc được biển số (1a).
type SuKienCamera struct {
	MaCong string
	BienSo string
	LoaiXe chung.LoaiXe
	// Anh: đường dẫn ảnh chụp, nhân viên xem khi xử lý sự cố (UC12 bước 1).
	Anh string
}

// ThietBiCong là phần điều khiển được của thiết bị tại một cổng: barrier, màn
// hình và máy in vé. Phương thức mo() của Barrier trong §6.1 nằm ở đây (TK-10).
//
// Sự kiện theo chiều ngược lại (camera, cảm biến) đi vào hệ thống bằng cách gọi
// các lớp điều khiển, ví dụ DieuKhienRaVao.XeVao hoặc QuanLyODo.CamBienBao.
type ThietBiCong interface {
	// MoBarrier gửi lệnh mở barrier. Lỗi nghĩa là barrier không mở (6a).
	MoBarrier(ctx context.Context, maCong string) error
	// HienThi đưa thông báo lên màn hình cổng.
	HienThi(maCong, thongDiep string)
	// InVeQR in vé QR cho khách vãng lai (UC08 bước 5).
	InVeQR(maCong, maVe string)
}
