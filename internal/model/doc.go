package model

import (
	"fmt"
	"strings"

	"parking-flow/internal/fsm"
)

// GeneratedStateDoc là đường dẫn (tính từ gốc dự án) của tài liệu biểu đồ
// trạng thái sinh từ mã.
const GeneratedStateDoc = "docs/generated/trang-thai.md"

// RenderStateDoc sinh tài liệu markdown chứa biểu đồ trạng thái vẽ lại từ mã và
// bảng các chỗ lệch spec. Kết quả không chứa thời điểm sinh, để chạy lại khi mã
// không đổi thì tệp cũng không đổi.
func RenderStateDoc(models []fsm.Model) string {
	var b strings.Builder
	b.WriteString("# Biểu đồ trạng thái sinh từ mã nguồn\n\n")
	b.WriteString("> Tệp sinh tự động bằng `go run ./cmd/modeltool mermaid`. Không sửa tay.\n")
	b.WriteString("> Biểu đồ dưới đây vẽ lại từ bảng chuyển trạng thái trong `internal/entity/*/trangthai.go`.\n")
	b.WriteString("> Chỗ khác với `spec.md` được liệt kê dưới mỗi biểu đồ và giải thích trong `docs/model-feedback.md`.\n\n")

	for _, m := range models {
		d := m.Describe()
		fmt.Fprintf(&b, "## %s\n\n", d.Name)
		if d.SpecSection != "" {
			fmt.Fprintf(&b, "Đối chiếu với: `spec.md` §%s\n\n", d.SpecSection)
		} else {
			b.WriteString("Đối chiếu với: spec chưa có biểu đồ (đề xuất mới)\n\n")
		}
		b.WriteString("```mermaid\n")
		b.WriteString(m.Mermaid())
		b.WriteString("```\n\n")

		if len(d.Deviations) == 0 {
			b.WriteString("Khớp hoàn toàn với spec.\n\n")
			continue
		}
		b.WriteString("| Phản hồi | Loại | Mũi tên | Lý do |\n|---|---|---|---|\n")
		for _, dv := range d.Deviations {
			edge := ""
			if dv.Kind != fsm.NewDiagram {
				edge = "`" + dv.Edge.String() + "`"
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", dv.Feedback, dv.Kind, edge, dv.Reason)
		}
		b.WriteString("\n")
	}
	return b.String()
}
