// Package suco chứa thực thể SuCo (spec §6.1) và nhật ký mở barrier thủ công (QT17).
package suco

import (
	"errors"
	"fmt"
	"time"

	"parking-flow/internal/entity/chung"
	"parking-flow/internal/fsm"
)

// Loai sự cố tại cổng hoặc trong bãi.
type Loai string

const (
	KhongDocDuocBienSo  Loai = "Không đọc được biển số"       // UC08 1a, UC09 1a
	LuotGuiChuaKetThuc  Loai = "Biển số đang có lượt gửi"     // UC08 2b
	KhongTimThayLuotGui Loai = "Không tìm thấy lượt gửi"      // UC09 2a
	VeKhongKhop         Loai = "Vé QR không khớp biển số"     // UC09 3a
	MatVe               Loai = "Mất vé"                       // UC09 3b
	BarrierLoi          Loai = "Barrier không mở"             // UC08 6a, UC09 6a
	DoSaiO              Loai = "Xe đỗ sai ô"                  // UC08 7a
	OChoQuaLau          Loai = "Ô đã gán nhưng xe không đỗ vào" // MF-03
)

// Chieu cho biết sự cố xảy ra ở cổng nào, để đưa xe trở lại đúng luồng (UC12 bước 4).
type Chieu string

const (
	CongVao  Chieu = "Cổng vào"
	CongRa   Chieu = "Cổng ra"
	TrongBai Chieu = "Trong bãi"
)

// TrangThai của sự cố.
type TrangThai string

const (
	ChoXuLy      TrangThai = "Chờ xử lý"
	DaXuLy       TrangThai = "Đã xử lý"
	ChuyenQuanLy TrangThai = "Chuyển quản lý"
)

// SuKien làm sự cố đổi trạng thái.
type SuKien string

const (
	SKNhanVienXuLyXong  SuKien = "Nhân viên xử lý xong"        // UC12 bước 4
	SKKhongXacMinhDuoc  SuKien = "Không xác minh được chủ xe"  // UC12 3a
	SKQuanLyXuLyXong    SuKien = "Quản lý xử lý xong"
)

// MayTrangThai là vòng đời đề xuất cho SuCo (MF-02).
//
// spec: UC12
var MayTrangThai = fsm.Machine[TrangThai, SuKien]{
	Name:    "SuCo",
	Initial: ChoXuLy,
	Final:   []TrangThai{DaXuLy},
	Transitions: []fsm.Transition[TrangThai, SuKien]{
		{From: ChoXuLy, Event: SKNhanVienXuLyXong, To: DaXuLy},
		{From: ChoXuLy, Event: SKKhongXacMinhDuoc, To: ChuyenQuanLy},
		{From: ChuyenQuanLy, Event: SKQuanLyXuLyXong, To: DaXuLy},
	},
	Deviations: []fsm.Deviation{
		{
			Kind:     fsm.NewDiagram,
			Feedback: "MF-02",
			Reason:   "UC12 3a chuyển sự cố cho quản lý, nhưng spec chưa có trạng thái cho việc này",
		},
	},
}

// SuCo là một sự cố được ghi nhận kèm người xử lý và kết quả (UC12 hậu điều kiện).
type SuCo struct {
	Ma         string
	Loai       Loai
	Chieu      Chieu
	MoTa       string
	MaCong     string
	BienSo     string
	LuotGuiMa  string
	ODoMa      string
	ThoiDiem   time.Time
	TrangThai  TrangThai
	NguoiXuLy  string
	KetQua     string
	XuLyLuc    time.Time
}

// Tao tạo sự cố "Chờ xử lý".
func Tao(s SuCo) (*SuCo, error) {
	if s.Ma == "" || s.Loai == "" || s.ThoiDiem.IsZero() {
		return nil, fmt.Errorf("%w: mã, loại, thời điểm sự cố", chung.ErrThieuThongTin)
	}
	s.TrangThai = MayTrangThai.Initial
	return &s, nil
}

func (s *SuCo) chuyen(ev SuKien, nguoi, ketQua string, now time.Time) error {
	if nguoi == "" {
		return fmt.Errorf("%w: người xử lý sự cố", chung.ErrThieuThongTin)
	}
	next, err := MayTrangThai.Fire(s.TrangThai, ev)
	if err != nil {
		return fmt.Errorf("sự cố %s: %w", s.Ma, err)
	}
	s.TrangThai, s.NguoiXuLy, s.KetQua, s.XuLyLuc = next, nguoi, ketQua, now
	return nil
}

// XuLyXong ghi nhận nhân viên đã xử lý xong (UC12 bước 4).
func (s *SuCo) XuLyXong(nhanVien, ketQua string, now time.Time) error {
	return s.chuyen(SKNhanVienXuLyXong, nhanVien, ketQua, now)
}

// ChuyenChoQuanLy khi không xác minh được chủ xe (UC12 3a).
func (s *SuCo) ChuyenChoQuanLy(nhanVien, lyDo string, now time.Time) error {
	return s.chuyen(SKKhongXacMinhDuoc, nhanVien, lyDo, now)
}

// QuanLyXuLyXong kết thúc sự cố đã chuyển cho quản lý.
func (s *SuCo) QuanLyXuLyXong(quanLy, ketQua string, now time.Time) error {
	return s.chuyen(SKQuanLyXuLyXong, quanLy, ketQua, now)
}

// NhatKyMoBarrier ghi một lần mở barrier thủ công.
//
// spec: QT17 "Mỗi lần mở barrier thủ công phải lưu người thực hiện, thời điểm
// và lý do.", PCN8
type NhatKyMoBarrier struct {
	Ma            string
	MaCong        string
	NguoiThucHien string
	ThoiDiem      time.Time
	LyDo          string
	SuCoMa        string // có thể rỗng
	BangTay       bool   // mở bằng tay thay vì gửi lại lệnh
}

var ErrThieuThongTinQT17 = errors.New("QT17: mở barrier thủ công phải có người thực hiện, thời điểm và lý do")

// TaoNhatKy kiểm tra QT17 và tạo bản ghi.
func TaoNhatKy(nk NhatKyMoBarrier) (*NhatKyMoBarrier, error) {
	if nk.Ma == "" || nk.MaCong == "" || nk.NguoiThucHien == "" || nk.LyDo == "" || nk.ThoiDiem.IsZero() {
		return nil, ErrThieuThongTinQT17
	}
	return &nk, nil
}
