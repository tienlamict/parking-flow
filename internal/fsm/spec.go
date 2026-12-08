package fsm

import (
	"bufio"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

var (
	reHeading   = regexp.MustCompile(`^#{1,6}\s+(\d+(?:\.\d+)*)\.?\s`)
	reStateDecl = regexp.MustCompile(`^state\s+"([^"]+)"\s+as\s+(\S+)$`)
	reArrow     = regexp.MustCompile(`^(\S+)\s*-->\s*(\S+?)(?:\s*:\s*(.+))?$`)
)

// ExtractStateDiagrams tìm các khối ```mermaid chứa stateDiagram-v2 trong tài
// liệu markdown, trả về nội dung mỗi khối theo số mục của tiêu đề gần nhất phía
// trên. Ví dụ khối dưới tiêu đề "### 7.1. Đặt chỗ" có khóa "7.1".
func ExtractStateDiagrams(markdown string) map[string]string {
	out := map[string]string{}
	section := ""
	var block []string
	inBlock := false

	sc := bufio.NewScanner(strings.NewReader(markdown))
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r")
		trimmed := strings.TrimSpace(line)
		switch {
		case inBlock && trimmed == "```":
			inBlock = false
			if len(block) > 0 && strings.TrimSpace(block[0]) == "stateDiagram-v2" {
				out[section] = strings.Join(block, "\n")
			}
			block = nil
		case inBlock:
			if len(block) == 0 && trimmed == "" {
				continue
			}
			block = append(block, line)
		case trimmed == "```mermaid":
			inBlock = true
		default:
			if m := reHeading.FindStringSubmatch(line); m != nil {
				section = m[1]
			}
		}
	}
	return out
}

// ParseStateDiagram đọc một biểu đồ stateDiagram-v2 và trả về các mũi tên,
// trong đó định danh (alias) đã được thay bằng nhãn trạng thái.
func ParseStateDiagram(src string) ([]Edge, error) {
	labels := map[string]string{PseudoState: PseudoState}
	var edges []Edge
	for i, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		switch {
		case line == "", line == "stateDiagram-v2", strings.HasPrefix(line, "%%"):
			continue
		case reStateDecl.MatchString(line):
			m := reStateDecl.FindStringSubmatch(line)
			labels[m[2]] = m[1]
		case reArrow.MatchString(line):
			m := reArrow.FindStringSubmatch(line)
			edges = append(edges, Edge{
				From:  resolve(labels, m[1]),
				To:    resolve(labels, m[2]),
				Label: strings.TrimSpace(m[3]),
			})
		default:
			return nil, fmt.Errorf("dòng %d: không hiểu cú pháp %q", i+1, line)
		}
	}
	return edges, nil
}

func resolve(labels map[string]string, id string) string {
	if l, ok := labels[id]; ok {
		return l
	}
	return id // trạng thái không khai báo alias thì dùng chính định danh
}

// ParseSpec đọc mọi biểu đồ trạng thái trong spec, theo số mục.
func ParseSpec(markdown string) (map[string][]Edge, error) {
	out := map[string][]Edge{}
	for section, src := range ExtractStateDiagrams(markdown) {
		edges, err := ParseStateDiagram(src)
		if err != nil {
			return nil, fmt.Errorf("biểu đồ mục %s: %w", section, err)
		}
		out[section] = edges
	}
	return out, nil
}

// Conform đối chiếu một biểu đồ trong mã với biểu đồ trong spec.
//
// Mã được phép khác spec, nhưng mọi khác biệt phải được khai báo trong
// Deviations kèm mã phản hồi. Conform trả về danh sách vấn đề; rỗng nghĩa là
// mã khớp spec, sai khác (nếu có) đều đã được khai báo đúng.
func Conform(m Model, spec map[string][]Edge) []string {
	d := m.Describe()
	var problems []string
	report := func(format string, args ...any) {
		problems = append(problems, fmt.Sprintf(format, args...))
	}

	var added, removed []Edge
	newDiagram := 0
	for _, dv := range d.Deviations {
		if dv.Feedback == "" {
			report("khai báo lệch spec %q chưa có mã phản hồi MF-xx", dv.Edge)
		}
		switch dv.Kind {
		case Added:
			added = append(added, dv.Edge)
		case Removed:
			removed = append(removed, dv.Edge)
		case NewDiagram:
			newDiagram++
		default:
			report("loại khai báo lệch không hợp lệ %q", dv.Kind)
		}
	}

	if d.SpecSection == "" {
		if newDiagram != 1 || len(added)+len(removed) > 0 {
			report("spec chưa có biểu đồ cho %s: phải khai báo đúng một Deviation loại %q", d.Name, NewDiagram)
		}
		return problems
	}
	if newDiagram > 0 {
		report("%s có biểu đồ ở spec mục %s nên không được khai báo %q", d.Name, d.SpecSection, NewDiagram)
	}

	specEdges, ok := spec[d.SpecSection]
	if !ok {
		report("spec không có biểu đồ trạng thái ở mục %s", d.SpecSection)
		return problems
	}

	onlySpec, onlyCode := Diff(specEdges, m.Edges())
	for _, e := range onlySpec {
		if !slices.Contains(removed, e) {
			report("spec có nhưng mã không có, và chưa khai báo %q: %s", Removed, e)
		}
	}
	for _, e := range removed {
		if !slices.Contains(onlySpec, e) {
			report("khai báo %q nhưng thực tế không lệch spec: %s", Removed, e)
		}
	}
	for _, e := range onlyCode {
		if !slices.Contains(added, e) {
			report("mã có nhưng spec không có, và chưa khai báo %q: %s", Added, e)
		}
	}
	for _, e := range added {
		if !slices.Contains(onlyCode, e) {
			report("khai báo %q nhưng thực tế không lệch spec: %s", Added, e)
		}
	}
	return problems
}
