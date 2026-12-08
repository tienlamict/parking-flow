// Lệnh modeltool hỗ trợ giữ mô hình và mã nguồn nhất quán.
//
//	go run ./cmd/modeltool check     # đối chiếu biểu đồ trạng thái trong mã với spec.md
//	go run ./cmd/modeltool mermaid   # sinh lại docs/generated/trang-thai.md từ mã
//
// Chạy từ thư mục gốc dự án.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"parking-flow/internal/fsm"
	"parking-flow/internal/model"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	specPath := fs.String("spec", "spec.md", "đường dẫn tới spec.md")
	out := fs.String("out", model.GeneratedStateDoc, "tệp kết quả của lệnh mermaid")
	_ = fs.Parse(os.Args[2:])

	var err error
	switch cmd {
	case "check":
		err = check(*specPath)
	case "mermaid":
		err = writeMermaid(*out)
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "lỗi:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "cách dùng: modeltool check|mermaid [-spec spec.md] [-out tệp]")
}

func check(specPath string) error {
	raw, err := os.ReadFile(specPath)
	if err != nil {
		return err
	}
	spec, err := fsm.ParseSpec(string(raw))
	if err != nil {
		return err
	}

	failed := 0
	for _, m := range model.StateMachines() {
		d := m.Describe()
		problems := fsm.Conform(m, spec)
		if err := m.Validate(); err != nil {
			problems = append(problems, err.Error())
		}

		section := "§" + d.SpecSection
		if d.SpecSection == "" {
			section = "(chưa có trong spec)"
		}
		if len(problems) == 0 {
			fmt.Printf("OK    %-10s %-20s %d chỗ lệch đã khai báo\n", d.Name, section, len(d.Deviations))
			continue
		}
		failed++
		fmt.Printf("LỖI   %-10s %s\n", d.Name, section)
		for _, p := range problems {
			fmt.Printf("      - %s\n", p)
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d biểu đồ không khớp spec", failed)
	}
	return nil
}

func writeMermaid(out string) error {
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(out, []byte(model.RenderStateDoc(model.StateMachines())), 0o644); err != nil {
		return err
	}
	fmt.Println("đã ghi", out)
	return nil
}
