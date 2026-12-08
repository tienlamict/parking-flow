package thanhtoan

import (
	"errors"
	"testing"

	"parking-flow/internal/fsm"
)

// UC10 4c, PCN5: thông báo thành công thứ hai bị máy trạng thái từ chối, nên
// không thể ghi nhận một giao dịch hai lần.
func TestThongBaoTrungBiTuChoi(t *testing.T) {
	_, err := MayTrangThai.Run(ChoXuLy, SKCongBaoThanhCong, SKCongBaoThanhCong)
	if !errors.Is(err, fsm.ErrInvalidTransition) {
		t.Fatalf("muốn lỗi chuyển trạng thái, nhận %v", err)
	}
}

// UC10 4b: không có phản hồi thì chờ đối soát, rồi truy vấn lại.
func TestKhongPhanHoiThiDoiSoat(t *testing.T) {
	for ev, want := range map[SuKien]TrangThai{
		SKTruyVanLaiThanhCong: ThanhCong,
		SKTruyVanLaiThatBai:   ThatBai,
	} {
		got, err := MayTrangThai.Run(ChoXuLy, SKKhongNhanDuocPhanHoi, ev)
		if err != nil || got != want {
			t.Errorf("%q: muốn %q, nhận %q, %v", ev, want, got, err)
		}
	}
}

// UC10 4b: khi đang chờ đối soát, không nhận thêm kết quả từ thông báo cũ của
// cổng mà phải truy vấn lại.
func TestChoDoiSoatChiNhanKetQuaTruyVan(t *testing.T) {
	if MayTrangThai.Can(ChoDoiSoat, SKCongBaoThanhCong) {
		t.Fatal("Chờ đối soát chỉ chuyển trạng thái theo kết quả truy vấn lại")
	}
}
