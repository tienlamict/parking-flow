// Package nguoidung hiện thực cây kế thừa NguoiDung → TaiXe, NhanVien, QuanLy
// trong biểu đồ lớp spec §6.1.
//
// Go không có kế thừa lớp. Lớp trừu tượng NguoiDung được hiện thực bằng:
//   - struct NguoiDung chứa thuộc tính chung, được nhúng (embed) vào từng lớp
//     con, nên lớp con có sẵn các trường ma, hoTen, soDienThoai;
//   - interface LaNguoiDung, để viết hàm nhận "bất kỳ người dùng nào" giống như
//     tham số kiểu lớp cha trong UML.
//
// NguoiDung không có hàm tạo công khai riêng, nên không thể tạo một người dùng
// "chung chung" không thuộc lớp con nào, đúng nghĩa của <<abstract>>.
package nguoidung

// VaiTro dùng cho phân quyền (PCN6).
type VaiTro string

const (
	VaiTroTaiXe    VaiTro = "Tài xế"
	VaiTroNhanVien VaiTro = "Nhân viên"
	VaiTroQuanLy   VaiTro = "Quản lý"
)

// NguoiDung là phần chung của mọi người dùng (lớp trừu tượng trong §6.1).
type NguoiDung struct {
	Ma          string
	HoTen       string
	SoDienThoai string
	vaiTro      VaiTro
}

// ThongTin trả về phần chung; nhờ nhúng struct, mọi lớp con đều có phương thức này.
func (n NguoiDung) ThongTin() NguoiDung { return n }

// VaiTro của người dùng, do lớp con quyết định khi tạo.
func (n NguoiDung) VaiTro() VaiTro { return n.vaiTro }

// LaNguoiDung được thỏa mãn bởi TaiXe, NhanVien, QuanLy.
type LaNguoiDung interface {
	ThongTin() NguoiDung
	VaiTro() VaiTro
}

// TaiXe gửi xe, đặt chỗ, mua vé tháng (spec §2.2).
type TaiXe struct {
	NguoiDung
}

// NhanVien trực cổng, thu tiền mặt, xử lý sự cố (spec §2.2).
type NhanVien struct {
	NguoiDung
}

// QuanLy cấu hình bãi và giá, khóa vé, xem báo cáo (spec §2.2).
type QuanLy struct {
	NguoiDung
}

func NewTaiXe(ma, hoTen, sdt string) TaiXe {
	return TaiXe{NguoiDung{Ma: ma, HoTen: hoTen, SoDienThoai: sdt, vaiTro: VaiTroTaiXe}}
}

func NewNhanVien(ma, hoTen, sdt string) NhanVien {
	return NhanVien{NguoiDung{Ma: ma, HoTen: hoTen, SoDienThoai: sdt, vaiTro: VaiTroNhanVien}}
}

func NewQuanLy(ma, hoTen, sdt string) QuanLy {
	return QuanLy{NguoiDung{Ma: ma, HoTen: hoTen, SoDienThoai: sdt, vaiTro: VaiTroQuanLy}}
}

var (
	_ LaNguoiDung = TaiXe{}
	_ LaNguoiDung = NhanVien{}
	_ LaNguoiDung = QuanLy{}
)
