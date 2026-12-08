// Package conformance kiểm tra mã nguồn có khớp với mô hình trong spec.md.
//
// Nếu nhóm sửa biểu đồ trong spec.md mà không sửa mã (hoặc ngược lại), các
// test ở đây sẽ thất bại và chỉ ra chính xác mũi tên nào lệch.
package conformance

import (
	"os"
	"slices"
	"sort"
	"strings"
	"testing"

	"parking-flow/internal/fsm"
	"parking-flow/internal/model"
)

const specPath = "../../spec.md"

func docSpec(t *testing.T) map[string][]fsm.Edge {
	t.Helper()
	raw, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatalf("không đọc được spec: %v", err)
	}
	spec, err := fsm.ParseSpec(string(raw))
	if err != nil {
		t.Fatalf("không phân tích được biểu đồ trong spec: %v", err)
	}
	return spec
}

// Mỗi biểu đồ trạng thái trong mã phải là một biểu đồ đúng (tất định, không có
// trạng thái không đạt tới được, không có trạng thái chết).
func TestBieuDoTrangThaiHopLe(t *testing.T) {
	for _, m := range model.StateMachines() {
		t.Run(m.Describe().Name, func(t *testing.T) {
			if err := m.Validate(); err != nil {
				t.Error(err)
			}
		})
	}
}

// Mỗi biểu đồ trạng thái trong mã phải khớp với spec §7, trừ những chỗ lệch đã
// khai báo kèm mã phản hồi trong docs/model-feedback.md.
func TestBieuDoTrangThaiKhopSpec(t *testing.T) {
	spec := docSpec(t)
	for _, m := range model.StateMachines() {
		d := m.Describe()
		t.Run(d.Name, func(t *testing.T) {
			for _, p := range fsm.Conform(m, spec) {
				t.Error(p)
			}
			for _, dv := range d.Deviations {
				if dv.Kind == fsm.NewDiagram {
					t.Logf("lệch spec có chủ đích [%s] %s: %s", dv.Feedback, dv.Kind, dv.Reason)
					continue
				}
				t.Logf("lệch spec có chủ đích [%s] %s %s", dv.Feedback, dv.Kind, dv.Edge)
			}
		})
	}
}

// Tài liệu biểu đồ sinh từ mã phải được sinh lại mỗi khi bảng chuyển trạng thái
// thay đổi, để tài liệu nộp kèm luôn khớp với mã.
func TestTaiLieuSinhTuMaConMoi(t *testing.T) {
	raw, err := os.ReadFile("../../" + model.GeneratedStateDoc)
	if err != nil {
		t.Fatalf("chưa có %s, chạy: go run ./cmd/modeltool mermaid", model.GeneratedStateDoc)
	}
	want := model.RenderStateDoc(model.StateMachines())
	if strings.ReplaceAll(string(raw), "\r\n", "\n") != want {
		t.Fatalf("%s đã cũ so với mã, chạy: go run ./cmd/modeltool mermaid", model.GeneratedStateDoc)
	}
}

// Mọi biểu đồ trạng thái trong spec phải có biểu đồ tương ứng trong mã.
func TestMoiBieuDoTrongSpecDeuDuocCaiDat(t *testing.T) {
	spec := docSpec(t)
	var trongMa []string
	for _, m := range model.StateMachines() {
		if s := m.Describe().SpecSection; s != "" {
			trongMa = append(trongMa, s)
		}
	}
	var trongSpec []string
	for s := range spec {
		trongSpec = append(trongSpec, s)
	}
	sort.Strings(trongSpec)
	for _, s := range trongSpec {
		if !slices.Contains(trongMa, s) {
			t.Errorf("spec mục %s có biểu đồ trạng thái nhưng mã chưa cài đặt", s)
		}
	}
	if len(trongSpec) == 0 {
		t.Fatal("không tìm thấy biểu đồ trạng thái nào trong spec")
	}
}
