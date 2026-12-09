package conformance

import (
	"os"
	"strings"
	"testing"

	"parking-flow/internal/kientruc"
	"parking-flow/internal/truyvet"
)

const goc = "../.."

// Mỗi yêu cầu trong spec phải được mã hoặc test nhắc tới, hoặc được khai báo
// là chỉ thiết kế; mỗi tiêu chí nghiệm thu trong phạm vi phải có test; mã không
// được nhắc tới yêu cầu mà spec không có.
func TestTruyVetDayDu(t *testing.T) {
	raw, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatal(err)
	}
	vt, err := truyvet.QuetMa(goc)
	if err != nil {
		t.Fatal(err)
	}
	for _, loi := range truyvet.KiemTra(truyvet.DocSpec(string(raw)), vt) {
		t.Error(loi)
	}
}

func TestBangTruyVetConMoi(t *testing.T) {
	raw, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatal(err)
	}
	vt, err := truyvet.QuetMa(goc)
	if err != nil {
		t.Fatal(err)
	}
	soSanhTaiLieu(t, truyvet.TaiLieu, truyvet.Render(truyvet.DocSpec(string(raw)), vt), "truyvet")
}

// Các gói tuân theo quy tắc phụ thuộc của kiến trúc Boundary–Control–Entity.
func TestKienTrucBCE(t *testing.T) {
	goi, err := kientruc.DocGoi(goc)
	if err != nil {
		t.Fatal(err)
	}
	for _, loi := range kientruc.KiemTra(goi) {
		t.Error(loi)
	}
}

func TestBieuDoGoiConMoi(t *testing.T) {
	goi, err := kientruc.DocGoi(goc)
	if err != nil {
		t.Fatal(err)
	}
	soSanhTaiLieu(t, kientruc.TaiLieu, kientruc.Render(goi), "goi")
}

// Bộ kiểm tra kiến trúc phải bắt được vi phạm: một thực thể dùng repository.
func TestKienTrucBatDuocViPham(t *testing.T) {
	sai := []kientruc.Goi{{Duong: "internal/entity/datcho", Import: []string{"internal/repository"}}}
	if loi := kientruc.KiemTra(sai); len(loi) != 1 {
		t.Fatalf("muốn 1 vi phạm, nhận %v", loi)
	}
	moi := []kientruc.Goi{{Duong: "internal/goimoi"}}
	if loi := kientruc.KiemTra(moi); len(loi) != 1 {
		t.Fatalf("gói chưa có quy tắc phải bị báo, nhận %v", loi)
	}
}

func soSanhTaiLieu(t *testing.T, tep, want, lenh string) {
	t.Helper()
	raw, err := os.ReadFile(goc + "/" + tep)
	if err != nil {
		t.Fatalf("chưa có %s, chạy: go run ./cmd/modeltool %s", tep, lenh)
	}
	if strings.ReplaceAll(string(raw), "\r\n", "\n") != want {
		t.Fatalf("%s đã cũ so với mã, chạy: go run ./cmd/modeltool %s", tep, lenh)
	}
}
