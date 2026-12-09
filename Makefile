.PHONY: test race check docs demo vet

# Chạy toàn bộ test (unit, đối chiếu spec, truy vết, kiến trúc, nghiệm thu, demo)
test:
	go test ./...

# Chạy test với bộ phát hiện tranh chấp dữ liệu (cần cho NT1; cần cgo)
race:
	go test -race ./...

# Đối chiếu mã với mô hình: biểu đồ trạng thái, truy vết yêu cầu, kiến trúc BCE
check:
	go run ./cmd/modeltool check

# Sinh lại tài liệu từ mã: docs/generated/*, docs/traceability.md
docs:
	go run ./cmd/modeltool sinh

# Chạy mọi kịch bản demo
demo:
	go run ./cmd/demo all

vet:
	go vet ./...
