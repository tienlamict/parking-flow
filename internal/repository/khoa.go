package repository

import "sync"

// KhoaTheoTen cấp khóa loại trừ theo tên, ví dụ "khuvuc:A".
//
// Đây là cách làm tương đương "SELECT ... FOR UPDATE" trên một dòng CSDL: lớp
// điều khiển khóa đối tượng làm trần sức chứa (khu vực, loại vé tháng) rồi mới
// "đếm, kiểm tra, ghi", nên hai yêu cầu đồng thời không thể cùng thấy còn một
// chỗ (PCN4, NT1). Xem TK-11.
type KhoaTheoTen struct {
	mu   sync.Mutex
	khoa map[string]*sync.Mutex
}

func NewKhoaTheoTen() *KhoaTheoTen { return &KhoaTheoTen{khoa: map[string]*sync.Mutex{}} }

// Khoa chờ tới khi giữ được khóa tên ten, trả về hàm mở khóa.
func (k *KhoaTheoTen) Khoa(ten string) (moKhoa func()) {
	k.mu.Lock()
	m, co := k.khoa[ten]
	if !co {
		m = &sync.Mutex{}
		k.khoa[ten] = m
	}
	k.mu.Unlock()
	m.Lock()
	return m.Unlock
}
