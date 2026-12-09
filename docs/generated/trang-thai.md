# Biểu đồ trạng thái sinh từ mã nguồn

> Tệp sinh tự động bằng `go run ./cmd/modeltool mermaid`. Không sửa tay.
> Biểu đồ dưới đây vẽ lại từ bảng chuyển trạng thái trong `internal/entity/*/trangthai.go`.
> Chỗ khác với `spec.md` được liệt kê dưới mỗi biểu đồ và giải thích trong `docs/model-feedback.md`.

## DatCho

Đối chiếu với: `spec.md` §7.1

```mermaid
stateDiagram-v2
    state "Chờ đặt cọc" as ChoDatCoc
    state "Đã xác nhận" as DaXacNhan
    state "Hết hạn" as HetHan
    state "Đã nhận chỗ" as DaNhanCho
    state "Đã hủy" as DaHuy
    state "Không đến" as KhongDen

    [*] --> ChoDatCoc
    ChoDatCoc --> DaXacNhan : Đặt cọc thành công
    ChoDatCoc --> HetHan : Quá 10 phút chưa cọc
    DaXacNhan --> DaNhanCho : Xe đúng biển số vào bãi
    DaXacNhan --> DaHuy : Khách hủy
    DaXacNhan --> DaHuy : Bãi không còn chỗ
    DaXacNhan --> KhongDen : Quá giờ hẹn 30 phút
    DaNhanCho --> [*]
    HetHan --> [*]
    DaHuy --> [*]
    KhongDen --> [*]
```

| Phản hồi | Loại | Mũi tên | Lý do |
|---|---|---|---|
| MF-05 | Bỏ | `Đã xác nhận --> Đã hủy : Khách hủy hoặc bãi không còn chỗ` | Một mũi tên gộp hai sự kiện có cách hoàn tiền khác nhau |
| MF-05 | Thêm | `Đã xác nhận --> Đã hủy : Khách hủy` | Khách hủy: hoàn cọc theo QT5 |
| MF-05 | Thêm | `Đã xác nhận --> Đã hủy : Bãi không còn chỗ` | Bãi hết chỗ khi xe đến (UC08 3b): luôn hoàn toàn bộ cọc |

## VeThang

Đối chiếu với: `spec.md` §7.2

```mermaid
stateDiagram-v2
    state "Chờ thanh toán" as ChoThanhToan
    state "Hiệu lực" as HieuLuc
    state "Đã hủy" as DaHuy
    state "Hết hạn" as HetHan
    state "Bị khóa" as BiKhoa

    [*] --> ChoThanhToan
    ChoThanhToan --> HieuLuc : Thanh toán thành công
    ChoThanhToan --> DaHuy : Quá hạn thanh toán
    HieuLuc --> HieuLuc : Gia hạn sớm
    HieuLuc --> HetHan : Đến ngày hết hạn
    HetHan --> HieuLuc : Gia hạn
    HieuLuc --> BiKhoa : Quản lý khóa
    BiKhoa --> HieuLuc : Mở khóa, vé còn hạn
    BiKhoa --> HetHan : Đến ngày hết hạn
    DaHuy --> [*]
```

| Phản hồi | Loại | Mũi tên | Lý do |
|---|---|---|---|
| MF-12 | Bỏ | `Chờ thanh toán --> [*] : Quá hạn thanh toán` | Vé quá hạn thanh toán không bị xóa mà giữ lại để tra cứu và kiểm toán |
| MF-12 | Thêm | `Chờ thanh toán --> Đã hủy : Quá hạn thanh toán` | Thay mũi tên tới [*] bằng trạng thái Đã hủy |
| MF-12 | Thêm | `Đã hủy --> [*]` | Đã hủy là trạng thái kết thúc |

## LuotGui

Đối chiếu với: `spec.md` §7.3

```mermaid
stateDiagram-v2
    state "Đang gửi" as DangGui
    state "Chờ thanh toán" as ChoThanhToan
    state "Đã thanh toán" as DaThanhToan
    state "Hoàn tất" as HoanTat
    state "Sự cố" as SuCo

    [*] --> DangGui
    DangGui --> ChoThanhToan : Tính phí, còn tiền phải trả
    DangGui --> DaThanhToan : Tính phí, không còn tiền phải trả
    ChoThanhToan --> DaThanhToan : Thanh toán thành công
    DaThanhToan --> ChoThanhToan : Quá 15 phút, có phí phát sinh
    DaThanhToan --> HoanTat : Camera xác nhận xe đã qua cổng
    DangGui --> SuCo : Mất vé hoặc không khớp biển số
    ChoThanhToan --> SuCo : Mất vé hoặc không khớp biển số
    DaThanhToan --> SuCo : Mất vé hoặc không khớp biển số
    SuCo --> ChoThanhToan : Đã xác minh, còn tiền phải trả
    DaThanhToan --> SuCo : Barrier không mở
    SuCo --> DaThanhToan : Đã xử lý, không còn tiền phải trả
    HoanTat --> [*]
```

| Phản hồi | Loại | Mũi tên | Lý do |
|---|---|---|---|
| MF-01 | Thêm | `Chờ thanh toán --> Sự cố : Mất vé hoặc không khớp biển số` | Tài xế xem phí trước qua ứng dụng nên lượt gửi đã ở Chờ thanh toán khi quét vé tại cổng |
| MF-01 | Thêm | `Đã thanh toán --> Sự cố : Mất vé hoặc không khớp biển số` | Tài xế trả trước qua ứng dụng (UC09 4a) nên lượt gửi đã ở Đã thanh toán khi quét vé tại cổng |

## ODo

Đối chiếu với: `spec.md` §7.4

```mermaid
stateDiagram-v2
    state "Trống" as Trong
    state "Đã gán" as DaGan
    state "Có xe" as CoXe
    state "Bảo trì" as BaoTri

    [*] --> Trong
    Trong --> DaGan : Xe qua cổng được gán ô
    DaGan --> CoXe : Cảm biến báo có xe
    DaGan --> Trong : Xe đỗ ở ô khác
    DaGan --> Trong : Quá thời gian chờ xe vào ô
    Trong --> CoXe : Xe khác đỗ sai ô
    CoXe --> Trong : Cảm biến báo trống
    Trong --> BaoTri : Quản lý đặt bảo trì
    BaoTri --> Trong : Kết thúc bảo trì
```

| Phản hồi | Loại | Mũi tên | Lý do |
|---|---|---|---|
| MF-03 | Thêm | `Đã gán --> Trống : Quá thời gian chờ xe vào ô` | Nếu cảm biến không bao giờ báo có xe, ô bị kẹt ở Đã gán và mất chỗ vĩnh viễn |

## ThanhToan

Đối chiếu với: spec chưa có biểu đồ (đề xuất mới)

```mermaid
stateDiagram-v2
    state "Chờ xử lý" as ChoXuLy
    state "Thành công" as ThanhCong
    state "Thất bại" as ThatBai
    state "Chờ đối soát" as ChoDoiSoat

    [*] --> ChoXuLy
    ChoXuLy --> ThanhCong : Cổng thanh toán báo thành công
    ChoXuLy --> ThanhCong : Nhân viên xác nhận tiền mặt
    ChoXuLy --> ThatBai : Cổng thanh toán báo thất bại
    ChoXuLy --> ChoDoiSoat : Không nhận được phản hồi
    ChoDoiSoat --> ThanhCong : Truy vấn lại: thành công
    ChoDoiSoat --> ThatBai : Truy vấn lại: thất bại
    ThanhCong --> [*]
    ThatBai --> [*]
```

| Phản hồi | Loại | Mũi tên | Lý do |
|---|---|---|---|
| MF-11 | Biểu đồ mới |  | Spec có trạng thái "Thành công" cho ThanhToan nhưng chưa có biểu đồ; UC10 4b cần trạng thái chờ đối soát |

## YeuCauHoanTien

Đối chiếu với: spec chưa có biểu đồ (đề xuất mới)

```mermaid
stateDiagram-v2
    state "Chờ hoàn" as ChoHoan
    state "Đã hoàn" as DaHoan

    [*] --> ChoHoan
    ChoHoan --> DaHoan : Cổng thanh toán hoàn tiền thành công
    ChoHoan --> ChoHoan : Hoàn tiền thất bại, chờ thử lại
    DaHoan --> [*]
```

| Phản hồi | Loại | Mũi tên | Lý do |
|---|---|---|---|
| MF-10 | Biểu đồ mới |  | Spec không có lớp cho yêu cầu hoàn tiền, nhưng UC02 yêu cầu lưu lại để xử lý lại khi hoàn tiền thất bại |

## SuCo

Đối chiếu với: spec chưa có biểu đồ (đề xuất mới)

```mermaid
stateDiagram-v2
    state "Chờ xử lý" as ChoXuLy
    state "Đã xử lý" as DaXuLy
    state "Chuyển quản lý" as ChuyenQuanLy

    [*] --> ChoXuLy
    ChoXuLy --> DaXuLy : Nhân viên xử lý xong
    ChoXuLy --> ChuyenQuanLy : Không xác minh được chủ xe
    ChuyenQuanLy --> DaXuLy : Quản lý xử lý xong
    DaXuLy --> [*]
```

| Phản hồi | Loại | Mũi tên | Lý do |
|---|---|---|---|
| MF-02 | Biểu đồ mới |  | UC12 3a chuyển sự cố cho quản lý, nhưng spec chưa có trạng thái cho việc này |

