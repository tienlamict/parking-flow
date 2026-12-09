// Package kientruc kiểm tra mã tuân theo kiến trúc Boundary–Control–Entity đã
// chọn (TK-01) và vẽ biểu đồ gói từ các câu lệnh import thật trong mã.
//
// Biểu đồ gói trong tài liệu thiết kế vì thế không thể lệch khỏi mã: nếu ai đó
// cho một thực thể gọi tới repository, test kiến trúc thất bại.
package kientruc

import (
	"cmp"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
)

// Module là đường dẫn module trong go.mod.
const Module = "parking-flow"

// TaiLieu là đường dẫn (tính từ gốc dự án) của biểu đồ gói sinh ra.
const TaiLieu = "docs/generated/goi.md"

// Quy là quy tắc phụ thuộc cho một nhóm gói. Mẫu "entity/*" khớp mọi gói con
// của entity; "*" khớp mọi gói. Thư viện chuẩn luôn được dùng.
type Quy struct {
	Goi      string
	DuocDung []string
	LyDo     string
}

// CacQuy là kiến trúc đích. Gói nào không khớp quy tắc nào bị coi là lỗi, để
// mỗi gói mới đều phải được đặt vào kiến trúc một cách có chủ ý.
var CacQuy = []Quy{
	{"internal/fsm", nil, "Máy trạng thái tổng quát, không biết gì về bãi xe (TK-05)"},
	{"internal/entity/*", []string{"internal/fsm", "internal/entity/*"}, "Entity không phụ thuộc Boundary, Control hay lưu trữ (TK-01)"},
	{"internal/boundary", []string{"internal/entity/*"}, "Interface tới tác nhân ngoài, chỉ dùng kiểu dữ liệu của Entity"},
	{"internal/boundary/sim", []string{"internal/boundary", "internal/entity/*"}, "Bản giả lập hiện thực interface Boundary (TK-10)"},
	{"internal/repository", []string{"internal/entity/*"}, "Lưu trữ Entity, không chứa quy tắc nghiệp vụ"},
	{"internal/control", []string{"internal/boundary", "internal/entity/*", "internal/repository", "internal/fsm"}, "Control điều phối Entity qua interface Boundary; không biết bản giả lập"},
	{"internal/model", []string{"internal/fsm", "internal/entity/*"}, "Danh sách biểu đồ trạng thái để đối chiếu với spec"},
	{"internal/dulieumau", []string{"internal/entity/*"}, "Dữ liệu mẫu chỉ là Entity"},
	{"internal/truyvet", nil, "Công cụ truy vết đọc mã nguồn dưới dạng văn bản"},
	{"internal/kientruc", nil, "Công cụ kiểm tra kiến trúc đọc mã nguồn dưới dạng văn bản"},
	{"internal/demo", []string{"*"}, "Kịch bản demo ghép toàn bộ hệ thống với thiết bị giả lập"},
	{"cmd/*", []string{"*"}, "Chương trình chạy"},
}

// Goi là một gói trong dự án và các gói nội bộ nó import (không kể test).
type Goi struct {
	Duong  string // tính từ gốc module, ví dụ "internal/control"
	Import []string
}

// DocGoi đọc mọi gói trong internal/ và cmd/.
func DocGoi(goc string) ([]Goi, error) {
	theoDuong := map[string]map[string]bool{}
	fset := token.NewFileSet()
	for _, tm := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(goc, tm), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return err
			}
			f, err := parser.ParseFile(fset, p, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(goc, filepath.Dir(p))
			duong := filepath.ToSlash(rel)
			if theoDuong[duong] == nil {
				theoDuong[duong] = map[string]bool{}
			}
			for _, im := range f.Imports {
				v := strings.Trim(im.Path.Value, `"`)
				if noiBo, ok := strings.CutPrefix(v, Module+"/"); ok {
					theoDuong[duong][noiBo] = true
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	var ds []Goi
	for duong, im := range theoDuong {
		g := Goi{Duong: duong}
		for v := range im {
			g.Import = append(g.Import, v)
		}
		slices.Sort(g.Import)
		ds = append(ds, g)
	}
	slices.SortFunc(ds, func(a, b Goi) int { return cmp.Compare(a.Duong, b.Duong) })
	return ds, nil
}

func khop(mau, goi string) bool {
	if mau == "*" {
		return true
	}
	if cha, ok := strings.CutSuffix(mau, "/*"); ok {
		return strings.HasPrefix(goi, cha+"/")
	}
	return mau == goi
}

func quyCua(goi string) (Quy, bool) {
	for _, q := range CacQuy {
		if khop(q.Goi, goi) {
			return q, true
		}
	}
	return Quy{}, false
}

// KiemTra trả về các phụ thuộc vi phạm kiến trúc và các gói chưa có quy tắc.
func KiemTra(ds []Goi) []string {
	var loi []string
	for _, g := range ds {
		q, ok := quyCua(g.Duong)
		if !ok {
			loi = append(loi, fmt.Sprintf("gói %s chưa được đặt vào kiến trúc (thêm vào kientruc.CacQuy)", g.Duong))
			continue
		}
		for _, im := range g.Import {
			if !slices.ContainsFunc(q.DuocDung, func(m string) bool { return khop(m, im) }) {
				loi = append(loi, fmt.Sprintf("%s không được import %s: %s", g.Duong, im, q.LyDo))
			}
		}
	}
	return loi
}

// tang gom các gói con của entity thành một nút trên biểu đồ tổng quát.
func tang(goi string) string {
	goi = strings.TrimPrefix(goi, "internal/")
	if strings.HasPrefix(goi, "entity/") {
		return "entity"
	}
	return goi
}

// Render sinh tài liệu gồm biểu đồ gói tổng quát, biểu đồ phụ thuộc giữa các
// gói thực thể, và bảng quy tắc.
func Render(ds []Goi) string {
	var b strings.Builder
	b.WriteString("# Biểu đồ gói sinh từ mã nguồn\n\n")
	b.WriteString("> Tệp sinh tự động bằng `go run ./cmd/modeltool goi`. Không sửa tay.\n")
	b.WriteString("> Mũi tên A → B nghĩa là gói A import gói B (không kể test). `test/conformance` thất bại nếu\n")
	b.WriteString("> một phụ thuộc vi phạm bảng quy tắc dưới đây hoặc tệp này cũ so với mã.\n\n")

	b.WriteString("## Toàn hệ thống\n\nCác gói `entity/*` được gộp thành một nút. Màu: Boundary cam, Control xanh dương, Entity xanh lá.\n\n")
	b.WriteString("```mermaid\nflowchart TD\n")
	canh := map[[2]string]bool{}
	nut := map[string]bool{}
	for _, g := range ds {
		tu := tang(g.Duong)
		nut[tu] = true
		for _, im := range g.Import {
			den := tang(im)
			if den != tu {
				canh[[2]string{tu, den}] = true
			}
		}
	}
	for _, n := range sapXep(nut) {
		fmt.Fprintf(&b, "    %s[\"%s\"]\n", idNut(n), n)
	}
	for _, c := range sapXepCanh(canh) {
		fmt.Fprintf(&b, "    %s --> %s\n", idNut(c[0]), idNut(c[1]))
	}
	b.WriteString("    classDef boundary fill:#fde7c8,stroke:#c77700\n")
	b.WriteString("    classDef control fill:#d6e6fb,stroke:#2f6db5\n")
	b.WriteString("    classDef entity fill:#d8f0d8,stroke:#2e7d32\n")
	for _, n := range sapXep(nut) {
		switch {
		case strings.HasPrefix(n, "boundary"):
			fmt.Fprintf(&b, "    class %s boundary\n", idNut(n))
		case n == "control":
			fmt.Fprintf(&b, "    class %s control\n", idNut(n))
		case n == "entity":
			fmt.Fprintf(&b, "    class %s entity\n", idNut(n))
		}
	}
	b.WriteString("```\n\n")

	b.WriteString("## Bên trong Entity\n\nMỗi lớp ở spec §6.1 là một gói (TK-02). Phụ thuộc giữa các gói thực thể phản ánh quan hệ giữa các lớp.\n\n")
	b.WriteString("```mermaid\nflowchart LR\n")
	nut, canh = map[string]bool{}, map[[2]string]bool{}
	for _, g := range ds {
		tu, ok := strings.CutPrefix(g.Duong, "internal/entity/")
		if !ok {
			continue
		}
		nut[tu] = true
		for _, im := range g.Import {
			if den, ok := strings.CutPrefix(im, "internal/entity/"); ok {
				canh[[2]string{tu, den}] = true
			}
		}
	}
	for _, n := range sapXep(nut) {
		fmt.Fprintf(&b, "    %s[\"%s\"]\n", idNut(n), n)
	}
	for _, c := range sapXepCanh(canh) {
		fmt.Fprintf(&b, "    %s --> %s\n", idNut(c[0]), idNut(c[1]))
	}
	b.WriteString("```\n\n")

	b.WriteString("## Quy tắc phụ thuộc\n\n| Gói | Được import (ngoài thư viện chuẩn) | Lý do |\n|---|---|---|\n")
	for _, q := range CacQuy {
		dung := "chỉ thư viện chuẩn"
		if len(q.DuocDung) > 0 {
			dung = "`" + strings.Join(q.DuocDung, "`, `") + "`"
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s |\n", q.Goi, dung, q.LyDo)
	}
	return b.String()
}

func idNut(s string) string { return strings.NewReplacer("/", "_", "-", "_").Replace(s) }

func sapXep(m map[string]bool) []string {
	var ds []string
	for k := range m {
		ds = append(ds, k)
	}
	slices.Sort(ds)
	return ds
}

func sapXepCanh(m map[[2]string]bool) [][2]string {
	var ds [][2]string
	for k := range m {
		ds = append(ds, k)
	}
	slices.SortFunc(ds, func(a, b [2]string) int { return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1])) })
	return ds
}
