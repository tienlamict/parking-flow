package suco

import (
	"errors"
	"testing"
	"time"

	"parking-flow/internal/entity/chung"
)

var luc = chung.Luc(2026, 12, 8, 8, 0)

func TestSuCo_XuLyXong(t *testing.T) {
	s, err := Tao(SuCo{Ma: "SC-1", Loai: MatVe, ThoiDiem: luc})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.XuLyXong("", "x", luc); !errors.Is(err, chung.ErrThieuThongTin) {
		t.Fatalf("UC12 hậu điều kiện: phải ghi người xử lý, nhận %v", err)
	}
	if err := s.XuLyXong("NV-1", "Đã đối chiếu giấy tờ", luc); err != nil || s.TrangThai != DaXuLy {
		t.Fatalf("muốn %q, nhận %q, %v", DaXuLy, s.TrangThai, err)
	}
}

// UC12 3a, MF-02: không xác minh được chủ xe thì chuyển quản lý.
func TestSuCo_ChuyenQuanLy(t *testing.T) {
	s, _ := Tao(SuCo{Ma: "SC-1", Loai: VeKhongKhop, ThoiDiem: luc})
	if err := s.ChuyenChoQuanLy("NV-1", "Không có giấy tờ xe", luc); err != nil || s.TrangThai != ChuyenQuanLy {
		t.Fatalf("muốn %q, nhận %q, %v", ChuyenQuanLy, s.TrangThai, err)
	}
	if err := s.XuLyXong("NV-1", "x", luc); err == nil {
		t.Fatal("sự cố đã chuyển quản lý thì nhân viên không đóng được")
	}
	if err := s.QuanLyXuLyXong("QL-1", "Chủ xe bổ sung giấy tờ", luc); err != nil || s.TrangThai != DaXuLy {
		t.Fatalf("muốn %q, nhận %q, %v", DaXuLy, s.TrangThai, err)
	}
}

// QT17: thiếu người, thời điểm hoặc lý do thì không cho ghi.
func TestQT17_NhatKyMoBarrier(t *testing.T) {
	du := NhatKyMoBarrier{Ma: "MB-1", MaCong: "RA-1", NguoiThucHien: "NV-1", ThoiDiem: luc, LyDo: "Barrier kẹt"}
	if _, err := TaoNhatKy(du); err != nil {
		t.Fatal(err)
	}
	for ten, sua := range map[string]func(*NhatKyMoBarrier){
		"thiếu người":     func(n *NhatKyMoBarrier) { n.NguoiThucHien = "" },
		"thiếu lý do":     func(n *NhatKyMoBarrier) { n.LyDo = "" },
		"thiếu thời điểm": func(n *NhatKyMoBarrier) { n.ThoiDiem = time.Time{} },
	} {
		nk := du
		sua(&nk)
		if _, err := TaoNhatKy(nk); !errors.Is(err, ErrThieuThongTinQT17) {
			t.Errorf("%s: muốn ErrThieuThongTinQT17, nhận %v", ten, err)
		}
	}
}
