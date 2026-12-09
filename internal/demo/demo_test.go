package demo

import (
	"bytes"
	"strings"
	"testing"
)

// Mọi kịch bản demo chạy đúng như kịch bản mong đợi, để buổi trình bày không
// gặp bất ngờ.
func TestKichBanDemo(t *testing.T) {
	for _, k := range DanhSach {
		t.Run(k.Ten, func(t *testing.T) {
			var out bytes.Buffer
			if err := k.Chay(&out); err != nil {
				t.Fatalf("%v\n%s", err, out.String())
			}
			if !strings.Contains(out.String(), "↳") {
				t.Fatal("kịch bản không in lần chuyển trạng thái nào")
			}
		})
	}
}
