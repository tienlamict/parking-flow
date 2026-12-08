// Package thietbi hiện thực cây kế thừa ThietBi → Camera, CamBien, Barrier
// trong biểu đồ lớp spec §6.1.
//
// Khác với NguoiDung (chỉ khác nhau về vai trò), các thiết bị khác nhau về hành
// vi, nên lớp trừu tượng được hiện thực bằng interface ThietBi; phần dữ liệu
// chung nằm trong struct thongTin được nhúng vào từng loại.
//
// Thực thể ở đây chỉ là bản ghi về thiết bị (mã, vị trí, tình trạng). Việc
// điều khiển thiết bị thật, ví dụ ra lệnh mở barrier, thuộc tầng boundary.
package thietbi

// TinhTrang của thiết bị.
type TinhTrang string

const (
	HoatDong  TinhTrang = "Hoạt động"
	Loi       TinhTrang = "Lỗi"
	MatKetNoi TinhTrang = "Mất kết nối"
)

// ThietBi là lớp trừu tượng trong §6.1.
type ThietBi interface {
	Ma() string
	ViTri() string
	TinhTrang() TinhTrang
	DatTinhTrang(TinhTrang)
}

type thongTin struct {
	ma        string
	viTri     string
	tinhTrang TinhTrang
}

func (t *thongTin) Ma() string               { return t.ma }
func (t *thongTin) ViTri() string            { return t.viTri }
func (t *thongTin) TinhTrang() TinhTrang     { return t.tinhTrang }
func (t *thongTin) DatTinhTrang(s TinhTrang) { t.tinhTrang = s }

// Camera đặt ở cổng, gửi biển số và xác nhận xe đã qua cổng.
type Camera struct {
	thongTin
	Cong string // mã cổng
}

// CamBien theo dõi đúng một ô đỗ (quan hệ 1–1 "theo dõi" trong §6.1).
type CamBien struct {
	thongTin
	ODoMa string
}

// Barrier ở cổng, nhận lệnh mở.
type Barrier struct {
	thongTin
	Cong string
}

func NewCamera(ma, viTri, cong string) *Camera {
	return &Camera{thongTin{ma, viTri, HoatDong}, cong}
}

func NewCamBien(ma, viTri, oDoMa string) *CamBien {
	return &CamBien{thongTin{ma, viTri, HoatDong}, oDoMa}
}

func NewBarrier(ma, viTri, cong string) *Barrier {
	return &Barrier{thongTin{ma, viTri, HoatDong}, cong}
}

var (
	_ ThietBi = (*Camera)(nil)
	_ ThietBi = (*CamBien)(nil)
	_ ThietBi = (*Barrier)(nil)
)
