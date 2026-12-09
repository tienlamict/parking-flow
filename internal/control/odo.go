package control

import (
	"context"
	"fmt"
	"sync"
	"time"

	"parking-flow/internal/boundary"
	"parking-flow/internal/entity/baido"
	"parking-flow/internal/entity/chung"
	"parking-flow/internal/entity/luotgui"
	"parking-flow/internal/entity/odo"
	"parking-flow/internal/entity/suco"
	"parking-flow/internal/repository"
)

// ThoiGianChoXeVaoO: ô đã gán quá thời gian này mà cảm biến chưa báo có xe thì
// được trả về "Trống" (MF-03). Giá trị tạm, cấu hình được.
const ThoiGianChoXeVaoO = 15 * time.Minute

// ChoTrong là một dòng của màn hình số chỗ trống (UC11).
type ChoTrong struct {
	KhuVucMa   string
	TenKhu     string
	LoaiXe     chung.LoaiXe
	Nhom       odo.NhomO
	SucChua    int
	SoChoTrong int
	// CapNhatLuc: lần cuối số liệu của khu thay đổi. UC11 ngoại lệ: khi mất
	// tín hiệu cảm biến, màn hình hiển thị thời điểm này.
	CapNhatLuc time.Time
}

// QuanLyODo là "Quản lý ô đỗ" trong biểu đồ tuần tự §8.2. Hiện thực UC11, phần
// cảm biến của UC08 (bước 7, 7a) và MF-03.
type QuanLyODo struct {
	kho   *repository.Kho
	clock boundary.Clock
	sc    *DieuKhienSuCo
	// ChoXeToiDa: xem ThoiGianChoXeVaoO.
	ChoXeToiDa time.Duration

	mu      sync.Mutex
	capNhat map[string]time.Time
}

func NewQuanLyODo(kho *repository.Kho, clock boundary.Clock, sc *DieuKhienSuCo) *QuanLyODo {
	return &QuanLyODo{kho: kho, clock: clock, sc: sc, ChoXeToiDa: ThoiGianChoXeVaoO, capNhat: map[string]time.Time{}}
}

// CamBienBao nhận tín hiệu cảm biến của một ô (UC08 bước 7, 7a; UC09).
//
// Cảm biến chỉ biết ô có xe hay không, không biết đó là xe nào. Vì vậy khi
// một ô "Trống" bỗng có xe (7a), hệ thống chuyển ô sang "Có xe" và tạo sự cố
// để nhân viên xác nhận xe nào đỗ sai; ô đã gán cho xe đó chỉ được trả khi
// nhân viên xác nhận, hoặc khi hết thời gian chờ (MF-03, TK-15).
//
// Số chỗ trống được tính lại ngay trong lời gọi này, nên màn hình UC11 thấy
// thay đổi ngay khi cảm biến báo.
//
// spec: PCN2 "Số chỗ trống được cập nhật trong 5 giây sau khi cảm biến thay đổi."
func (q *QuanLyODo) CamBienBao(ctx context.Context, maO string, coXe bool) error {
	kv, ok := q.khuCuaO(maO)
	if !ok {
		return fmt.Errorf("ô %q: %w", maO, repository.ErrKhongTimThay)
	}
	now := q.clock.Now()
	moKhoa := q.kho.Khoa.Khoa(khoaKhuVuc(kv.Ma))
	o, _ := kv.TimO(maO)
	var err error
	saiO := false
	switch {
	case coXe && o.TrangThai == odo.DaGan: // bước 7
		err = o.CapNhatTrangThai(odo.SKCamBienCoXe)
	case coXe && o.TrangThai == odo.Trong: // 7a
		err = o.CapNhatTrangThai(odo.SKXeKhacDoSaiO)
		saiO = err == nil
	case !coXe && o.TrangThai == odo.CoXe: // xe rời ô
		err = o.CapNhatTrangThai(odo.SKCamBienTrong)
	}
	// Các trường hợp còn lại là tín hiệu lặp lại hoặc ô đang bảo trì: không đổi trạng thái.
	o.CapNhatLuc = now
	q.daCapNhat(kv.Ma, now)
	moKhoa()
	if err != nil || !saiO {
		return err
	}
	return q.sc.tao(suco.SuCo{
		Loai: suco.DoSaiO, Chieu: suco.TrongBai, ODoMa: maO,
		MoTa: fmt.Sprintf("Ô %s có xe nhưng chưa được gán cho xe nào", maO),
	})
}

// DemChoTrong là UC11: số chỗ trống theo khu vực, loại xe và nhóm.
func (q *QuanLyODo) DemChoTrong() []ChoTrong {
	var ds []ChoTrong
	for _, kv := range q.kho.BaiDo.KhuVuc {
		moKhoa := q.kho.Khoa.Khoa(khoaKhuVuc(kv.Ma))
		for _, nhom := range []odo.NhomO{odo.NhomVangLai, odo.NhomDatTruoc, odo.NhomVeThang} {
			sucChua := kv.SoChoTheoNhom(nhom)
			if sucChua == 0 {
				continue
			}
			ds = append(ds, ChoTrong{
				KhuVucMa: kv.Ma, TenKhu: kv.Ten, LoaiXe: kv.LoaiXe, Nhom: nhom,
				SucChua: sucChua, SoChoTrong: kv.DemChoTrong(nhom), CapNhatLuc: q.lanCapNhat(kv.Ma),
			})
		}
		moKhoa()
	}
	return ds
}

// XuLyOChoQuaLau trả các ô "Đã gán" quá lâu về "Trống" và báo nhân viên (MF-03).
// Bộ định thời gọi định kỳ.
func (q *QuanLyODo) XuLyOChoQuaLau() (int, error) {
	now := q.clock.Now()
	var giaiPhong []string
	for _, kv := range q.kho.BaiDo.KhuVuc {
		moKhoa := q.kho.Khoa.Khoa(khoaKhuVuc(kv.Ma))
		for _, o := range kv.DanhSachO {
			if o.ChoXeQuaLau(now, q.ChoXeToiDa) {
				if err := o.CapNhatTrangThai(odo.SKQuaThoiGianChoXe); err != nil {
					moKhoa()
					return len(giaiPhong), err
				}
				o.CapNhatLuc = now
				q.daCapNhat(kv.Ma, now)
				giaiPhong = append(giaiPhong, o.Ma)
			}
		}
		moKhoa()
	}
	for _, maO := range giaiPhong {
		s := suco.SuCo{
			Loai: suco.OChoQuaLau, Chieu: suco.TrongBai, ODoMa: maO,
			MoTa: fmt.Sprintf("Ô %s đã gán quá %s mà không có xe, đã trả về Trống", maO, chung.DocThoiLuong(q.ChoXeToiDa)),
		}
		if ds := q.kho.LuotGui.Loc(func(l luotgui.LuotGui) bool { return l.ODoMa == maO && !l.DaKetThuc() }); len(ds) > 0 {
			s.LuotGuiMa, s.BienSo = ds[0].Ma, ds[0].BienSo
		}
		_ = q.sc.tao(s) // lỗi trả về là LoiSuCo, chỉ để báo đã có sự cố
	}
	return len(giaiPhong), nil
}

// chuyenO là UC08 7a sau khi nhân viên xác nhận lượt gửi maLG đang đỗ ở ô
// maOThucTe: ô đã gán trở về "Trống" và lượt gửi ghi nhận ô thực tế.
func (q *QuanLyODo) chuyenO(maLG, maOThucTe string) error {
	moLG := q.kho.Khoa.Khoa("luotgui:" + maLG)
	defer moLG()
	lg, err := q.kho.LuotGui.Lay(maLG)
	if err != nil {
		return err
	}
	kv, ok := q.kho.BaiDo.TimKhuVuc(lg.KhuVucMa)
	if !ok {
		return fmt.Errorf("khu vực %q: %w", lg.KhuVucMa, repository.ErrKhongTimThay)
	}
	if _, ok := kv.TimO(maOThucTe); !ok {
		// Mỗi khu được khóa riêng, nên chỉ xử lý xe đỗ sai ô trong cùng khu.
		return fmt.Errorf("ô %s không thuộc khu %s của lượt gửi %s", maOThucTe, kv.Ma, maLG)
	}
	now := q.clock.Now()
	moKhoa := q.kho.Khoa.Khoa(khoaKhuVuc(kv.Ma))
	if cu, ok := kv.TimO(lg.ODoMa); ok && cu.TrangThai == odo.DaGan {
		if err := cu.CapNhatTrangThai(odo.SKXeDoOKhac); err != nil {
			moKhoa()
			return err
		}
		cu.CapNhatLuc = now
	}
	q.daCapNhat(kv.Ma, now)
	moKhoa()
	lg.ODoMa = maOThucTe
	return q.kho.LuotGui.Luu(lg)
}

func (q *QuanLyODo) khuCuaO(maO string) (*baido.KhuVuc, bool) {
	for _, kv := range q.kho.BaiDo.KhuVuc {
		if _, ok := kv.TimO(maO); ok {
			return kv, true
		}
	}
	return nil, false
}

func (q *QuanLyODo) daCapNhat(maKhu string, t time.Time) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.capNhat[maKhu] = t
}

func (q *QuanLyODo) lanCapNhat(maKhu string) time.Time {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.capNhat[maKhu]
}
