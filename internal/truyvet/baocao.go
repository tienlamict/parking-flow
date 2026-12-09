package truyvet

import (
	"fmt"
	"path"
	"slices"
	"strings"
)

// TaiLieu là đường dẫn (tính từ gốc dự án) của bảng truy vết sinh ra.
const TaiLieu = "docs/traceability.md"

// NgoaiPhamVi là các yêu cầu chỉ được mô hình hóa, không cài đặt (plan.md §2).
// Thiết kế của chúng nằm trong docs/design-model.md.
var NgoaiPhamVi = map[string]string{
	"UC06": "Chỉ thiết kế, xem design-model.md mục Thiết kế cho phần không cài đặt",
	"UC07": "Chỉ thiết kế; thao tác khóa, mở khóa đã có ở thực thể VeThang",
	"UC13": "Chỉ thiết kế; trạng thái Bảo trì đã có ở biểu đồ ô đỗ",
	"UC14": "Chỉ thiết kế; kiểm tra trùng hiệu lực bảng giá đã có ở thực thể BangGia",
	"UC15": "Chỉ thiết kế",
	"PCN3": "Chỉ thiết kế, xem biểu đồ triển khai trong design-model.md",
	"PCN6": "Chỉ thiết kế",
	"PCN7": "Chỉ thiết kế",
	"NT11": "Chỉ thiết kế, xem biểu đồ tuần tự đồng bộ trong design-model.md",
}

// KiemTra trả về các vấn đề làm bảng truy vết không đầy đủ:
//   - yêu cầu trong spec không có mã nào nhắc tới và không được khai báo ngoài phạm vi;
//   - tiêu chí nghiệm thu trong phạm vi nhưng không có test;
//   - mã hoặc khai báo ngoài phạm vi nhắc tới yêu cầu không có trong spec.
func KiemTra(ds []YeuCau, vt map[string][]ViTri) []string {
	var loi []string
	trongSpec := map[string]bool{}
	for _, yc := range ds {
		trongSpec[yc.Ma] = true
		_, ngoai := NgoaiPhamVi[yc.Ma]
		ma, test := tach(vt[yc.Ma])
		switch {
		case ngoai:
		case len(ma)+len(test) == 0:
			loi = append(loi, fmt.Sprintf("%s không có mã hay test nào nhắc tới, cũng không được khai báo ngoài phạm vi", yc.Ma))
		case yc.Nhom == NghiemThu && len(test) == 0:
			loi = append(loi, fmt.Sprintf("%s chưa có test", yc.Ma))
		}
	}
	var la []string
	for ma, ds := range vt {
		if !trongSpec[ma] {
			la = append(la, fmt.Sprintf("%s không có trong spec, được nhắc ở %s (%s)", ma, ds[0].Tep, ds[0].Ten))
		}
	}
	for ma := range NgoaiPhamVi {
		if !trongSpec[ma] {
			la = append(la, fmt.Sprintf("NgoaiPhamVi khai báo %s nhưng spec không có", ma))
		}
	}
	slices.Sort(la)
	return append(loi, la...)
}

// Render sinh bảng truy vết dạng markdown. Kết quả chỉ phụ thuộc spec và mã,
// không chứa thời điểm sinh.
func Render(ds []YeuCau, vt map[string][]ViTri) string {
	var b strings.Builder
	b.WriteString("# Bảng truy vết yêu cầu\n\n")
	b.WriteString("> Tệp sinh tự động bằng `go run ./cmd/modeltool truyvet`. Không sửa tay.\n")
	b.WriteString("> Nguồn: chú thích nhắc tới mã yêu cầu trong mã nguồn (ví dụ `// spec: QT13`, `// UC09 bước 6`) và tên test.\n")
	b.WriteString("> `test/conformance` thất bại nếu một yêu cầu không có mã nào nhắc tới mà cũng không được khai báo ngoài phạm vi,\n")
	b.WriteString("> nếu một tiêu chí nghiệm thu chưa có test, hoặc nếu tệp này cũ so với mã.\n\n")

	b.WriteString("## Tổng hợp\n\n| Nhóm | Số yêu cầu | Có mã | Có test | Ngoài phạm vi cài đặt |\n|---|---|---|---|---|\n")
	for _, n := range CacNhom {
		var tong, coMa, coTest, ngoai int
		for _, yc := range ds {
			if yc.Nhom != n {
				continue
			}
			tong++
			ma, test := tach(vt[yc.Ma])
			if len(ma) > 0 {
				coMa++
			}
			if len(test) > 0 {
				coTest++
			}
			if _, ok := NgoaiPhamVi[yc.Ma]; ok {
				ngoai++
			}
		}
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %d |\n", TenNhom[n], tong, coMa, coTest, ngoai)
	}
	b.WriteString("\n")

	for _, n := range CacNhom {
		fmt.Fprintf(&b, "## %s\n\n| Mã | Nội dung | Mã nguồn | Test |\n|---|---|---|---|\n", TenNhom[n])
		for _, yc := range ds {
			if yc.Nhom != n {
				continue
			}
			ma, test := tach(vt[yc.Ma])
			oMa := theoTep(ma)
			if lyDo, ok := NgoaiPhamVi[yc.Ma]; ok {
				oMa = strings.TrimPrefix(oMa+"<br>", "—<br>") + "*Ngoài phạm vi cài đặt.* " + lyDo
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", yc.Ma, rutGon(yc.MoTa, 90), oMa, theoTep(test))
		}
		b.WriteString("\n")
	}
	return b.String()
}

func tach(ds []ViTri) (ma, test []ViTri) {
	for _, v := range ds {
		if v.LaTest {
			test = append(test, v)
		} else if !strings.HasSuffix(v.Tep, "_test.go") {
			ma = append(ma, v)
		}
	}
	return ma, test
}

// theoTep gom các khai báo theo tệp: "[entity/luotgui/tinhphi.go](…): TinhPhi, …".
func theoTep(ds []ViTri) string {
	if len(ds) == 0 {
		return "—"
	}
	var dong []string
	for i := 0; i < len(ds); {
		j := i
		var ten []string
		for j < len(ds) && ds[j].Tep == ds[i].Tep {
			ten = append(ten, "`"+ds[j].Ten+"`")
			j++
		}
		hien := strings.TrimPrefix(ds[i].Tep, "internal/")
		dong = append(dong, fmt.Sprintf("[%s](%s): %s", hien, path.Join("..", ds[i].Tep), strings.Join(ten, ", ")))
		i = j
	}
	return strings.Join(dong, "<br>")
}

func rutGon(s string, toiDa int) string {
	s = strings.ReplaceAll(s, "|", "/")
	r := []rune(s)
	if len(r) <= toiDa {
		return s
	}
	cat := string(r[:toiDa])
	if i := strings.LastIndex(cat, " "); i > 0 {
		cat = cat[:i]
	}
	return cat + "…"
}
