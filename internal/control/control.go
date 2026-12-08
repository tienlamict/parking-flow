// Package control chứa các lớp điều khiển (Control trong mẫu BCE, TK-01).
//
// Mỗi lớp điều khiển ứng với một thành phần "Điều khiển ..." trong biểu đồ tuần
// tự spec §8 và hiện thực một nhóm use case. Phương thức nào hiện thực bước nào
// của use case được ghi trong chú thích "UCxx bước n".
package control

import (
	"fmt"
	"sync"

	"parking-flow/internal/boundary"
	"parking-flow/internal/entity/datcho"
	"parking-flow/internal/repository"
)

// HeThong nối các lớp điều khiển với kho dữ liệu, đồng hồ và cổng thanh toán.
type HeThong struct {
	Kho        *repository.Kho
	Clock      boundary.Clock
	ThanhToan  *DieuKhienThanhToan
	DatCho     *DieuKhienDatCho
	VeThang    *DieuKhienVeThang
	BoDinhThoi *BoDinhThoi
}

// NewHeThong tạo hệ thống. Thông báo từ cổng thanh toán cần được chuyển tới
// HeThong.ThanhToan.XuLyThongBao (nơi nhận webhook).
func NewHeThong(kho *repository.Kho, clock boundary.Clock, cong boundary.CongThanhToan, cs datcho.ChinhSachDatCho) *HeThong {
	ma := &SinhMa{}
	tt := NewDieuKhienThanhToan(kho, clock, cong, ma)
	dc := NewDieuKhienDatCho(kho, clock, tt, ma, cs)
	vt := NewDieuKhienVeThang(kho, clock, tt, ma)
	return &HeThong{
		Kho: kho, Clock: clock,
		ThanhToan: tt, DatCho: dc, VeThang: vt,
		BoDinhThoi: &BoDinhThoi{datCho: dc, veThang: vt, thanhToan: tt},
	}
}

// SinhMa tạo mã tuần tự theo tiền tố, ví dụ "DC-0001". Mã tuần tự giúp kịch
// bản demo dễ đọc và cho kết quả giống nhau mỗi lần chạy.
type SinhMa struct {
	mu  sync.Mutex
	dem map[string]int
}

func (s *SinhMa) Moi(tienTo string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dem == nil {
		s.dem = map[string]int{}
	}
	s.dem[tienTo]++
	return fmt.Sprintf("%s-%04d", tienTo, s.dem[tienTo])
}
