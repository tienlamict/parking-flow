# Biểu đồ gói sinh từ mã nguồn

> Tệp sinh tự động bằng `go run ./cmd/modeltool goi`. Không sửa tay.
> Mũi tên A → B nghĩa là gói A import gói B (không kể test). `test/conformance` thất bại nếu
> một phụ thuộc vi phạm bảng quy tắc dưới đây hoặc tệp này cũ so với mã.

## Toàn hệ thống

Các gói `entity/*` được gộp thành một nút. Màu: Boundary cam, Control xanh dương, Entity xanh lá.

```mermaid
flowchart TD
    boundary["boundary"]
    boundary_sim["boundary/sim"]
    cmd_demo["cmd/demo"]
    cmd_modeltool["cmd/modeltool"]
    control["control"]
    demo["demo"]
    dulieumau["dulieumau"]
    entity["entity"]
    fsm["fsm"]
    kientruc["kientruc"]
    model["model"]
    repository["repository"]
    truyvet["truyvet"]
    boundary --> entity
    boundary_sim --> boundary
    boundary_sim --> entity
    cmd_demo --> demo
    cmd_modeltool --> fsm
    cmd_modeltool --> kientruc
    cmd_modeltool --> model
    cmd_modeltool --> truyvet
    control --> boundary
    control --> entity
    control --> repository
    demo --> boundary
    demo --> boundary_sim
    demo --> control
    demo --> dulieumau
    demo --> entity
    demo --> repository
    dulieumau --> entity
    entity --> fsm
    model --> entity
    model --> fsm
    repository --> entity
    classDef boundary fill:#fde7c8,stroke:#c77700
    classDef control fill:#d6e6fb,stroke:#2f6db5
    classDef entity fill:#d8f0d8,stroke:#2e7d32
    class boundary boundary
    class boundary_sim boundary
    class control control
    class entity entity
```

## Bên trong Entity

Mỗi lớp ở spec §6.1 là một gói (TK-02). Phụ thuộc giữa các gói thực thể phản ánh quan hệ giữa các lớp.

```mermaid
flowchart LR
    baido["baido"]
    banggia["banggia"]
    chung["chung"]
    datcho["datcho"]
    luotgui["luotgui"]
    nguoidung["nguoidung"]
    odo["odo"]
    phuongtien["phuongtien"]
    suco["suco"]
    thanhtoan["thanhtoan"]
    thietbi["thietbi"]
    vethang["vethang"]
    baido --> chung
    baido --> odo
    banggia --> chung
    datcho --> banggia
    datcho --> chung
    luotgui --> banggia
    luotgui --> chung
    luotgui --> odo
    phuongtien --> chung
    suco --> chung
    thanhtoan --> chung
    vethang --> chung
```

## Quy tắc phụ thuộc

| Gói | Được import (ngoài thư viện chuẩn) | Lý do |
|---|---|---|
| `internal/fsm` | chỉ thư viện chuẩn | Máy trạng thái tổng quát, không biết gì về bãi xe (TK-05) |
| `internal/entity/*` | `internal/fsm`, `internal/entity/*` | Entity không phụ thuộc Boundary, Control hay lưu trữ (TK-01) |
| `internal/boundary` | `internal/entity/*` | Interface tới tác nhân ngoài, chỉ dùng kiểu dữ liệu của Entity |
| `internal/boundary/sim` | `internal/boundary`, `internal/entity/*` | Bản giả lập hiện thực interface Boundary (TK-10) |
| `internal/repository` | `internal/entity/*` | Lưu trữ Entity, không chứa quy tắc nghiệp vụ |
| `internal/control` | `internal/boundary`, `internal/entity/*`, `internal/repository`, `internal/fsm` | Control điều phối Entity qua interface Boundary; không biết bản giả lập |
| `internal/model` | `internal/fsm`, `internal/entity/*` | Danh sách biểu đồ trạng thái để đối chiếu với spec |
| `internal/dulieumau` | `internal/entity/*` | Dữ liệu mẫu chỉ là Entity |
| `internal/truyvet` | chỉ thư viện chuẩn | Công cụ truy vết đọc mã nguồn dưới dạng văn bản |
| `internal/kientruc` | chỉ thư viện chuẩn | Công cụ kiểm tra kiến trúc đọc mã nguồn dưới dạng văn bản |
| `internal/demo` | `*` | Kịch bản demo ghép toàn bộ hệ thống với thiết bị giả lập |
| `cmd/*` | `*` | Chương trình chạy |
