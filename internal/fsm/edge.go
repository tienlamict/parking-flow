package fsm

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
)

// Edge là một mũi tên trên biểu đồ ở dạng chuỗi, dùng để so mã với spec.
// From hoặc To có thể là PseudoState. Label rỗng với mũi tên từ hoặc tới [*].
type Edge struct {
	From  string
	To    string
	Label string
}

// EdgeOf tạo Edge từ trạng thái và sự kiện có kiểu.
func EdgeOf[S, E Label](from, to S, ev E) Edge {
	return Edge{From: string(from), To: string(to), Label: string(ev)}
}

func (e Edge) String() string {
	if e.Label == "" {
		return e.From + " --> " + e.To
	}
	return e.From + " --> " + e.To + " : " + e.Label
}

// DeviationKind cho biết mã khác spec theo cách nào.
type DeviationKind string

const (
	// Added: mũi tên có trong mã nhưng không có trong spec.
	Added DeviationKind = "Thêm"
	// Removed: mũi tên có trong spec nhưng mã không dùng.
	Removed DeviationKind = "Bỏ"
	// NewDiagram: spec chưa có biểu đồ cho thực thể này; toàn bộ biểu đồ là đề xuất mới.
	NewDiagram DeviationKind = "Biểu đồ mới"
)

// Deviation là một chỗ mã cố ý khác spec, phát hiện trong quá trình cài đặt.
type Deviation struct {
	Kind DeviationKind
	// Edge là mũi tên bị thêm hoặc bỏ. Để trống với NewDiagram.
	Edge Edge
	// Feedback là mã mục trong docs/model-feedback.md, ví dụ "MF-05".
	Feedback string
	// Reason giải thích ngắn gọn vì sao cần khác spec.
	Reason string
}

// Diff so hai tập mũi tên, trả về những mũi tên chỉ có ở spec và chỉ có ở code,
// đã sắp xếp để kết quả ổn định.
func Diff(spec, code []Edge) (onlySpec, onlyCode []Edge) {
	for _, e := range spec {
		if !slices.Contains(code, e) && !slices.Contains(onlySpec, e) {
			onlySpec = append(onlySpec, e)
		}
	}
	for _, e := range code {
		if !slices.Contains(spec, e) && !slices.Contains(onlyCode, e) {
			onlyCode = append(onlyCode, e)
		}
	}
	SortEdges(onlySpec)
	SortEdges(onlyCode)
	return onlySpec, onlyCode
}

// SortEdges sắp xếp mũi tên theo From, To, Label.
func SortEdges(edges []Edge) {
	slices.SortFunc(edges, func(a, b Edge) int {
		return cmp.Or(cmp.Compare(a.From, b.From), cmp.Compare(a.To, b.To), cmp.Compare(a.Label, b.Label))
	})
}

var boDau = func() map[rune]rune {
	groups := map[rune]string{
		'a': "àáảãạăằắẳẵặâầấẩẫậ",
		'e': "èéẻẽẹêềếểễệ",
		'i': "ìíỉĩị",
		'o': "òóỏõọôồốổỗộơờớởỡợ",
		'u': "ùúủũụưừứửữự",
		'y': "ỳýỷỹỵ",
		'd': "đ",
	}
	m := map[rune]rune{}
	for base, chars := range groups {
		for _, r := range chars {
			m[r] = base
			m[unicode.ToUpper(r)] = unicode.ToUpper(base)
		}
	}
	return m
}()

// Alias tạo định danh Mermaid từ nhãn tiếng Việt: bỏ dấu, viết hoa chữ đầu mỗi
// từ, bỏ khoảng trắng. Ví dụ "Chờ đặt cọc" → "ChoDatCoc".
func Alias(label string) string {
	var b strings.Builder
	upperNext := true
	for _, r := range label {
		if unicode.Is(unicode.Mn, r) { // dấu tổ hợp, nếu chuỗi ở dạng NFD
			continue
		}
		if base, ok := boDau[r]; ok {
			r = base
		}
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			upperNext = true
			continue
		}
		if upperNext {
			r = unicode.ToUpper(r)
			upperNext = false
		}
		b.WriteRune(r)
	}
	return b.String()
}
