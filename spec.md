# Đặc tả hệ thống quản lý bãi đỗ xe thông minh

| | |
|---|---|
| **Môn học** | Mô hình hóa và phân tích phần mềm |
| **Nhóm thực hiện** | *(điền tên nhóm và thành viên)* |
| **Phiên bản** | 0.1 (bản nháp) |
| **Ngày** | 08/12/2026 |

> Các con số trong tài liệu (thời gian giữ chỗ, hạn hủy, thời gian phản hồi...) là giả định ban đầu. Nhóm cần đối chiếu với khảo sát thực tế trước khi chốt.

## Mục lục

1. [Giới thiệu](#1-giới-thiệu)
2. [Tổng quan hệ thống](#2-tổng-quan-hệ-thống)
3. [Quy tắc nghiệp vụ](#3-quy-tắc-nghiệp-vụ)
4. [Use case](#4-use-case)
5. [Đặc tả use case cốt lõi](#5-đặc-tả-use-case-cốt-lõi)
6. [Mô hình lớp](#6-mô-hình-lớp)
7. [Mô hình trạng thái](#7-mô-hình-trạng-thái)
8. [Biểu đồ tuần tự](#8-biểu-đồ-tuần-tự)
9. [Yêu cầu phi chức năng](#9-yêu-cầu-phi-chức-năng)
10. [Tiêu chí nghiệm thu](#10-tiêu-chí-nghiệm-thu)
11. [Vấn đề cần chốt](#11-vấn-đề-cần-chốt)

## 1. Giới thiệu

### 1.1. Mục tiêu

Hệ thống tự động hóa việc gửi xe: nhận diện xe vào và ra, hướng dẫn chỗ đỗ, tính phí, thanh toán, đặt chỗ trước, quản lý vé tháng và báo cáo cho người quản lý bãi.

### 1.2. Phạm vi

**Trong phạm vi**

- Một bãi xe, phục vụ ô tô và xe máy
- Vé lượt và vé tháng cho cả hai loại xe
- Đặt chỗ trước cho ô tô
- Thanh toán trực tuyến và tiền mặt
- Xử lý sự cố tại cổng, báo cáo và cấu hình

**Ngoài phạm vi**

- Thuật toán nhận diện biển số (hệ thống chỉ nhận kết quả từ camera)
- Thiết kế mạch và lắp đặt thiết bị; khi demo, thiết bị được giả lập
- Quản lý chuỗi nhiều bãi xe
- Dẫn đường trong bãi bằng bản đồ

### 1.3. Thuật ngữ

| Thuật ngữ | Ý nghĩa |
|---|---|
| Lượt gửi | Một lần xe vào bãi cho đến khi ra khỏi bãi |
| Đặt chỗ | Yêu cầu giữ chỗ cho một ô tô trong một khung giờ |
| Vé tháng | Quyền gửi xe không giới hạn số lượt trong 30 ngày |
| Khách vãng lai | Khách không có đặt chỗ và không có vé tháng còn hiệu lực |
| Vé QR | Vé phát cho khách vãng lai tại cổng vào, dùng để đối chiếu khi ra |
| Nhóm ô | Cách chia ô đỗ ô tô: vãng lai, đặt trước, vé tháng |

### 1.4. Giả định

- Mỗi cổng có một camera và một barrier. Máy in vé QR và đầu quét vé là một phần của thiết bị cổng, không tách thành tác nhân riêng.
- Mỗi ô đỗ ô tô có một cảm biến. Cảm biến chỉ biết ô có xe hay không, không biết đó là xe nào.
- Khu xe máy không chia ô. Hệ thống quản lý theo sức chứa của khu vực.
- Tài xế cần tài khoản để đặt chỗ hoặc mua vé tháng trực tuyến. Khách vãng lai không cần tài khoản.

## 2. Tổng quan hệ thống

### 2.1. Sơ đồ ngữ cảnh

```mermaid
flowchart TB
    TX["Tài xế"]
    NV["Nhân viên"]
    QL["Quản lý"]

    subgraph HT["Hệ thống quản lý bãi đỗ xe thông minh"]
        RV["Kiểm soát ra vào"]
        DC["Đặt chỗ và vé tháng"]
        TT["Thanh toán"]
        OD["Quản lý ô đỗ"]
        SC["Xử lý sự cố"]
        BC["Báo cáo và cấu hình"]
        DB[("Cơ sở dữ liệu dùng chung")]
    end

    CAM["Camera"]
    CB["Cảm biến"]
    BR["Barrier"]
    CTT["Cổng thanh toán"]

    TX <--> HT
    NV <--> HT
    QL <--> HT
    CAM -->|"Biển số"| HT
    CB -->|"Ô có xe hoặc trống"| HT
    HT -->|"Lệnh mở"| BR
    HT <-->|"Giao dịch"| CTT
```

### 2.2. Tác nhân

| Tác nhân | Loại | Vai trò |
|---|---|---|
| Tài xế | Người | Gửi xe, đặt chỗ, mua vé tháng, thanh toán |
| Nhân viên | Người | Trực cổng, thu tiền mặt, xử lý sự cố |
| Quản lý | Người | Cấu hình bãi và giá, khóa vé, xem báo cáo |
| Camera | Thiết bị | Gửi biển số, xác nhận xe đã qua cổng |
| Cảm biến | Thiết bị | Báo ô đỗ có xe hoặc trống |
| Barrier | Thiết bị | Nhận lệnh mở |
| Cổng thanh toán | Hệ thống ngoài | Xử lý giao dịch và hoàn tiền |
| Bộ định thời | Thời gian | Kích hoạt các xử lý quá hạn |

### 2.3. Phân hệ

| Phân hệ | Trách nhiệm | Use case |
|---|---|---|
| Đặt chỗ và vé tháng | Giữ chỗ, hủy, xử lý quá hạn, vòng đời vé tháng | UC01–UC07 |
| Kiểm soát ra vào | Nhận diện xe, tạo và kết thúc lượt gửi, mở barrier | UC08, UC09 |
| Thanh toán | Thu tiền, hoàn tiền, đối chiếu giao dịch | UC10 |
| Quản lý ô đỗ | Trạng thái ô, số chỗ trống, khu vực | UC11, UC13 |
| Xử lý sự cố | Nhập biển số thủ công, mất vé, lỗi thiết bị | UC12 |
| Báo cáo và cấu hình | Bảng giá, chính sách, doanh thu | UC14, UC15 |

## 3. Quy tắc nghiệp vụ

### 3.1. Đặt chỗ

| Mã | Quy tắc |
|---|---|
| QT1 | Chỉ áp dụng cho ô tô, đặt trước từ 1 giờ đến 7 ngày. |
| QT2 | Bãi dành riêng một số ô cho khách đặt trước. Khách vãng lai không dùng các ô này. |
| QT3 | Khách đặt theo khu vực và khung giờ. Ô cụ thể được gán khi xe vào bãi. |
| QT4 | Một biển số không được có hai đặt chỗ trùng giờ. |
| QT5 | Hủy trước giờ hẹn ít nhất 1 giờ được hoàn cọc. Hủy muộn hơn hoặc không đến thì mất cọc. |
| QT6 | Tiền cọc được trừ vào phí gửi khi xe ra. Nếu cọc lớn hơn phí thực tế, phần dư được hoàn lại. |

### 3.2. Vé tháng

| Mã | Quy tắc |
|---|---|
| QT7 | Mỗi vé gắn với một biển số và có hiệu lực 30 ngày. Mỗi biển số có tối đa một vé còn hiệu lực. |
| QT8 | Vé không giữ ô cố định, nhưng số vé bán ra không vượt quá số chỗ dành cho vé tháng của từng loại xe. |
| QT9 | Gia hạn sớm thì cộng tiếp từ ngày hết hạn cũ. Gia hạn muộn thì tính từ ngày thanh toán. |
| QT10 | Nếu vé hết hạn khi xe còn trong bãi, phần thời gian sau đó tính theo giá vé lượt. |

### 3.3. Ra vào, tính phí và sự cố

| Mã | Quy tắc |
|---|---|
| QT11 | Khi xe vào, hệ thống xét hình thức gửi theo thứ tự: đặt chỗ, vé tháng, vãng lai. |
| QT12 | Chỗ đã đặt được giữ đến 30 phút sau giờ hẹn. Xe đến sớm hơn giờ hẹn chỉ được vào khi nhóm ô đặt trước còn trống. |
| QT13 | Ô tô tính phí theo giờ, làm tròn lên. Xe máy tính theo lượt, phân biệt ban ngày và qua đêm. |
| QT14 | Lượt gửi áp dụng bảng giá có hiệu lực tại thời điểm xe vào. |
| QT15 | Sau khi thanh toán, xe có 15 phút để ra khỏi bãi. Quá thời gian này, hệ thống tính thêm phần phát sinh. |
| QT16 | Khách mất vé QR phải xuất trình giấy tờ xe để đối chiếu và trả phụ thu theo cấu hình. |
| QT17 | Mỗi lần mở barrier thủ công phải lưu người thực hiện, thời điểm và lý do. |

**Lý do có QT2:** hệ thống không biết trước khi nào khách vãng lai rời bãi. Nếu dùng chung ô, hệ thống không thể bảo đảm có chỗ cho người đã đặt.

## 4. Use case

### 4.1. Danh sách

| Mã | Use case | Tác nhân chính | Tác nhân phụ | Ưu tiên |
|---|---|---|---|---|
| UC01 | Đặt chỗ trước | Tài xế | Cổng thanh toán | Cao |
| UC02 | Hủy đặt chỗ | Tài xế | Cổng thanh toán | Trung bình |
| UC03 | Xử lý đặt chỗ quá hạn | Bộ định thời | | Cao |
| UC04 | Đăng ký vé tháng | Tài xế, nhân viên | Cổng thanh toán | Cao |
| UC05 | Gia hạn vé tháng | Tài xế, nhân viên | Cổng thanh toán | Trung bình |
| UC06 | Đổi biển số trên vé tháng | Nhân viên | | Thấp |
| UC07 | Khóa/mở khóa vé tháng | Quản lý | | Thấp |
| UC08 | Xe vào bãi | Tài xế | Camera, barrier, cảm biến | Cao |
| UC09 | Xe ra bãi | Tài xế | Camera, barrier, cảm biến | Cao |
| UC10 | Thanh toán | Tài xế | Nhân viên, cổng thanh toán | Cao |
| UC11 | Xem chỗ trống | Tài xế | | Trung bình |
| UC12 | Xử lý sự cố tại cổng | Nhân viên | Barrier | Cao |
| UC13 | Quản lý khu vực và ô đỗ | Quản lý | | Trung bình |
| UC14 | Cấu hình bảng giá và chính sách | Quản lý | | Trung bình |
| UC15 | Xem báo cáo | Quản lý | | Trung bình |

Đăng nhập và đăng ký phương tiện là chức năng hỗ trợ, được thể hiện qua tiền điều kiện.

### 4.2. Quan hệ giữa các use case

- UC01, UC04, UC05 `<<include>>` UC10
- UC10 `<<extend>>` UC09, với điều kiện số tiền phải trả lớn hơn 0
- UC12 `<<extend>>` UC08 và UC09, với điều kiện có sự cố nhận diện, vé hoặc thiết bị

### 4.3. Mô tả ngắn các use case còn lại

| Mã | Mô tả | Ngoại lệ chính |
|---|---|---|
| UC02 | Tài xế hủy đặt chỗ "Đã xác nhận". Hệ thống tính tiền hoàn theo QT5 và trả lại chỗ. | Hoàn tiền thất bại: lưu yêu cầu để xử lý lại |
| UC03 | Bộ định thời chuyển đặt chỗ chưa cọc sau 10 phút sang "Hết hạn" và đặt chỗ quá giờ hẹn 30 phút sang "Không đến", rồi trả lại chỗ. | Tiền về sau khi hết hạn: tự động hoàn |
| UC04 | Chọn xe, hệ thống kiểm tra QT7 và QT8, thu tiền rồi kích hoạt vé. | Hết chỗ vé tháng; biển số đã có vé |
| UC05 | Chọn vé, hệ thống tính ngày hết hạn mới theo QT9 và thu tiền. | Vé đang bị khóa; vé đã hết hạn và không còn chỗ theo QT8 |
| UC06 | Nhân viên kiểm tra giấy tờ, đổi biển số và lưu lịch sử thay đổi. | Biển số mới đã có vé; xe cũ đang trong bãi |
| UC07 | Quản lý khóa hoặc mở khóa vé, bắt buộc nhập lý do. | Xe đang trong bãi: chỉ áp dụng từ lượt sau |
| UC11 | Hiển thị số chỗ trống theo khu vực và loại xe. | Mất tín hiệu cảm biến: hiển thị thời điểm cập nhật cuối |
| UC13 | Thêm, sửa khu vực và ô, phân nhóm ô, đặt ô vào chế độ bảo trì. | Không thể bảo trì ô đang có xe |
| UC14 | Tạo bảng giá mới với ngày hiệu lực, sửa chính sách đặt chỗ và phụ thu. | Hai bảng giá trùng thời gian hiệu lực |
| UC15 | Xem doanh thu, lượt gửi, tỷ lệ lấp đầy, sự cố theo khoảng thời gian. | Không có dữ liệu trong khoảng đã chọn |

## 5. Đặc tả use case cốt lõi

### 5.1. UC01: Đặt chỗ trước

| | |
|---|---|
| **Tiền điều kiện** | Tài xế đã đăng nhập và có ít nhất một ô tô đã đăng ký. |
| **Hậu điều kiện** | Đặt chỗ ở trạng thái "Đã xác nhận". Số chỗ khả dụng của khung giờ giảm 1. |
| **Quy tắc liên quan** | QT1, QT2, QT3, QT4 |

**Luồng chính**

1. Tài xế chọn xe, khu vực, giờ đến và giờ đi dự kiến.
2. Hệ thống kiểm tra QT1, QT4 và số chỗ còn lại.
3. Hệ thống hiển thị phí dự kiến, tiền cọc và chính sách hủy.
4. Tài xế xác nhận.
5. Hệ thống tạo đặt chỗ "Chờ đặt cọc" và giữ chỗ trong 10 phút.
6. Tài xế thanh toán tiền cọc (UC10).
7. Hệ thống chuyển đặt chỗ sang "Đã xác nhận" và gửi mã đặt chỗ.

**Luồng thay thế và ngoại lệ**

- **2a.** Hết chỗ: hệ thống gợi ý khu vực hoặc khung giờ khác.
- **5a.** Người khác vừa lấy chỗ cuối cùng: hệ thống báo hết chỗ và quay lại bước 1.
- **6a.** Thanh toán thất bại: tài xế được thử lại trong thời gian giữ chỗ.
- **6b.** Tiền về sau khi đặt chỗ đã hết hạn: hệ thống tự động hoàn tiền.

### 5.2. UC08: Xe vào bãi

| | |
|---|---|
| **Tiền điều kiện** | Thiết bị cổng vào hoạt động. |
| **Hậu điều kiện** | Có một lượt gửi "Đang gửi". Số chỗ trống được cập nhật. |
| **Quy tắc liên quan** | QT2, QT3, QT11, QT12, QT14 |

**Luồng chính**

1. Xe dừng tại cổng vào, camera gửi biển số và loại xe.
2. Hệ thống xác định hình thức gửi theo QT11.
3. Hệ thống kiểm tra còn chỗ phù hợp.
4. Hệ thống tạo lượt gửi "Đang gửi". Với ô tô, hệ thống gán một ô và chuyển ô sang "Đã gán".
5. Hệ thống hiển thị vị trí đỗ. Khách vãng lai nhận vé QR.
6. Hệ thống gửi lệnh mở barrier, xe vào bãi.
7. Với ô tô, cảm biến báo ô có xe và hệ thống chuyển ô sang "Có xe".

**Luồng thay thế và ngoại lệ**

- **1a.** Camera không đọc được biển số: nhân viên nhập thủ công (UC12).
- **2a.** Vé tháng hết hạn hoặc bị khóa: hệ thống thông báo và xử lý như khách vãng lai.
- **2b.** Biển số đang có lượt gửi chưa kết thúc: hệ thống giữ barrier đóng và báo nhân viên kiểm tra (UC12).
- **3a.** Hết chỗ cho khách vãng lai: hệ thống báo bãi đầy và không mở barrier.
- **3b.** Khách đã đặt nhưng nhóm ô đặt trước đầy, ví dụ do xe trước ở quá giờ: hệ thống gán ô vãng lai còn trống. Nếu không còn ô, hệ thống hủy đặt chỗ và hoàn toàn bộ cọc.
- **6a.** Barrier không mở: nhân viên xử lý (UC12).
- **7a.** Xe đỗ sai ô: ô thực tế chuyển sang "Có xe" và hệ thống nhắc nhân viên xác nhận. Ô đã gán trở về "Trống".

### 5.3. UC09: Xe ra bãi

| | |
|---|---|
| **Tiền điều kiện** | Xe có một lượt gửi chưa hoàn tất. |
| **Hậu điều kiện** | Lượt gửi "Hoàn tất", không còn khoản phải trả. Số chỗ trống được cập nhật. |
| **Quy tắc liên quan** | QT6, QT10, QT13, QT14, QT15, QT16 |

**Luồng chính**

1. Xe dừng tại cổng ra, camera gửi biển số.
2. Hệ thống tìm lượt gửi chưa hoàn tất theo biển số.
3. Khách vãng lai quét vé QR, hệ thống đối chiếu vé với biển số.
4. Hệ thống tính phí, trừ tiền cọc và các khoản đã trả.
5. Nếu còn tiền phải trả, lượt gửi chuyển sang "Chờ thanh toán" và tài xế thanh toán (UC10).
6. Lượt gửi chuyển sang "Đã thanh toán", hệ thống gửi lệnh mở barrier.
7. Camera xác nhận xe đã qua cổng, hệ thống chuyển lượt gửi sang "Hoàn tất".

Với ô tô, ô đỗ trở về "Trống" khi cảm biến báo xe đã rời ô, thường là trước bước 1.

**Luồng thay thế và ngoại lệ**

- **1a.** Camera không đọc được biển số: tìm lượt gửi bằng vé QR hoặc nhân viên nhập thủ công (UC12).
- **2a.** Không tìm thấy lượt gửi: nhân viên kiểm tra ảnh lúc vào và giấy tờ xe (UC12).
- **3a.** Vé không khớp biển số: barrier giữ đóng, nhân viên kiểm tra (UC12).
- **3b.** Khách mất vé: nhân viên xử lý theo QT16 (UC12).
- **4a.** Tài xế đã trả trước qua ứng dụng và còn trong 15 phút: chuyển đến bước 6.
- **4b.** Vé tháng còn hiệu lực: phí bằng 0, chuyển đến bước 6.
- **4c.** Cọc lớn hơn phí: hệ thống tạo yêu cầu hoàn phần dư, chuyển đến bước 6.
- **5a.** Thanh toán trực tuyến thất bại: thử lại hoặc trả tiền mặt cho nhân viên.
- **6a.** Đã trả tiền nhưng barrier không mở: nhân viên mở thủ công (UC12), không thu thêm tiền.

### 5.4. UC10: Thanh toán

| | |
|---|---|
| **Tiền điều kiện** | Có một khoản phải trả từ lượt gửi, đặt chỗ hoặc vé tháng. |
| **Hậu điều kiện** | Thanh toán "Thành công" được gắn với đúng khoản phải trả. |

**Luồng chính**

1. Hệ thống hiển thị số tiền và các phương thức thanh toán.
2. Tài xế chọn thanh toán trực tuyến.
3. Hệ thống tạo giao dịch với mã duy nhất và gửi sang cổng thanh toán.
4. Cổng thanh toán báo thành công.
5. Hệ thống kiểm tra mã giao dịch và số tiền, ghi nhận thanh toán và gửi biên lai.

**Luồng thay thế và ngoại lệ**

- **2a.** Trả tiền mặt: nhân viên nhận tiền và xác nhận. Không áp dụng cho tiền cọc đặt chỗ.
- **4a.** Cổng thanh toán báo thất bại: quay lại bước 1.
- **4b.** Không nhận được phản hồi: hệ thống truy vấn lại trạng thái trước khi cho tạo giao dịch mới.
- **4c.** Nhận thông báo trùng: hệ thống bỏ qua, không ghi nhận hai lần.

### 5.5. UC12: Xử lý sự cố tại cổng

| | |
|---|---|
| **Tiền điều kiện** | Nhân viên đã đăng nhập. Hệ thống hoặc tài xế báo sự cố. |
| **Hậu điều kiện** | Sự cố được ghi nhận kèm người xử lý và kết quả. |
| **Quy tắc liên quan** | QT16, QT17 |

**Luồng chính**

1. Hệ thống hiển thị sự cố, ảnh xe và lượt gửi liên quan nếu có.
2. Nhân viên chọn loại sự cố.
3. Nhân viên xử lý theo loại:
   - Không đọc được biển số: nhập biển số thủ công.
   - Mất vé: đối chiếu giấy tờ xe, hệ thống cộng phụ thu.
   - Không khớp hoặc không tìm thấy lượt gửi: tra cứu ảnh lúc vào và gắn đúng lượt gửi.
   - Barrier lỗi: gửi lại lệnh mở hoặc mở bằng tay và nhập lý do.
4. Hệ thống lưu kết quả và đưa xe trở lại luồng đang dở.

**Ngoại lệ**

- **3a.** Không xác minh được chủ xe: không cho xe ra, chuyển sự cố cho quản lý.

## 6. Mô hình lớp

### 6.1. Biểu đồ lớp mức phân tích

Tên lớp viết không dấu để dùng được trong công cụ vẽ và mã nguồn.

```mermaid
classDiagram
    class NguoiDung {
        <<abstract>>
        +ma
        +hoTen
        +soDienThoai
    }
    class TaiXe
    class NhanVien
    class QuanLy

    class PhuongTien {
        +bienSo
        +loaiXe
    }
    class BaiDo {
        +ten
        +diaChi
    }
    class KhuVuc {
        +ten
        +loaiXe
        +sucChua
        +demChoTrong()
    }
    class ODo {
        +ma
        +nhomO
        +trangThai
        +gan()
        +capNhatTrangThai()
    }
    class LuotGui {
        +ma
        +hinhThuc
        +thoiDiemVao
        +thoiDiemRa
        +maVeQR
        +trangThai
        +tinhPhi()
        +hoanTat()
    }
    class DatCho {
        +ma
        +gioDen
        +gioDiDuKien
        +tienCoc
        +trangThai
        +xacNhan()
        +huy()
        +danhDauKhongDen()
    }
    class VeThang {
        +ma
        +ngayBatDau
        +ngayHetHan
        +trangThai
        +giaHan()
        +khoa()
        +conHieuLuc()
    }
    class BangGia {
        +loaiXe
        +hieuLucTu
        +hieuLucDen
        +donGia
        +tinhTien()
    }
    class ChinhSachDatCho {
        +thoiGianGiu
        +tyLeCoc
        +hanHuy
        +tinhTienCoc()
        +tinhTienHoan()
    }
    class ThanhToan {
        +maGiaoDich
        +loai
        +soTien
        +phuongThuc
        +thoiDiem
        +trangThai
    }
    class SuCo {
        +loai
        +moTa
        +thoiDiem
        +ketQua
    }
    class ThietBi {
        <<abstract>>
        +ma
        +viTri
        +tinhTrang
    }
    class Camera
    class CamBien
    class Barrier {
        +mo()
    }

    NguoiDung <|-- TaiXe
    NguoiDung <|-- NhanVien
    NguoiDung <|-- QuanLy
    ThietBi <|-- Camera
    ThietBi <|-- CamBien
    ThietBi <|-- Barrier

    BaiDo "1" *-- "1..*" KhuVuc
    BaiDo "1" *-- "1..*" ThietBi
    KhuVuc "1" *-- "0..*" ODo
    CamBien "1" -- "1" ODo : theo dõi

    TaiXe "0..1" -- "0..*" PhuongTien : sở hữu
    PhuongTien "1" -- "0..*" LuotGui
    PhuongTien "1" -- "0..*" DatCho
    PhuongTien "1" -- "0..*" VeThang

    KhuVuc "1" -- "0..*" DatCho
    KhuVuc "1" -- "0..*" LuotGui
    ODo "0..1" -- "0..*" LuotGui : được gán
    DatCho "0..1" -- "0..1" LuotGui
    VeThang "0..1" -- "0..*" LuotGui
    BangGia "1" -- "0..*" LuotGui : áp dụng
    ChinhSachDatCho "1" -- "0..*" DatCho : áp dụng

    LuotGui "0..1" -- "0..*" ThanhToan
    DatCho "0..1" -- "0..*" ThanhToan
    VeThang "0..1" -- "0..*" ThanhToan

    LuotGui "0..1" -- "0..*" SuCo
    ThietBi "0..1" -- "0..*" SuCo
    NhanVien "0..1" -- "0..*" SuCo : xử lý
```

### 6.2. Ràng buộc

- Mỗi `ThanhToan` thuộc về đúng một trong ba đối tượng: `LuotGui`, `DatCho` hoặc `VeThang`.
- Mỗi `PhuongTien` có tối đa một `LuotGui` chưa hoàn tất tại một thời điểm.
- `PhuongTien` của khách vãng lai có thể không gắn với `TaiXe` nào.
- `LuotGui` của xe máy không gắn với `ODo`.
- Một `ODo` gắn với tối đa một `LuotGui` đang diễn ra.

## 7. Mô hình trạng thái

### 7.1. Đặt chỗ

```mermaid
stateDiagram-v2
    state "Chờ đặt cọc" as ChoCoc
    state "Đã xác nhận" as XacNhan
    state "Đã nhận chỗ" as NhanCho
    state "Hết hạn" as HetHan
    state "Đã hủy" as DaHuy
    state "Không đến" as KhongDen

    [*] --> ChoCoc
    ChoCoc --> XacNhan : Đặt cọc thành công
    ChoCoc --> HetHan : Quá 10 phút chưa cọc
    XacNhan --> NhanCho : Xe đúng biển số vào bãi
    XacNhan --> DaHuy : Khách hủy hoặc bãi không còn chỗ
    XacNhan --> KhongDen : Quá giờ hẹn 30 phút
    NhanCho --> [*]
    HetHan --> [*]
    DaHuy --> [*]
    KhongDen --> [*]
```

### 7.2. Vé tháng

```mermaid
stateDiagram-v2
    state "Chờ thanh toán" as ChoTT
    state "Hiệu lực" as HieuLuc
    state "Hết hạn" as HetHan
    state "Bị khóa" as BiKhoa

    [*] --> ChoTT
    ChoTT --> HieuLuc : Thanh toán thành công
    ChoTT --> [*] : Quá hạn thanh toán
    HieuLuc --> HieuLuc : Gia hạn sớm
    HieuLuc --> HetHan : Đến ngày hết hạn
    HetHan --> HieuLuc : Gia hạn
    HieuLuc --> BiKhoa : Quản lý khóa
    BiKhoa --> HieuLuc : Mở khóa, vé còn hạn
    BiKhoa --> HetHan : Đến ngày hết hạn
```

### 7.3. Lượt gửi

```mermaid
stateDiagram-v2
    state "Đang gửi" as DangGui
    state "Chờ thanh toán" as ChoTT
    state "Đã thanh toán" as DaTT
    state "Sự cố" as SuCo
    state "Hoàn tất" as HoanTat

    [*] --> DangGui
    DangGui --> ChoTT : Tính phí, còn tiền phải trả
    DangGui --> DaTT : Tính phí, không còn tiền phải trả
    ChoTT --> DaTT : Thanh toán thành công
    DaTT --> ChoTT : Quá 15 phút, có phí phát sinh
    DaTT --> HoanTat : Camera xác nhận xe đã qua cổng
    DangGui --> SuCo : Mất vé hoặc không khớp biển số
    SuCo --> ChoTT : Đã xác minh, còn tiền phải trả
    DaTT --> SuCo : Barrier không mở
    SuCo --> DaTT : Đã xử lý, không còn tiền phải trả
    HoanTat --> [*]
```

### 7.4. Ô đỗ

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
    Trong --> CoXe : Xe khác đỗ sai ô
    CoXe --> Trong : Cảm biến báo trống
    Trong --> BaoTri : Quản lý đặt bảo trì
    BaoTri --> Trong : Kết thúc bảo trì
```

## 8. Biểu đồ tuần tự

### 8.1. UC01: Đặt chỗ trước

```mermaid
sequenceDiagram
    actor TX as Tài xế
    participant UI as Giao diện đặt chỗ
    participant DK as Điều khiển đặt chỗ
    participant KV as KhuVuc
    participant DC as DatCho
    participant CTT as Cổng thanh toán

    TX->>UI: Chọn xe, khu vực, khung giờ
    UI->>DK: Kiểm tra khả dụng
    DK->>KV: Đếm chỗ đặt trước còn lại
    KV-->>DK: Số chỗ
    alt Hết chỗ
        DK-->>UI: Gợi ý khu vực hoặc giờ khác
    else Còn chỗ
        DK-->>UI: Phí dự kiến, tiền cọc, chính sách hủy
        TX->>UI: Xác nhận
        UI->>DK: Tạo đặt chỗ
        Note over DK,KV: Kiểm tra lại và giữ chỗ trong một giao dịch
        DK->>DC: Tạo (Chờ đặt cọc)
        DK->>CTT: Yêu cầu thanh toán cọc
        CTT-->>TX: Trang thanh toán
        TX->>CTT: Thanh toán
        CTT-->>DK: Kết quả giao dịch
        alt Thành công và còn thời gian giữ
            DK->>DC: xacNhan()
            DK-->>UI: Mã đặt chỗ
        else Thành công nhưng đã hết hạn
            DK->>CTT: Yêu cầu hoàn tiền
            DK-->>UI: Báo hết hạn và hoàn tiền
        else Thất bại
            DK-->>UI: Cho phép thử lại
        end
    end
```

### 8.2. UC08: Xe vào bãi

```mermaid
sequenceDiagram
    participant CAM as Camera cổng vào
    participant DK as Điều khiển ra vào
    participant DC as Đặt chỗ và vé tháng
    participant OD as Quản lý ô đỗ
    participant LG as LuotGui
    participant BR as Barrier
    participant CB as Cảm biến

    CAM->>DK: Biển số, loại xe
    DK->>DC: Tra cứu đặt chỗ, vé tháng
    DC-->>DK: Hình thức gửi
    DK->>OD: Tìm chỗ phù hợp
    alt Không còn chỗ
        OD-->>DK: Hết chỗ
        Note over DK: Báo bãi đầy, không mở barrier
    else Còn chỗ
        OD-->>DK: Khu vực, ô được gán
        DK->>LG: Tạo (Đang gửi)
        opt Có đặt chỗ
            DK->>DC: Chuyển sang Đã nhận chỗ
        end
        DK->>BR: mo()
        opt Ô tô
            CB->>OD: Ô có xe
            OD->>OD: Chuyển ô sang Có xe
        end
    end
```

### 8.3. UC09: Xe ra bãi

```mermaid
sequenceDiagram
    actor TX as Tài xế
    participant CAM as Camera cổng ra
    participant DK as Điều khiển ra vào
    participant LG as LuotGui
    participant BG as BangGia
    participant TT as Thanh toán
    participant BR as Barrier

    CAM->>DK: Biển số
    DK->>LG: Tìm lượt gửi chưa hoàn tất
    LG-->>DK: Lượt gửi
    opt Khách vãng lai
        TX->>DK: Quét vé QR
        DK->>LG: Đối chiếu vé
    end
    DK->>LG: tinhPhi()
    LG->>BG: tinhTien()
    BG-->>LG: Phí gửi
    LG-->>DK: Số tiền sau khi trừ cọc và khoản đã trả
    opt Còn tiền phải trả
        DK->>TT: Tạo khoản phải trả
        TX->>TT: Thanh toán
        TT-->>DK: Thành công
    end
    DK->>LG: Chuyển sang Đã thanh toán
    DK->>BR: mo()
    CAM->>DK: Xe đã qua cổng
    DK->>LG: hoanTat()
```

## 9. Yêu cầu phi chức năng

| Mã | Loại | Yêu cầu |
|---|---|---|
| PCN1 | Hiệu năng | Với luồng không có sự cố và không phải chờ trả tiền, lệnh mở barrier được gửi trong 3 giây sau khi nhận biển số. |
| PCN2 | Hiệu năng | Số chỗ trống được cập nhật trong 5 giây sau khi cảm biến thay đổi. |
| PCN3 | Tin cậy | Khi mất kết nối Internet, cổng vẫn xử lý được xe vào, xe ra và tiền mặt. Dữ liệu được đồng bộ khi có mạng lại. |
| PCN4 | Nhất quán | Số đặt chỗ được giữ không bao giờ vượt quá số chỗ đặt trước, kể cả khi nhiều người đặt cùng lúc. |
| PCN5 | Nhất quán | Một giao dịch thanh toán chỉ được ghi nhận một lần, dù nhận thông báo trùng. |
| PCN6 | Bảo mật | Phân quyền theo vai trò. Hệ thống không lưu thông tin thẻ thanh toán. |
| PCN7 | Riêng tư | Ảnh xe và lịch sử ra vào được lưu 90 ngày, chỉ nhân viên và quản lý được xem. |
| PCN8 | Kiểm toán | Mọi thao tác thủ công, thay đổi giá và khóa vé đều được ghi nhật ký. |
| PCN9 | Dễ dùng | Nhân viên xử lý xong một lần nhập biển số thủ công với không quá 3 thao tác. |

## 10. Tiêu chí nghiệm thu

| Mã | Tình huống | Kết quả mong đợi | Liên quan |
|---|---|---|---|
| NT1 | Khu vực còn 1 chỗ đặt trước, hai người xác nhận cùng lúc | Chỉ một người giữ được chỗ, người kia nhận thông báo hết chỗ | UC01, PCN4 |
| NT2 | Đặt chỗ không được cọc trong 10 phút | Đặt chỗ chuyển sang "Hết hạn", chỗ được trả lại | UC03 |
| NT3 | Hủy trước giờ hẹn 2 giờ | Hoàn toàn bộ tiền cọc | UC02, QT5 |
| NT4 | Hủy trước giờ hẹn 30 phút | Không hoàn cọc, chỗ được trả lại | UC02, QT5 |
| NT5 | Vé hết hạn ngày 20, gia hạn ngày 15 cùng tháng | 30 ngày mới được cộng tiếp từ ngày 20 | UC05, QT9 |
| NT6 | Ô tô vãng lai gửi 2 giờ 10 phút | Tính phí 3 giờ | UC09, QT13 |
| NT7 | Vé tháng hết hạn khi xe còn trong bãi | Chỉ tính giá vé lượt cho thời gian sau khi hết hạn | UC09, QT10 |
| NT8 | Trả trước qua ứng dụng, ra cổng sau 10 phút | Barrier mở, không thu thêm | UC09, QT15 |
| NT9 | Vé QR không khớp biển số | Barrier giữ đóng, nhân viên nhận cảnh báo | UC09, UC12 |
| NT10 | Cổng thanh toán gửi cùng một thông báo hai lần | Chỉ ghi nhận một thanh toán | UC10, PCN5 |
| NT11 | Cổng mất Internet, khách trả tiền mặt | Xe ra được, dữ liệu đồng bộ khi có mạng lại | UC09, PCN3 |

## 11. Vấn đề cần chốt

- [ ] Tỷ lệ chia ô tô giữa ba nhóm: vãng lai, đặt trước, vé tháng
- [ ] Đơn giá, khung giờ ban ngày/qua đêm và mức phụ thu mất vé
- [ ] Tỷ lệ tiền cọc so với phí dự kiến
- [ ] Thời hạn thanh toán khi đăng ký vé tháng mới
- [ ] Các mốc 10 phút, 15 phút, 30 phút và 1 giờ có phù hợp với bãi khảo sát không
- [ ] Giảng viên có yêu cầu cài đặt chương trình hay chỉ nộp phần phân tích và thiết kế
