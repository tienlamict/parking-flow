// Lệnh demo chạy các kịch bản trình diễn với thiết bị và cổng thanh toán giả lập.
//
//	go run ./cmd/demo            # liệt kê kịch bản
//	go run ./cmd/demo dat-cho    # chạy một kịch bản
//	go run ./cmd/demo all        # chạy tất cả
package main

import (
	"fmt"
	"os"

	"parking-flow/internal/demo"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Cách dùng: go run ./cmd/demo <kịch bản>|all")
		fmt.Println()
		for _, k := range demo.DanhSach {
			fmt.Printf("  %-18s %s\n", k.Ten, k.MoTa)
		}
		return
	}
	var ds []demo.KichBan
	if os.Args[1] == "all" {
		ds = demo.DanhSach
	} else {
		k, ok := demo.Tim(os.Args[1])
		if !ok {
			fmt.Fprintf(os.Stderr, "không có kịch bản %q\n", os.Args[1])
			os.Exit(2)
		}
		ds = []demo.KichBan{k}
	}
	loi := 0
	for i, k := range ds {
		if i > 0 {
			fmt.Println()
		}
		if k.Chay(os.Stdout) != nil {
			loi++
		}
	}
	if loi > 0 {
		os.Exit(1)
	}
}
