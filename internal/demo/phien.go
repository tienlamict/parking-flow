// Package demo chứa các kịch bản trình diễn hệ thống. Mỗi kịch bản chạy với
// đồng hồ, cổng thanh toán và thiết bị giả lập, in ra từng bước theo luồng use
// case và mọi lần chuyển trạng thái của các thực thể.
//
// Việc in chuyển trạng thái không cần sửa lớp điều khiển nào: phiên demo bọc
// các Repo bằng một lớp theo dõi (cùng interface), và bọc thiết bị cổng bằng
// một lớp in lệnh. Đây là lợi ích trực tiếp của việc Control chỉ phụ thuộc
// interface (TK-01, TK-10).
package demo

import (
	"context"
	"fmt"
	"io"
	"path"
	"strings"
	"sync"

	"parking-flow/internal/boundary/sim"
	"parking-flow/internal/control"
	"parking-flow/internal/dulieumau"
	"parking-flow/internal/entity/datcho"
	"parking-flow/internal/entity/luotgui"
	"parking-flow/internal/entity/odo"
	"parking-flow/internal/entity/suco"
	"parking-flow/internal/entity/thanhtoan"
	"parking-flow/internal/entity/vethang"
	"parking-flow/internal/repository"
)

// Phien là một lần chạy kịch bản trên một hệ thống mới.
type Phien struct {
	ctx    context.Context
	he     *control.HeThong
	dongHo *sim.FakeClock
	cong   *sim.CongThanhToanGia
	tb     *sim.ThietBiCongGia

	mu   sync.Mutex
	out  io.Writer
	oCu  map[string]odo.TrangThai
	dong []string // các dòng của bước đang chạy, in khi bước kết thúc
}

// MoiPhien tạo hệ thống với dữ liệu mẫu, bắt đầu lúc 08:00 ngày 08/12/2026.
func MoiPhien(out io.Writer) *Phien {
	p := &Phien{ctx: context.Background(), out: out, oCu: map[string]odo.TrangThai{}}
	p.dongHo = sim.NewFakeClock(dulieumau.BatDau)
	p.cong = sim.NewCongThanhToanGia()
	p.tb = sim.NewThietBiCongGia()

	kho := repository.NewKhoBoNho(dulieumau.BaiDo(), dulieumau.BangGia())
	kho.DatCho = theoDoi(p, kho.DatCho, "DatCho",
		func(x datcho.DatCho) (string, string) { return x.Ma, string(x.TrangThai) },
		func(x datcho.DatCho) string {
			return x.BienSo + ", khu " + x.KhuVucMa + ", cọc " + x.TienCoc.String()
		})
	kho.VeThang = theoDoi(p, kho.VeThang, "VeThang",
		func(x vethang.VeThang) (string, string) { return x.Ma, string(x.TrangThai) },
		func(x vethang.VeThang) string { return x.BienSo })
	kho.LuotGui = theoDoi(p, kho.LuotGui, "LuotGui",
		func(x luotgui.LuotGui) (string, string) { return x.Ma, string(x.TrangThai) },
		func(x luotgui.LuotGui) string { return x.BienSo + ", " + string(x.HinhThuc) })
	kho.ThanhToan = theoDoi(p, kho.ThanhToan, "ThanhToan",
		func(x thanhtoan.ThanhToan) (string, string) { return x.MaGiaoDich, string(x.TrangThai) },
		func(x thanhtoan.ThanhToan) string {
			return string(x.Loai) + ", " + x.SoTien.String() + ", " + strings.ToLower(string(x.PhuongThuc))
		})
	kho.HoanTien = theoDoi(p, kho.HoanTien, "YeuCauHoanTien",
		func(x thanhtoan.YeuCauHoanTien) (string, string) { return x.Ma, string(x.TrangThai) },
		func(x thanhtoan.YeuCauHoanTien) string { return x.SoTien.String() + " từ " + x.MaGiaoDichGoc })
	kho.SuCo = theoDoi(p, kho.SuCo, "SuCo",
		func(x suco.SuCo) (string, string) { return x.Ma, string(x.TrangThai) },
		func(x suco.SuCo) string { return string(x.Loai) + ", " + string(x.Chieu) })
	kho.MoBarrier = theoDoi(p, kho.MoBarrier, "NhatKyMoBarrier",
		func(x suco.NhatKyMoBarrier) (string, string) { return x.Ma, "ghi nhận" },
		func(x suco.NhatKyMoBarrier) string { return x.NguoiThucHien + ", lý do: " + x.LyDo })

	p.he = control.NewHeThong(kho, p.dongHo, p.cong, &thietBiIn{ThietBiCongGia: p.tb, p: p}, datcho.ChinhSachMacDinh())
	p.cong.DatNoiNhan(p.he.ThanhToan.XuLyThongBao)
	p.chupO()
	return p
}

// Buoc in tiêu đề một bước của kịch bản, sau khi in xong bước trước.
func (p *Phien) Buoc(buoc, moTa string) {
	p.XongBuoc()
	p.mu.Lock()
	defer p.mu.Unlock()
	fmt.Fprintf(p.out, "\n[%s] %-16s %s\n", p.dongHo.Now().Format("02/01 15:04"), buoc, moTa)
}

// Ghi thêm một dòng thông tin vào bước đang chạy.
func (p *Phien) Ghi(format string, args ...any) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, d := range strings.Split(strings.TrimRight(fmt.Sprintf(format, args...), "\n"), "\n") {
		p.dong = append(p.dong, "   "+d)
	}
}

// XongBuoc in các dòng của bước đang chạy và các ô đỗ đã đổi trạng thái.
func (p *Phien) XongBuoc() {
	p.soO()
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, d := range p.dong {
		fmt.Fprintln(p.out, d)
	}
	p.dong = nil
}

// Phai trả về lỗi nếu kết quả không như kịch bản mong đợi.
func Phai(dung bool, format string, args ...any) error {
	if dung {
		return nil
	}
	return fmt.Errorf("kịch bản sai: "+format, args...)
}

// CamBien đóng vai cảm biến ô báo có xe hoặc trống. Ô đỗ đổi trạng thái được
// in ngay, không đợi hết bước.
func (p *Phien) CamBien(maO string, coXe bool) error {
	p.soO()
	err := p.he.ODo.CamBienBao(p.ctx, maO, coXe)
	p.soO()
	return err
}

func (p *Phien) chuyen(lop, ma, tu, den string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.dong = append(p.dong, fmt.Sprintf("   ↳ %s %s: %s → %s", lop, ma, tu, den))
}

// chupO và soO phát hiện ô đỗ đổi trạng thái. Ô đỗ nằm trong khối hợp thành
// BaiDo (TK-04), không đi qua Repo, nên được so trước và sau mỗi bước.
func (p *Phien) chupO() { p.oCu = p.trangThaiO() }

func (p *Phien) soO() {
	moi := p.trangThaiO()
	for _, kv := range p.he.Kho.BaiDo.KhuVuc {
		for _, o := range kv.DanhSachO {
			if cu := p.oCu[o.Ma]; cu != moi[o.Ma] {
				p.chuyen("ODo", o.Ma, string(cu), string(moi[o.Ma]))
			}
		}
	}
	p.oCu = moi
}

func (p *Phien) trangThaiO() map[string]odo.TrangThai {
	m := map[string]odo.TrangThai{}
	for _, kv := range p.he.Kho.BaiDo.KhuVuc {
		moKhoa := p.he.Kho.Khoa.Khoa("khuvuc:" + kv.Ma)
		for _, o := range kv.DanhSachO {
			m[o.Ma] = o.TrangThai
		}
		moKhoa()
	}
	return m
}

// khachTra đóng vai tài xế trả tiền trên trang thanh toán.
func (p *Phien) khachTra(trang string, thanhCong bool) error {
	return p.cong.KhachTra(p.ctx, path.Base(trang), thanhCong)
}

// ---------------------------------------------------------------------------

// repoTheoDoi bọc một Repo và báo mỗi lần trạng thái của đối tượng thay đổi.
type repoTheoDoi[T any] struct {
	repository.Repo[T]
	p    *Phien
	lop  string
	doc  func(T) (ma, trangThai string)
	moTa func(T) string // in kèm khi đối tượng được tạo
}

func theoDoi[T any](p *Phien, r repository.Repo[T], lop string, doc func(T) (string, string), moTa func(T) string) repository.Repo[T] {
	return &repoTheoDoi[T]{Repo: r, p: p, lop: lop, doc: doc, moTa: moTa}
}

func (r *repoTheoDoi[T]) Them(v T) error {
	if err := r.Repo.Them(v); err != nil {
		return err
	}
	ma, tt := r.doc(v)
	r.p.chuyen(r.lop, ma+" ("+r.moTa(v)+")", "[*]", tt)
	return nil
}

func (r *repoTheoDoi[T]) Luu(v T) error {
	ma, moi := r.doc(v)
	cu, loiDoc := r.Repo.Lay(ma)
	if err := r.Repo.Luu(v); err != nil {
		return err
	}
	if _, ttCu := r.doc(cu); loiDoc == nil && ttCu != moi {
		r.p.chuyen(r.lop, ma, ttCu, moi)
	}
	return nil
}

// thietBiIn bọc thiết bị cổng giả lập và in mọi lệnh hệ thống gửi tới cổng.
type thietBiIn struct {
	*sim.ThietBiCongGia
	p *Phien
}

func (t *thietBiIn) MoBarrier(ctx context.Context, maCong string) error {
	err := t.ThietBiCongGia.MoBarrier(ctx, maCong)
	if err != nil {
		t.p.Ghi("⚠ Barrier %s không mở: %v", maCong, err)
	} else {
		t.p.Ghi("▲ Barrier %s mở", maCong)
	}
	return err
}

func (t *thietBiIn) HienThi(maCong, s string) {
	t.ThietBiCongGia.HienThi(maCong, s)
	t.p.Ghi("▭ Màn hình %s: %s", maCong, s)
}

func (t *thietBiIn) InVeQR(maCong, maVe string) {
	t.ThietBiCongGia.InVeQR(maCong, maVe)
	t.p.Ghi("▭ Máy in %s: vé QR %s", maCong, maVe)
}
