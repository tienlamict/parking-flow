// Package truyvet sinh bảng truy vết giữa yêu cầu trong spec.md (QT, UC, PCN,
// NT) và mã nguồn, test (plan.md §1, năng lực 5).
//
// Nguồn dữ liệu là chú thích trong mã: mỗi hàm, kiểu hoặc biến được coi là
// hiện thực một yêu cầu nếu chú thích của nó (kể cả chú thích bên trong thân
// hàm) nhắc tới mã yêu cầu, ví dụ "// spec: QT13" hoặc "// UC09 bước 6". Với
// test, tên hàm cũng được tính, ví dụ TestNT6 hay TestUC08_2b.
package truyvet

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Nhom là loại yêu cầu, theo thứ tự xuất hiện trong spec.
type Nhom string

const (
	QuyTac      Nhom = "QT"
	UseCase     Nhom = "UC"
	PhiChucNang Nhom = "PCN"
	NghiemThu   Nhom = "NT"
)

// CacNhom theo thứ tự trình bày.
var CacNhom = []Nhom{QuyTac, UseCase, PhiChucNang, NghiemThu}

// TenNhom dùng làm tiêu đề trong tài liệu.
var TenNhom = map[Nhom]string{
	QuyTac:      "Quy tắc nghiệp vụ (spec §3)",
	UseCase:     "Use case (spec §4)",
	PhiChucNang: "Yêu cầu phi chức năng (spec §9)",
	NghiemThu:   "Tiêu chí nghiệm thu (spec §10)",
}

// YeuCau là một dòng trong các bảng của spec.
type YeuCau struct {
	Ma   string
	Nhom Nhom
	MoTa string
}

// ViTri là một khai báo trong mã có nhắc tới yêu cầu.
type ViTri struct {
	Tep    string // đường dẫn tính từ gốc dự án, dấu "/"
	Ten    string // ví dụ "DieuKhienRaVao.XeVao"
	LaTest bool
}

var (
	reDongBang = regexp.MustCompile(`^\|\s*((?:QT|UC|PCN|NT)\d+)\s*\|`)
	// Trong chú thích: mã đứng riêng như một từ.
	reChuThich = regexp.MustCompile(`\b(QT|UC|PCN|NT)(\d+)\b`)
	// Trong tên test: không có ranh giới từ, ví dụ TestUC08_2b.
	reTenTest = regexp.MustCompile(`(QT|UC|PCN|NT)(\d+)`)
)

// ChuanHoa đưa mã về dạng dùng trong spec: UC có hai chữ số, các loại khác không.
func ChuanHoa(loai, so string) string {
	n := strings.TrimLeft(so, "0")
	if n == "" {
		n = "0"
	}
	if loai == "UC" && len(n) < 2 {
		n = "0" + n
	}
	return loai + n
}

// DocSpec lấy các yêu cầu từ những bảng có cột đầu là mã. Một mã xuất hiện ở
// nhiều bảng (ví dụ UC ở §4.1 và §4.3) thì lấy lần đầu.
func DocSpec(spec string) []YeuCau {
	var ds []YeuCau
	daCo := map[string]bool{}
	for dong := range strings.SplitSeq(spec, "\n") {
		m := reDongBang.FindStringSubmatch(strings.TrimSpace(dong))
		if m == nil || daCo[m[1]] {
			continue
		}
		o := strings.Split(strings.Trim(strings.TrimSpace(dong), "|"), "|")
		for i := range o {
			o[i] = strings.TrimSpace(o[i])
		}
		yc := YeuCau{Ma: m[1]}
		switch {
		case strings.HasPrefix(yc.Ma, "QT"):
			yc.Nhom, yc.MoTa = QuyTac, o[1]
		case strings.HasPrefix(yc.Ma, "UC"):
			yc.Nhom, yc.MoTa = UseCase, o[1]
		case strings.HasPrefix(yc.Ma, "PCN"):
			yc.Nhom, yc.MoTa = PhiChucNang, o[1]+": "+o[2]
		case strings.HasPrefix(yc.Ma, "NT"):
			yc.Nhom, yc.MoTa = NghiemThu, o[1]+" → "+o[2]
		}
		daCo[yc.Ma] = true
		ds = append(ds, yc)
	}
	return ds
}

// ThuMucQuet là các thư mục chứa mã hiện thực và test. ThuMucBoQua không được
// quét: công cụ truy vết tự nhắc mã yêu cầu trong ví dụ, còn kịch bản demo chỉ
// trình diễn lại các use case đã hiện thực ở nơi khác.
var (
	ThuMucQuet  = []string{"internal", "test"}
	ThuMucBoQua = []string{"internal/truyvet", "internal/demo"}
)

// QuetMa đọc mọi tệp .go trong ThuMucQuet (trừ ThuMucBoQua) của dự án ở goc và
// trả về, cho mỗi mã yêu cầu, các khai báo nhắc tới nó.
func QuetMa(goc string) (map[string][]ViTri, error) {
	kq := map[string][]ViTri{}
	fset := token.NewFileSet()
	for _, tm := range ThuMucQuet {
		err := filepath.WalkDir(filepath.Join(goc, tm), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(goc, p)
			if d.IsDir() && slices.Contains(ThuMucBoQua, filepath.ToSlash(rel)) {
				return filepath.SkipDir
			}
			if d.IsDir() || !strings.HasSuffix(p, ".go") {
				return nil
			}
			f, err := parser.ParseFile(fset, p, nil, parser.ParseComments)
			if err != nil {
				return err
			}
			quetTep(f, filepath.ToSlash(rel), kq)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	for ma, ds := range kq {
		slices.SortFunc(ds, func(a, b ViTri) int {
			return cmp.Or(cmp.Compare(a.Tep, b.Tep), cmp.Compare(a.Ten, b.Ten))
		})
		kq[ma] = slices.Compact(ds)
	}
	return kq, nil
}

func quetTep(f *ast.File, tep string, kq map[string][]ViTri) {
	laTepTest := strings.HasSuffix(tep, "_test.go")
	them := func(ma []string, ten string, laTest bool) {
		for _, m := range ma {
			kq[m] = append(kq[m], ViTri{Tep: tep, Ten: ten, LaTest: laTest})
		}
	}
	// Chú thích của gói.
	if f.Doc != nil {
		them(timMa(reChuThich, f.Doc.Text()), "(gói "+f.Name.Name+")", laTepTest)
	}
	for _, k := range khaiBao(f.Decls, laTepTest) {
		var chu strings.Builder
		for _, cg := range f.Comments {
			if cg.Pos() >= k.tu && cg.End() <= k.den {
				chu.WriteString(cg.Text())
				chu.WriteByte('\n')
			}
		}
		ma := timMa(reChuThich, chu.String())
		if k.laTest {
			ma = append(ma, timMa(reTenTest, k.ten)...)
		}
		them(ma, k.ten, k.laTest)
	}
}

// khaiBaoCon là một khai báo và đoạn mã nguồn (kể cả chú thích) thuộc về nó.
type khaiBaoCon struct {
	ten     string
	laTest  bool
	tu, den token.Pos
}

// khaiBao tách các khai báo cấp gói. Khối var, const, type có ngoặc được tách
// thành từng phần tử, để chú thích của một hằng không bị gán cho hằng đầu khối.
func khaiBao(decls []ast.Decl, laTepTest bool) []khaiBaoCon {
	var ds []khaiBaoCon
	for _, decl := range decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			k := khaiBaoCon{ten: d.Name.Name, tu: d.Pos(), den: d.End()}
			if d.Recv != nil && len(d.Recv.List) > 0 {
				k.ten = tenKieu(d.Recv.List[0].Type) + "." + k.ten
			}
			if d.Doc != nil {
				k.tu = d.Doc.Pos()
			}
			k.laTest = laTepTest && strings.HasPrefix(d.Name.Name, "Test")
			ds = append(ds, k)
		case *ast.GenDecl:
			for i, s := range d.Specs {
				k := khaiBaoCon{tu: s.Pos(), den: s.End()}
				var doc, cuoiDong *ast.CommentGroup
				switch s := s.(type) {
				case *ast.TypeSpec:
					k.ten, doc, cuoiDong = s.Name.Name, s.Doc, s.Comment
				case *ast.ValueSpec:
					k.ten, doc, cuoiDong = s.Names[0].Name, s.Doc, s.Comment
				default:
					continue
				}
				if doc != nil {
					k.tu = doc.Pos()
				}
				if cuoiDong != nil {
					k.den = cuoiDong.End()
				}
				if len(d.Specs) == 1 || i == 0 {
					// Chú thích đặt trên cả khối được tính cho phần tử đầu.
					if d.Doc != nil {
						k.tu = d.Doc.Pos()
					}
				}
				if len(d.Specs) == 1 {
					k.den = max(k.den, d.End())
				}
				if k.ten != "_" {
					ds = append(ds, k)
				}
			}
		}
	}
	return ds
}

func tenKieu(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.StarExpr:
		return tenKieu(t.X)
	case *ast.Ident:
		return t.Name
	case *ast.IndexExpr:
		return tenKieu(t.X)
	case *ast.IndexListExpr:
		return tenKieu(t.X)
	}
	return fmt.Sprintf("%T", e)
}

func timMa(re *regexp.Regexp, s string) []string {
	var ds []string
	for _, m := range re.FindAllStringSubmatch(s, -1) {
		ds = append(ds, ChuanHoa(m[1], m[2]))
	}
	slices.Sort(ds)
	return slices.Compact(ds)
}
