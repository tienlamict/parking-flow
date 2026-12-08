// Package repository là tầng lưu trữ, theo mẫu Repository.
//
// Lớp điều khiển chỉ làm việc qua interface Repo, nên có thể thay bản lưu trong
// bộ nhớ (BoNho) bằng bản dùng CSDL mà không sửa Control hay Entity.
//
// Repo lưu và trả về bản sao giá trị, giống đọc và ghi một dòng CSDL: sửa đối
// tượng vừa đọc không có tác dụng cho tới khi gọi Luu. Nhờ vậy test phát hiện
// được chỗ quên lưu.
package repository

import "errors"

var (
	ErrKhongTimThay = errors.New("không tìm thấy")
	ErrDaTonTai     = errors.New("mã đã tồn tại")
)

// Repo lưu các đối tượng kiểu T, mỗi đối tượng có một mã duy nhất.
type Repo[T any] interface {
	// Them thêm đối tượng mới; lỗi ErrDaTonTai nếu trùng mã.
	Them(v T) error
	// Lay đọc đối tượng theo mã; lỗi ErrKhongTimThay nếu không có.
	Lay(ma string) (T, error)
	// Luu ghi đè đối tượng đã có; lỗi ErrKhongTimThay nếu chưa có.
	Luu(v T) error
	// Loc trả về các đối tượng thỏa điều kiện, theo thứ tự thêm vào.
	Loc(dieuKien func(T) bool) []T
}
