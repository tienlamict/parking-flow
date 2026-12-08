// Package fsm hiện thực biểu đồ trạng thái UML (spec §7) thành bảng chuyển
// trạng thái chạy được.
//
// Mỗi thực thể có vòng đời (DatCho, VeThang, LuotGui, ODo, ThanhToan) khai báo
// một Machine. Phương thức nghiệp vụ của thực thể chỉ đổi trạng thái qua Fire,
// không gán trực tiếp, nên mã không thể đi một đường mà biểu đồ không có.
//
// Giá trị chuỗi của trạng thái và sự kiện chính là nhãn trên biểu đồ trong
// spec.md. Nhờ vậy test có thể so bảng trong mã với biểu đồ trong spec
// (xem Conform).
package fsm

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Label là ràng buộc cho kiểu trạng thái và kiểu sự kiện: một kiểu chuỗi có
// giá trị là nhãn tiếng Việt trên biểu đồ.
type Label interface{ ~string }

// PseudoState là trạng thái giả [*] của UML: điểm bắt đầu hoặc điểm kết thúc.
const PseudoState = "[*]"

// Transition là một mũi tên trên biểu đồ: từ From, khi có Event, sang To.
type Transition[S, E Label] struct {
	From  S
	Event E
	To    S
}

// Machine là một biểu đồ trạng thái.
type Machine[S, E Label] struct {
	// Name là tên lớp trong biểu đồ lớp spec §6.1, ví dụ "DatCho".
	Name string
	// SpecSection là số mục chứa biểu đồ trong spec.md, ví dụ "7.1".
	// Để trống nếu spec chưa có biểu đồ cho thực thể này.
	SpecSection string
	Initial     S
	Final       []S
	Transitions []Transition[S, E]
	// Deviations liệt kê những chỗ mã cố ý khác spec, kèm mã phản hồi trong
	// docs/model-feedback.md. Test đối chiếu yêu cầu danh sách này phải khớp
	// chính xác với khác biệt thực tế.
	Deviations []Deviation
}

// InvalidTransitionError báo sự kiện không hợp lệ ở trạng thái hiện tại.
type InvalidTransitionError struct {
	Machine string
	From    string
	Event   string
}

func (e *InvalidTransitionError) Error() string {
	return fmt.Sprintf("%s: không có chuyển trạng thái từ %q khi %q", e.Machine, e.From, e.Event)
}

// ErrInvalidTransition dùng với errors.Is để nhận biết mọi lỗi chuyển trạng thái.
var ErrInvalidTransition = errors.New("chuyển trạng thái không hợp lệ")

func (e *InvalidTransitionError) Is(target error) bool { return target == ErrInvalidTransition }

// Fire trả về trạng thái kế tiếp khi sự kiện ev xảy ra ở trạng thái from.
// Nếu biểu đồ không có mũi tên tương ứng, trả về from và InvalidTransitionError.
func (m Machine[S, E]) Fire(from S, ev E) (S, error) {
	for _, t := range m.Transitions {
		if t.From == from && t.Event == ev {
			return t.To, nil
		}
	}
	return from, &InvalidTransitionError{Machine: m.Name, From: string(from), Event: string(ev)}
}

// Run áp dụng lần lượt các sự kiện từ trạng thái from. Dừng ở sự kiện đầu tiên
// không hợp lệ và trả về trạng thái ngay trước đó cùng lỗi.
func (m Machine[S, E]) Run(from S, evs ...E) (S, error) {
	cur := from
	for _, ev := range evs {
		next, err := m.Fire(cur, ev)
		if err != nil {
			return cur, err
		}
		cur = next
	}
	return cur, nil
}

// Can cho biết sự kiện ev có hợp lệ ở trạng thái from không.
func (m Machine[S, E]) Can(from S, ev E) bool {
	_, err := m.Fire(from, ev)
	return err == nil
}

// IsFinal cho biết s có phải trạng thái kết thúc không.
func (m Machine[S, E]) IsFinal(s S) bool { return slices.Contains(m.Final, s) }

// EventsFrom liệt kê các sự kiện hợp lệ ở trạng thái s, theo thứ tự khai báo.
func (m Machine[S, E]) EventsFrom(s S) []E {
	var evs []E
	for _, t := range m.Transitions {
		if t.From == s {
			evs = append(evs, t.Event)
		}
	}
	return evs
}

// States liệt kê mọi trạng thái theo thứ tự xuất hiện đầu tiên.
func (m Machine[S, E]) States() []S {
	var out []S
	add := func(s S) {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	add(m.Initial)
	for _, t := range m.Transitions {
		add(t.From)
		add(t.To)
	}
	for _, f := range m.Final {
		add(f)
	}
	return out
}

// Validate kiểm tra các tính chất mà một biểu đồ trạng thái đúng phải có.
// Các lỗi này là lỗi của mô hình, không phải lỗi lập trình.
func (m Machine[S, E]) Validate() error {
	var errs []error
	fail := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf("%s: "+format, append([]any{m.Name}, args...)...))
	}

	var zero S
	if m.Initial == zero {
		fail("chưa có trạng thái khởi đầu")
	}

	// Tất định: một trạng thái không có hai mũi tên cùng sự kiện.
	type key struct {
		from S
		ev   E
	}
	seen := map[key]bool{}
	for _, t := range m.Transitions {
		if t.From == zero || t.To == zero || t.Event == "" {
			fail("mũi tên thiếu thông tin: %+v", t)
		}
		k := key{t.From, t.Event}
		if seen[k] {
			fail("không tất định: %q có hai mũi tên cùng sự kiện %q", t.From, t.Event)
		}
		seen[k] = true
	}

	// Trạng thái kết thúc không có mũi tên đi ra.
	for _, t := range m.Transitions {
		if m.IsFinal(t.From) {
			fail("trạng thái kết thúc %q vẫn có mũi tên đi ra (%q)", t.From, t.Event)
		}
	}

	// Mọi trạng thái đi tới được từ trạng thái khởi đầu.
	reached := map[S]bool{m.Initial: true}
	queue := []S{m.Initial}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, t := range m.Transitions {
			if t.From == cur && !reached[t.To] {
				reached[t.To] = true
				queue = append(queue, t.To)
			}
		}
	}
	for _, s := range m.States() {
		if !reached[s] {
			fail("trạng thái %q không thể đạt tới từ trạng thái khởi đầu", s)
		}
	}

	// Không có trạng thái "chết": trạng thái không phải kết thúc phải có lối ra.
	for _, s := range m.States() {
		if !m.IsFinal(s) && len(m.EventsFrom(s)) == 0 {
			fail("trạng thái %q không phải kết thúc nhưng không có mũi tên đi ra", s)
		}
	}

	return errors.Join(errs...)
}

// Edges trả về mọi mũi tên của biểu đồ, gồm cả mũi tên từ và tới [*].
func (m Machine[S, E]) Edges() []Edge {
	edges := []Edge{{From: PseudoState, To: string(m.Initial)}}
	for _, t := range m.Transitions {
		edges = append(edges, EdgeOf(t.From, t.To, t.Event))
	}
	for _, f := range m.Final {
		edges = append(edges, Edge{From: string(f), To: PseudoState})
	}
	return edges
}

// Mermaid sinh biểu đồ stateDiagram-v2 từ bảng chuyển trạng thái, cùng cú pháp
// với spec.md, để so sánh trực quan mã với spec.
func (m Machine[S, E]) Mermaid() string {
	var b strings.Builder
	b.WriteString("stateDiagram-v2\n")
	for _, s := range m.States() {
		fmt.Fprintf(&b, "    state %q as %s\n", string(s), Alias(string(s)))
	}
	b.WriteString("\n")
	id := func(s string) string {
		if s == PseudoState {
			return s
		}
		return Alias(s)
	}
	for _, e := range m.Edges() {
		if e.Label == "" {
			fmt.Fprintf(&b, "    %s --> %s\n", id(e.From), id(e.To))
		} else {
			fmt.Fprintf(&b, "    %s --> %s : %s\n", id(e.From), id(e.To), e.Label)
		}
	}
	return b.String()
}

// Describe trả về thông tin mô tả, dùng cho Model.
func (m Machine[S, E]) Describe() Description {
	return Description{Name: m.Name, SpecSection: m.SpecSection, Deviations: m.Deviations}
}

// Description là phần thông tin không phụ thuộc kiểu của một Machine.
type Description struct {
	Name        string
	SpecSection string
	Deviations  []Deviation
}

// Model là dạng không generic của Machine, để gom mọi biểu đồ vào một danh sách
// cho test đối chiếu và công cụ sinh tài liệu.
type Model interface {
	Describe() Description
	Edges() []Edge
	Mermaid() string
	Validate() error
}

var _ Model = Machine[string, string]{}
