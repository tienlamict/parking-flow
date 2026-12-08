package sim

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"parking-flow/internal/boundary"
	"parking-flow/internal/entity/chung"
)

// CongThanhToanGia giả lập cổng thanh toán. Ngoài interface CongThanhToan, nó có
// các phương thức để test và demo đóng vai tài xế thanh toán và tạo sự cố:
// thất bại, mất thông báo, thông báo trùng, hoàn tiền lỗi.
type CongThanhToanGia struct {
	mu       sync.Mutex
	giaoDich map[string]*giaoDichGia
	noiNhan  func(context.Context, boundary.ThongBaoGiaoDich) error
	loiHoan  int
	DaHoan   []HoanTienGia
}

type giaoDichGia struct {
	soTien chung.VND
	ketQua boundary.KetQuaGiaoDich
}

// HoanTienGia ghi lại một lần hoàn tiền thành công.
type HoanTienGia struct {
	MaGiaoDich string
	SoTien     chung.VND
}

var ErrCongLoi = errors.New("cổng thanh toán giả lập báo lỗi")

func NewCongThanhToanGia() *CongThanhToanGia {
	return &CongThanhToanGia{giaoDich: map[string]*giaoDichGia{}}
}

// DatNoiNhan đặt nơi nhận thông báo (webhook) của hệ thống.
func (c *CongThanhToanGia) DatNoiNhan(f func(context.Context, boundary.ThongBaoGiaoDich) error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.noiNhan = f
}

func (c *CongThanhToanGia) TaoGiaoDich(_ context.Context, yc boundary.YeuCauGiaoDich) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, co := c.giaoDich[yc.MaGiaoDich]; co {
		return "", fmt.Errorf("giao dịch %s đã tồn tại", yc.MaGiaoDich)
	}
	c.giaoDich[yc.MaGiaoDich] = &giaoDichGia{soTien: yc.SoTien, ketQua: boundary.GDDangXuLy}
	return "https://cong-thanh-toan.gia/tra/" + yc.MaGiaoDich, nil
}

func (c *CongThanhToanGia) TruyVan(_ context.Context, ma string) (boundary.KetQuaGiaoDich, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	gd, co := c.giaoDich[ma]
	if !co {
		return "", fmt.Errorf("giao dịch %s không tồn tại", ma)
	}
	return gd.ketQua, nil
}

func (c *CongThanhToanGia) HoanTien(_ context.Context, ma string, soTien chung.VND) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.loiHoan > 0 {
		c.loiHoan--
		return ErrCongLoi
	}
	gd, co := c.giaoDich[ma]
	if !co || gd.ketQua != boundary.GDThanhCong {
		return fmt.Errorf("không thể hoàn tiền cho giao dịch %s", ma)
	}
	c.DaHoan = append(c.DaHoan, HoanTienGia{ma, soTien})
	return nil
}

// TongDaHoan là tổng số tiền đã hoàn cho một giao dịch.
func (c *CongThanhToanGia) TongDaHoan(ma string) chung.VND {
	c.mu.Lock()
	defer c.mu.Unlock()
	var tong chung.VND
	for _, h := range c.DaHoan {
		if h.MaGiaoDich == ma {
			tong += h.SoTien
		}
	}
	return tong
}

// --- Các thao tác đóng vai tài xế và tạo sự cố ---

// KhachTra: tài xế thanh toán xong, cổng ghi nhận kết quả và gửi thông báo.
func (c *CongThanhToanGia) KhachTra(ctx context.Context, ma string, thanhCong bool) error {
	if err := c.datKetQua(ma, thanhCong); err != nil {
		return err
	}
	return c.GuiThongBao(ctx, ma)
}

// KhachTraNhungMatThongBao: tài xế trả thành công nhưng thông báo không tới
// được hệ thống (UC10 4b).
func (c *CongThanhToanGia) KhachTraNhungMatThongBao(ma string) error {
	return c.datKetQua(ma, true)
}

// GuiThongBao gửi (lại) thông báo kết quả hiện tại của giao dịch. Gọi nhiều lần
// để giả lập thông báo trùng (UC10 4c).
func (c *CongThanhToanGia) GuiThongBao(ctx context.Context, ma string) error {
	c.mu.Lock()
	gd, co := c.giaoDich[ma]
	noiNhan := c.noiNhan
	c.mu.Unlock()
	if !co {
		return fmt.Errorf("giao dịch %s không tồn tại", ma)
	}
	if noiNhan == nil {
		return errors.New("chưa đặt nơi nhận thông báo")
	}
	return noiNhan(ctx, boundary.ThongBaoGiaoDich{MaGiaoDich: ma, SoTien: gd.soTien, KetQua: gd.ketQua})
}

// LamLoiHoanTien làm n lần hoàn tiền kế tiếp thất bại.
func (c *CongThanhToanGia) LamLoiHoanTien(n int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.loiHoan = n
}

func (c *CongThanhToanGia) datKetQua(ma string, thanhCong bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	gd, co := c.giaoDich[ma]
	if !co {
		return fmt.Errorf("giao dịch %s không tồn tại", ma)
	}
	if gd.ketQua != boundary.GDDangXuLy {
		return fmt.Errorf("giao dịch %s đã có kết quả", ma)
	}
	gd.ketQua = boundary.GDThatBai
	if thanhCong {
		gd.ketQua = boundary.GDThanhCong
	}
	return nil
}

var _ boundary.CongThanhToan = (*CongThanhToanGia)(nil)
