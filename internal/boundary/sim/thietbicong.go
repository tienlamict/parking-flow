package sim

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var ErrBarrierKet = errors.New("barrier giả lập không mở")

// ThietBiCongGia giả lập barrier, màn hình và máy in vé ở mọi cổng. Nó ghi lại
// mọi lệnh nhận được để test và demo kiểm tra.
type ThietBiCongGia struct {
	mu        sync.Mutex
	loiBarier map[string]int
	soLanMo   map[string]int
	thongDiep map[string][]string
	veQR      map[string][]string
}

func NewThietBiCongGia() *ThietBiCongGia {
	return &ThietBiCongGia{
		loiBarier: map[string]int{},
		soLanMo:   map[string]int{},
		thongDiep: map[string][]string{},
		veQR:      map[string][]string{},
	}
}

// LamLoiBarrier làm n lệnh mở tiếp theo ở cổng maCong thất bại (UC08 6a, UC09 6a).
func (t *ThietBiCongGia) LamLoiBarrier(maCong string, n int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.loiBarier[maCong] = n
}

func (t *ThietBiCongGia) MoBarrier(_ context.Context, maCong string) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.loiBarier[maCong] > 0 {
		t.loiBarier[maCong]--
		return fmt.Errorf("cổng %s: %w", maCong, ErrBarrierKet)
	}
	t.soLanMo[maCong]++
	return nil
}

func (t *ThietBiCongGia) HienThi(maCong, s string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.thongDiep[maCong] = append(t.thongDiep[maCong], s)
}

func (t *ThietBiCongGia) InVeQR(maCong, maVe string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.veQR[maCong] = append(t.veQR[maCong], maVe)
}

// SoLanMo là số lần barrier ở cổng đã mở thành công.
func (t *ThietBiCongGia) SoLanMo(maCong string) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.soLanMo[maCong]
}

// ThongDiepCuoi là thông báo cuối cùng trên màn hình cổng.
func (t *ThietBiCongGia) ThongDiepCuoi(maCong string) string {
	t.mu.Lock()
	defer t.mu.Unlock()
	ds := t.thongDiep[maCong]
	if len(ds) == 0 {
		return ""
	}
	return ds[len(ds)-1]
}

// VeQRCuoi là mã vé QR in gần nhất ở cổng.
func (t *ThietBiCongGia) VeQRCuoi(maCong string) string {
	t.mu.Lock()
	defer t.mu.Unlock()
	ds := t.veQR[maCong]
	if len(ds) == 0 {
		return ""
	}
	return ds[len(ds)-1]
}
