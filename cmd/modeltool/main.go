// Lệnh modeltool giữ mô hình và mã nguồn nhất quán.
//
//	go run ./cmd/modeltool check     # đối chiếu mã với spec.md: biểu đồ trạng thái, truy vết, kiến trúc
//	go run ./cmd/modeltool sinh      # sinh lại mọi tài liệu dưới đây
//	go run ./cmd/modeltool mermaid   # docs/generated/trang-thai.md: biểu đồ trạng thái vẽ từ mã
//	go run ./cmd/modeltool truyvet   # docs/traceability.md: yêu cầu → mã và test
//	go run ./cmd/modeltool goi       # docs/generated/goi.md: biểu đồ gói vẽ từ import
//
// Chạy từ thư mục gốc dự án.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"parking-flow/internal/fsm"
	"parking-flow/internal/kientruc"
	"parking-flow/internal/model"
	"parking-flow/internal/truyvet"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	specPath := fs.String("spec", "spec.md", "đường dẫn tới spec.md")
	_ = fs.Parse(os.Args[2:])

	var err error
	switch cmd {
	case "check":
		err = check(*specPath)
	case "sinh":
		err = firstErr(writeMermaid, func() error { return writeTruyVet(*specPath) }, writeGoi)
	case "mermaid":
		err = writeMermaid()
	case "truyvet":
		err = writeTruyVet(*specPath)
	case "goi":
		err = writeGoi()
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
	fmt.Fprintln(os.Stderr, "cách dùng: modeltool check|sinh|mermaid|truyvet|goi [-spec spec.md]")
}

func firstErr(fs ...func() error) error {
	for _, f := range fs {
		if err := f(); err != nil {
			return err
		}
	}
	return nil
}

func check(specPath string) error {
	raw, err := os.ReadFile(specPath)
	if err != nil {
		return err
	}
	failed := 0

	fmt.Println("Biểu đồ trạng thái")
	spec, err := fsm.ParseSpec(string(raw))
	if err != nil {
		return err
	}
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
			fmt.Printf("  OK    %-14s %-20s %d chỗ lệch đã khai báo\n", d.Name, section, len(d.Deviations))
			continue
		}
		failed++
		fmt.Printf("  LỖI   %-14s %s\n", d.Name, section)
		inLoi(problems)
	}

	fmt.Println("Truy vết yêu cầu")
	ds := truyvet.DocSpec(string(raw))
	vt, err := truyvet.QuetMa(".")
	if err != nil {
		return err
	}
	if loi := truyvet.KiemTra(ds, vt); len(loi) > 0 {
		failed++
		fmt.Printf("  LỖI   %d vấn đề\n", len(loi))
		inLoi(loi)
	} else {
		fmt.Printf("  OK    %d yêu cầu đều có mã, test hoặc được khai báo ngoài phạm vi\n", len(ds))
	}

	fmt.Println("Kiến trúc BCE")
	goi, err := kientruc.DocGoi(".")
	if err != nil {
		return err
	}
	if loi := kientruc.KiemTra(goi); len(loi) > 0 {
		failed++
		fmt.Printf("  LỖI   %d phụ thuộc sai\n", len(loi))
		inLoi(loi)
	} else {
		fmt.Printf("  OK    %d gói đều tuân theo quy tắc phụ thuộc\n", len(goi))
	}

	if failed > 0 {
		return fmt.Errorf("%d nhóm kiểm tra thất bại", failed)
	}
	return nil
}

func inLoi(ds []string) {
	for _, p := range ds {
		fmt.Printf("        - %s\n", p)
	}
}

func writeMermaid() error {
	return write(model.GeneratedStateDoc, model.RenderStateDoc(model.StateMachines()))
}

func writeTruyVet(specPath string) error {
	raw, err := os.ReadFile(specPath)
	if err != nil {
		return err
	}
	vt, err := truyvet.QuetMa(".")
	if err != nil {
		return err
	}
	return write(truyvet.TaiLieu, truyvet.Render(truyvet.DocSpec(string(raw)), vt))
}

func writeGoi() error {
	goi, err := kientruc.DocGoi(".")
	if err != nil {
		return err
	}
	return write(kientruc.TaiLieu, kientruc.Render(goi))
}

func write(out, content string) error {
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(out, []byte(content), 0o644); err != nil {
		return err
	}
	fmt.Println("đã ghi", out)
	return nil
}
