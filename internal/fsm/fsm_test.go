package fsm

import (
	"errors"
	"strings"
	"testing"
)

type st string
type ev string

func denGiaoThong() Machine[st, ev] {
	return Machine[st, ev]{
		Name:    "Den",
		Initial: "Đỏ",
		Final:   []st{"Tắt"},
		Transitions: []Transition[st, ev]{
			{From: "Đỏ", Event: "Hết giờ", To: "Xanh"},
			{From: "Xanh", Event: "Hết giờ", To: "Vàng"},
			{From: "Vàng", Event: "Hết giờ", To: "Đỏ"},
			{From: "Đỏ", Event: "Tắt điện", To: "Tắt"},
		},
	}
}

func TestFire(t *testing.T) {
	m := denGiaoThong()
	got, err := m.Fire("Đỏ", "Hết giờ")
	if err != nil || got != "Xanh" {
		t.Fatalf("Fire(Đỏ, Hết giờ) = %q, %v; muốn Xanh", got, err)
	}

	got, err = m.Fire("Xanh", "Tắt điện")
	if !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("muốn ErrInvalidTransition, nhận %v", err)
	}
	if got != "Xanh" {
		t.Errorf("khi lỗi phải giữ trạng thái cũ, nhận %q", got)
	}
}

func TestRun(t *testing.T) {
	m := denGiaoThong()
	got, err := m.Run("Đỏ", "Hết giờ", "Hết giờ", "Hết giờ", "Tắt điện")
	if err != nil || got != "Tắt" {
		t.Fatalf("Run = %q, %v; muốn Tắt", got, err)
	}
	got, err = m.Run("Đỏ", "Hết giờ", "Tắt điện")
	if err == nil || got != "Xanh" {
		t.Fatalf("Run phải dừng ở Xanh với lỗi, nhận %q, %v", got, err)
	}
}

func TestValidate_HopLe(t *testing.T) {
	if err := denGiaoThong().Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestValidate_PhatHienLoiMoHinh(t *testing.T) {
	tests := []struct {
		ten     string
		sua     func(*Machine[st, ev])
		chuaLoi string
	}{
		{
			ten: "không tất định",
			sua: func(m *Machine[st, ev]) {
				m.Transitions = append(m.Transitions, Transition[st, ev]{"Đỏ", "Hết giờ", "Vàng"})
			},
			chuaLoi: "không tất định",
		},
		{
			ten: "trạng thái không đạt tới được",
			sua: func(m *Machine[st, ev]) {
				m.Transitions = append(m.Transitions, Transition[st, ev]{"Nhấp nháy", "Hết giờ", "Đỏ"})
			},
			chuaLoi: "không thể đạt tới",
		},
		{
			ten:     "trạng thái chết",
			sua:     func(m *Machine[st, ev]) { m.Final = nil },
			chuaLoi: "không có mũi tên đi ra",
		},
		{
			ten:     "trạng thái kết thúc có lối ra",
			sua:     func(m *Machine[st, ev]) { m.Final = append(m.Final, "Vàng") },
			chuaLoi: "trạng thái kết thúc \"Vàng\"",
		},
		{
			ten:     "thiếu trạng thái khởi đầu",
			sua:     func(m *Machine[st, ev]) { m.Initial = "" },
			chuaLoi: "chưa có trạng thái khởi đầu",
		},
	}
	for _, tt := range tests {
		t.Run(tt.ten, func(t *testing.T) {
			m := denGiaoThong()
			tt.sua(&m)
			err := m.Validate()
			if err == nil || !strings.Contains(err.Error(), tt.chuaLoi) {
				t.Fatalf("muốn lỗi chứa %q, nhận %v", tt.chuaLoi, err)
			}
		})
	}
}

func TestAlias(t *testing.T) {
	tests := map[string]string{
		"Chờ đặt cọc":   "ChoDatCoc",
		"Đã xác nhận":   "DaXacNhan",
		"Bị khóa":       "BiKhoa",
		"Trống":         "Trong",
		"Chờ đối soát":  "ChoDoiSoat",
		"Chờ̀ dạng NFD": "ChoDangNFD", // dấu tổ hợp bị bỏ
	}
	for in, want := range tests {
		if got := Alias(in); got != want {
			t.Errorf("Alias(%q) = %q, muốn %q", in, got, want)
		}
	}
}

const tailieuMau = "# 7. Mô hình\n" +
	"### 7.1. Đèn\n\n" +
	"```mermaid\n" +
	"stateDiagram-v2\n" +
	"    state \"Đỏ\" as Do\n" +
	"    state \"Xanh\" as Xanh\n" +
	"    state \"Vàng\" as Vang\n" +
	"    state \"Tắt\" as Tat\n\n" +
	"    [*] --> Do\n" +
	"    Do --> Xanh : Hết giờ\n" +
	"    Xanh --> Vang : Hết giờ\n" +
	"    Vang --> Do : Hết giờ\n" +
	"    Do --> Tat : Tắt điện\n" +
	"    Tat --> [*]\n" +
	"```\n\n" +
	"## 8. Khác\n\n" +
	"```mermaid\nsequenceDiagram\n    A->>B: x\n```\n"

func TestExtractVaParse(t *testing.T) {
	spec, err := ParseSpec(tailieuMau)
	if err != nil {
		t.Fatal(err)
	}
	if len(spec) != 1 {
		t.Fatalf("muốn 1 biểu đồ trạng thái (bỏ qua sequenceDiagram), nhận %d", len(spec))
	}
	edges := spec["7.1"]
	want := Edge{From: "Xanh", To: "Vàng", Label: "Hết giờ"}
	found := false
	for _, e := range edges {
		if e == want {
			found = true
		}
	}
	if !found {
		t.Fatalf("không thấy %s trong %v", want, edges)
	}
}

func TestParse_CuPhapLa(t *testing.T) {
	if _, err := ParseStateDiagram("stateDiagram-v2\n    A -> B\n"); err == nil {
		t.Fatal("muốn lỗi với cú pháp không hiểu được")
	}
}

func TestConform(t *testing.T) {
	spec, _ := ParseSpec(tailieuMau)

	t.Run("khớp hoàn toàn", func(t *testing.T) {
		m := denGiaoThong()
		m.SpecSection = "7.1"
		if p := Conform(m, spec); len(p) > 0 {
			t.Fatal(p)
		}
	})

	t.Run("lệch nhưng chưa khai báo", func(t *testing.T) {
		m := denGiaoThong()
		m.SpecSection = "7.1"
		m.Transitions = append(m.Transitions, Transition[st, ev]{"Xanh", "Tắt điện", "Tắt"})
		if p := Conform(m, spec); len(p) != 1 || !strings.Contains(p[0], "chưa khai báo") {
			t.Fatalf("muốn đúng 1 vấn đề 'chưa khai báo', nhận %v", p)
		}
	})

	t.Run("lệch và đã khai báo", func(t *testing.T) {
		m := denGiaoThong()
		m.SpecSection = "7.1"
		m.Transitions = append(m.Transitions, Transition[st, ev]{"Xanh", "Tắt điện", "Tắt"})
		m.Deviations = []Deviation{{Kind: Added, Edge: Edge{"Xanh", "Tắt", "Tắt điện"}, Feedback: "MF-99"}}
		if p := Conform(m, spec); len(p) > 0 {
			t.Fatal(p)
		}
	})

	t.Run("khai báo lệch nhưng thực tế không lệch", func(t *testing.T) {
		m := denGiaoThong()
		m.SpecSection = "7.1"
		m.Deviations = []Deviation{{Kind: Removed, Edge: Edge{"Đỏ", "Xanh", "Hết giờ"}, Feedback: "MF-99"}}
		if p := Conform(m, spec); len(p) != 1 || !strings.Contains(p[0], "không lệch spec") {
			t.Fatalf("muốn đúng 1 vấn đề 'không lệch spec', nhận %v", p)
		}
	})

	t.Run("biểu đồ mới không có trong spec", func(t *testing.T) {
		m := denGiaoThong()
		if p := Conform(m, spec); len(p) != 1 {
			t.Fatalf("chưa khai báo NewDiagram phải báo lỗi, nhận %v", p)
		}
		m.Deviations = []Deviation{{Kind: NewDiagram, Feedback: "MF-99"}}
		if p := Conform(m, spec); len(p) > 0 {
			t.Fatal(p)
		}
	})
}

func TestMermaid_DocLaiDuoc(t *testing.T) {
	// Biểu đồ sinh từ mã phải đọc lại được và cho đúng tập mũi tên ban đầu.
	m := denGiaoThong()
	edges, err := ParseStateDiagram(m.Mermaid())
	if err != nil {
		t.Fatal(err)
	}
	onlyA, onlyB := Diff(m.Edges(), edges)
	if len(onlyA)+len(onlyB) > 0 {
		t.Fatalf("Mermaid sinh ra không khớp: thiếu %v, thừa %v", onlyA, onlyB)
	}
}
