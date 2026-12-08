.PHONY: test race check diagrams vet

# Chạy toàn bộ test (unit, đối chiếu spec, nghiệm thu)
test:
	go test ./...

# Chạy test với bộ phát hiện tranh chấp dữ liệu (cần cho NT1)
race:
	go test -race ./...

# Đối chiếu biểu đồ trạng thái trong mã với spec.md
check:
	go run ./cmd/modeltool check

# Sinh lại biểu đồ trạng thái từ mã vào docs/generated/
diagrams:
	go run ./cmd/modeltool mermaid

vet:
	go vet ./...
