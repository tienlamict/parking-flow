// Package acceptance chứa test nghiệm thu: mỗi test là một tình huống ở spec §10
// hoặc một luồng của use case, chạy qua các lớp điều khiển với thiết bị và cổng
// thanh toán giả lập.
package acceptance

import (
	"context"
	"path"
	"testing"
	"time"

	"parking-flow/internal/boundary/sim"
	"parking-flow/internal/control"
	"parking-flow/internal/dulieumau"
	"parking-flow/internal/entity/chung"
	"parking-flow/internal/entity/datcho"
	"parking-flow/internal/repository"
)

// batDau là thời điểm bắt đầu mọi kịch bản: 08:00 ngày 08/12/2026.
var batDau = chung.Luc(2026, 12, 8, 8, 0)

type moiTruong struct {
	t      *testing.T
	ctx    context.Context
	he     *control.HeThong
	dongHo *sim.FakeClock
	cong   *sim.CongThanhToanGia
	tb     *sim.ThietBiCongGia
}

func moi(t *testing.T) *moiTruong {
	t.Helper()
	dongHo := sim.NewFakeClock(batDau)
	cong := sim.NewCongThanhToanGia()
	tb := sim.NewThietBiCongGia()
	kho := repository.NewKhoBoNho(dulieumau.BaiDo(), dulieumau.BangGia())
	he := control.NewHeThong(kho, dongHo, cong, tb, datcho.ChinhSachMacDinh())
	cong.DatNoiNhan(he.ThanhToan.XuLyThongBao)
	return &moiTruong{t: t, ctx: context.Background(), he: he, dongHo: dongHo, cong: cong, tb: tb}
}

// yeuCau là yêu cầu đặt chỗ ô tô cho khung 12:00–14:00 cùng ngày.
func (m *moiTruong) yeuCau(bienSo, khu string) control.YeuCauDatCho {
	return control.YeuCauDatCho{
		BienSo: bienSo, LoaiXe: chung.OTo, KhuVucMa: khu,
		GioDen: batDau.Add(4 * time.Hour), GioDiDuKien: batDau.Add(6 * time.Hour),
	}
}

// datCho tạo đặt chỗ và trả về mã giao dịch cọc.
func (m *moiTruong) datCho(bienSo, khu string) (datcho.DatCho, string) {
	m.t.Helper()
	dc, trang, err := m.he.DatCho.TaoDatCho(m.ctx, m.yeuCau(bienSo, khu))
	if err != nil {
		m.t.Fatalf("tạo đặt chỗ: %v", err)
	}
	return dc, path.Base(trang)
}

// datChoDaCoc tạo đặt chỗ và trả cọc thành công.
func (m *moiTruong) datChoDaCoc(bienSo, khu string) datcho.DatCho {
	m.t.Helper()
	dc, gd := m.datCho(bienSo, khu)
	m.khachTra(gd, true)
	return m.layDatCho(dc.Ma)
}

func (m *moiTruong) khachTra(maGiaoDich string, thanhCong bool) {
	m.t.Helper()
	if err := m.cong.KhachTra(m.ctx, maGiaoDich, thanhCong); err != nil {
		m.t.Fatalf("thanh toán %s: %v", maGiaoDich, err)
	}
}

func (m *moiTruong) layDatCho(ma string) datcho.DatCho {
	m.t.Helper()
	dc, err := m.he.Kho.DatCho.Lay(ma)
	if err != nil {
		m.t.Fatal(err)
	}
	return dc
}

func (m *moiTruong) chayBoDinhThoi() control.KetQuaChay {
	m.t.Helper()
	kq, err := m.he.BoDinhThoi.Chay(m.ctx)
	if err != nil {
		m.t.Fatalf("bộ định thời: %v", err)
	}
	return kq
}
