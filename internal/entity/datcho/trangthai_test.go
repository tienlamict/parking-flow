package datcho

import (
	"errors"
	"testing"

	"parking-flow/internal/fsm"
)

// UC01 luồng chính rồi UC08: cọc thành công, xe vào bãi.
func TestVongDoi_DatChoDenDungHen(t *testing.T) {
	got, err := MayTrangThai.Run(ChoDatCoc, SKDatCocThanhCong, SKXeVaoBai)
	if err != nil || got != DaNhanCho {
		t.Fatalf("muốn Đã nhận chỗ, nhận %q, %v", got, err)
	}
	if !MayTrangThai.IsFinal(got) {
		t.Error("Đã nhận chỗ phải là trạng thái kết thúc")
	}
}

// UC01 6b: tiền cọc về sau khi đặt chỗ đã hết hạn. Biểu đồ không cho xác nhận
// lại, nên lớp điều khiển phải hoàn tiền thay vì xác nhận.
func TestTienCocVeSauKhiHetHan_KhongTheXacNhan(t *testing.T) {
	_, err := MayTrangThai.Run(ChoDatCoc, SKQua10PhutChuaCoc, SKDatCocThanhCong)
	if !errors.Is(err, fsm.ErrInvalidTransition) {
		t.Fatalf("muốn lỗi chuyển trạng thái, nhận %v", err)
	}
}

// UC02 chỉ áp dụng cho đặt chỗ "Đã xác nhận".
func TestKhongTheHuyDatChoChuaCoc(t *testing.T) {
	if MayTrangThai.Can(ChoDatCoc, SKKhachHuy) {
		t.Fatal("đặt chỗ chưa cọc không được hủy theo UC02, chỉ hết hạn theo UC03")
	}
}

// MF-05: hai lý do hủy là hai sự kiện riêng nhưng cùng dẫn tới Đã hủy.
func TestHaiCachHuyCungVeDaHuy(t *testing.T) {
	for _, ev := range []SuKien{SKKhachHuy, SKBaiKhongConCho} {
		if got, err := MayTrangThai.Fire(DaXacNhan, ev); err != nil || got != DaHuy {
			t.Errorf("%q: muốn Đã hủy, nhận %q, %v", ev, got, err)
		}
	}
}
