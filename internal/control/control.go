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
	RaVao      *DieuKhienRaVao
	ODo        *QuanLyODo
	SuCo       *DieuKhienSuCo
	BoDinhThoi *BoDinhThoi
}

// NewHeThong tạo hệ thống. Thông báo từ cổng thanh toán cần được chuyển tới
// HeThong.ThanhToan.XuLyThongBao (nơi nhận webhook); sự kiện camera và cảm biến
// tới HeThong.RaVao và HeThong.ODo.
func NewHeThong(kho *repository.Kho, clock boundary.Clock, cong boundary.CongThanhToan, tb boundary.ThietBiCong, cs datcho.ChinhSachDatCho) *HeThong {
	ma := &SinhMa{}
	tt := NewDieuKhienThanhToan(kho, clock, cong, ma)
	dc := NewDieuKhienDatCho(kho, clock, tt, ma, cs)
	vt := NewDieuKhienVeThang(kho, clock, tt, ma)
	sc := NewDieuKhienSuCo(kho, clock, tb, ma)
	qlo := NewQuanLyODo(kho, clock, sc)
	rv := NewDieuKhienRaVao(kho, clock, tb, tt, dc, qlo, sc, ma)
	sc.rv, sc.odo = rv, qlo
	return &HeThong{
		Kho: kho, Clock: clock,
		ThanhToan: tt, DatCho: dc, VeThang: vt, RaVao: rv, ODo: qlo, SuCo: sc,
		BoDinhThoi: &BoDinhThoi{datCho: dc, veThang: vt, thanhToan: tt, odo: qlo},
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
