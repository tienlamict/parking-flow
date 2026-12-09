# Phản hồi cho mô hình (đề xuất sửa spec v0.2)

Tài liệu này ghi lại những chỗ `spec.md` v0.1 còn thiếu, mơ hồ hoặc mâu thuẫn, được phát hiện khi chuyển mô hình thành mã. Mỗi mục có mã `MF-xx`.

Với biểu đồ trạng thái, mã nguồn được phép khác spec, nhưng mọi chỗ khác phải được khai báo trong trường `Deviations` của máy trạng thái, kèm mã `MF-xx`. Test `test/conformance` thất bại nếu:

- mã khác spec mà chưa khai báo, hoặc
- khai báo khác spec nhưng thực tế không khác.

Nhờ vậy danh sách dưới đây luôn khớp với mã. Có thể xem biểu đồ vẽ lại từ mã ở [generated/trang-thai.md](generated/trang-thai.md).

## Tổng hợp

| Mã | Vị trí trong spec | Vấn đề tóm tắt | Trạng thái |
|---|---|---|---|
| MF-01 | §7.3 Lượt gửi | Thiếu mũi tên tới "Sự cố" từ "Chờ thanh toán" và "Đã thanh toán" | Đã áp dụng trong mã (`luotgui`) |
| MF-02 | §7.3, UC12 3a | Không có lối ra khi không xác minh được chủ xe | Đã áp dụng trong mã (`suco`, biểu đồ mới) |
| MF-03 | §7.4 Ô đỗ | Ô kẹt ở "Đã gán" nếu xe không bao giờ đỗ vào | Đã áp dụng trong mã (`odo`) |
| MF-04 | §7.4, UC09 | Chưa nói rõ ô đỗ và lượt gửi có vòng đời độc lập | Chỉ sửa câu chữ trong spec |
| MF-05 | §7.1 Đặt chỗ | Một mũi tên gộp hai sự kiện có cách hoàn tiền khác nhau | Đã áp dụng trong mã (`datcho`) |
| MF-06 | QT13 | Chưa định nghĩa "ban ngày", "qua đêm" cho xe máy | Đã áp dụng trong mã (`banggia`) theo giả định tạm |
| MF-07 | QT8, §6.1 | Khu xe máy không chia ô nên không có "số chỗ vé tháng" | Đã áp dụng trong mã (`baido.KhuVuc.SucChuaVeThang`) |
| MF-08 | QT12, QT13 | Khách đặt chỗ đến sớm: chưa rõ tính phí từ lúc nào | Đã áp dụng trong mã (`luotgui`) theo giả định tạm |
| MF-09 | QT15 | Chưa rõ phí phát sinh sau 15 phút tính thế nào | Đã áp dụng trong mã (`luotgui.TinhPhi`); giả định đã đổi ở giai đoạn 2 |
| MF-10 | §6.1 | Thiếu lớp cho yêu cầu hoàn tiền | Đã áp dụng trong mã (`thanhtoan.YeuCauHoanTien`) |
| MF-11 | §6.1, UC10 | `ThanhToan` có trạng thái nhưng chưa có biểu đồ; thiếu trạng thái chờ đối soát | Đã áp dụng trong mã (`thanhtoan`) |
| MF-12 | §7.2 Vé tháng | Vé quá hạn thanh toán đi thẳng tới `[*]`, mất dấu vết | Đã áp dụng trong mã (`vethang`); phát hiện ở giai đoạn 1 |
| MF-13 | §7.1, §7.2, UC03 | Sự kiện thời gian do bộ định thời kích hoạt luôn có độ trễ | Đã áp dụng trong mã (TK-09); phát hiện ở giai đoạn 2 |
| MF-14 | QT2, QT3, UC01 | Chưa định nghĩa "số chỗ còn lại của khung giờ" | Đã áp dụng trong mã (`datcho.SoChoCanDongThoi`); phát hiện ở giai đoạn 3 |
| MF-15 | UC01 6a, UC10 | Thử thanh toán lại có thể làm một khoản được trả hai lần | Đã áp dụng trong mã (TK-12); phát hiện ở giai đoạn 3 |
| MF-16 | QT12, UC08 | Xe đặt chỗ đến sớm khi nhóm ô đặt trước đầy: chưa nói làm gì | Đã áp dụng trong mã (`control.ErrDenSomHetCho`) theo giả định tạm; phát hiện ở giai đoạn 4 |
| MF-17 | §7.1, QT2, UC08 | Đặt chỗ "Đã nhận chỗ" là trạng thái kết thúc nên thôi chiếm chỗ, trong khi xe vẫn đỗ ở ô đặt trước | Đã áp dụng trong mã (`datcho.DangGiuCho`); phát hiện ở giai đoạn 4 |
| MF-18 | UC08 7a, §7.4 | Cảm biến không biết xe nào đỗ sai, nên hệ thống không biết ô đã gán nào cần trả về "Trống" | Đã áp dụng trong mã (`DieuKhienSuCo.XacNhanDoSaiO`); phát hiện ở giai đoạn 4 |

## Chi tiết

### MF-01. Lượt gửi: thiếu mũi tên tới "Sự cố"

**Vấn đề.** Spec §7.3 chỉ cho "Đang gửi → Sự cố" khi mất vé hoặc vé không khớp biển số, vì luồng chính UC09 quét vé (bước 3) trước khi tính phí (bước 4). Nhưng UC09 4a cho phép tài xế trả trước qua ứng dụng. Khi đó lượt gửi đã ở "Chờ thanh toán" hoặc "Đã thanh toán" trước khi xe tới cổng và quét vé. Nếu lúc này vé không khớp hoặc khách mất vé, biểu đồ không có đường đi.

**Đề xuất.** Thêm hai mũi tên cùng nhãn "Mất vé hoặc không khớp biển số": "Chờ thanh toán → Sự cố" và "Đã thanh toán → Sự cố".

### MF-02. Lượt gửi: không xác minh được chủ xe

**Vấn đề.** UC12 3a: "không cho xe ra, chuyển sự cố cho quản lý". Biểu đồ §7.3 không có cách nào để lượt gửi rời "Sự cố" trong trường hợp này.

**Đề xuất.** Không thêm trạng thái cho lượt gửi: lượt gửi ở lại "Sự cố". Việc "chuyển cho quản lý" là thay đổi của đối tượng `SuCo`, nên `SuCo` cần vòng đời riêng: "Chờ xử lý" → "Đã xử lý", hoặc "Chờ xử lý" → "Chuyển quản lý" → "Đã xử lý". Mã khai báo biểu đồ này là biểu đồ mới (`suco.MayTrangThai`), xem [generated/trang-thai.md](generated/trang-thai.md). Ghi rõ trong UC12 và bổ sung biểu đồ vào §7.

### MF-03. Ô đỗ: kẹt ở "Đã gán"

**Vấn đề.** Ô chỉ rời "Đã gán" khi cảm biến báo có xe, hoặc khi xe đỗ ở ô khác. Nếu xe vào bãi nhưng không đỗ vào ô nào có cảm biến (ví dụ đỗ tạm ở lối đi), hoặc cảm biến hỏng, ô bị giữ mãi và bãi mất chỗ.

**Đề xuất.** Thêm "Đã gán → Trống : Quá thời gian chờ xe vào ô". Bộ định thời kích hoạt sau 15 phút (cấu hình được) và báo nhân viên.

### MF-04. Ô đỗ và lượt gửi có vòng đời độc lập

**Vấn đề.** UC09 ghi "ô đỗ trở về Trống khi cảm biến báo xe đã rời ô, thường là trước bước 1". Như vậy có khoảng thời gian ô đã "Trống" nhưng lượt gửi chưa "Hoàn tất", và ô có thể được gán cho xe khác. Spec chưa nói điều này là chủ ý.

**Đề xuất.** Ghi rõ trong §6.2: ràng buộc "một ô gắn tối đa một lượt gửi đang diễn ra" áp dụng theo trạng thái ô, không theo trạng thái lượt gửi.

### MF-05. Đặt chỗ: tách hai lý do hủy

**Vấn đề.** Spec §7.1 có một mũi tên "Đã xác nhận → Đã hủy : Khách hủy hoặc bãi không còn chỗ". Hai sự kiện này có hậu quả khác nhau: khách hủy thì hoàn cọc theo QT5 (có thể mất cọc); bãi hết chỗ (UC08 3b) thì luôn hoàn toàn bộ cọc. Nếu gộp, lớp điều khiển không biết dùng quy tắc hoàn tiền nào chỉ từ sự kiện.

**Đề xuất.** Tách thành hai mũi tên: "Khách hủy" và "Bãi không còn chỗ".

### MF-06. Xe máy: ban ngày và qua đêm

**Vấn đề.** QT13 nói xe máy "phân biệt ban ngày và qua đêm" nhưng không định nghĩa khung giờ, cũng không nói xe gửi nhiều ngày tính thế nào.

**Giả định tạm.** Lượt gửi nằm trọn trong 06:00–18:00 cùng ngày là lượt ban ngày. Nếu đi qua khung đêm (18:00–06:00), mỗi đêm đi qua tính một lượt qua đêm, không tính thêm lượt ban ngày. Ví dụ: vào 17:00 ra 19:00 cùng ngày là một lượt qua đêm; gửi từ 07:00 ngày 8 đến 10:00 ngày 10 là hai lượt qua đêm. Khung giờ là thuộc tính của bảng giá (TK-07).

Với ô tô, QT13 cũng chưa nói lượt gửi rất ngắn tính thế nào. Cách làm tròn lên tự cho kết quả: gửi 1 phút tính 1 giờ.

### MF-07. Sức chứa vé tháng của xe máy

**Vấn đề.** QT8 giới hạn số vé tháng theo "số chỗ dành cho vé tháng của từng loại xe". Với ô tô, đó là số ô nhóm "vé tháng". Khu xe máy không chia ô (giả định §1.4), nên không có con số này.

**Đề xuất.** Thêm thuộc tính `sucChuaVeThang` cho `KhuVuc` trong §6.1.

### MF-08. Khách đặt chỗ đến sớm

**Vấn đề.** QT12 cho phép xe đến sớm nếu nhóm ô đặt trước còn trống, nhưng không nói phí tính từ lúc xe vào hay từ giờ hẹn.

**Giả định tạm.** Tính từ lúc xe vào thực tế.

### MF-09. Phí phát sinh sau 15 phút

**Vấn đề.** QT15 nói "tính thêm phần phát sinh" nhưng không nói phần phát sinh tính thế nào.

**Giả định ban đầu (plan.md).** Tính một lượt mới, bắt đầu từ thời điểm thanh toán gần nhất.

**Giả định đã đổi khi cài đặt.** Giả định ban đầu tính phí hai lần: ô tô vào lúc 08:00, trả lúc 10:10 cho 3 giờ (tức đã trả tới 11:00); nếu tính lượt mới từ 10:10 thì khách trả lại khoảng 10:10–11:00 lần nữa. Vì vậy mã dùng một công thức duy nhất cho mọi lần tính phí:

> Phí còn phải trả = phí cho toàn bộ thời gian gửi + phụ thu − tiền cọc − các khoản đã trả

QT15 được hiện thực là: nếu xe tới cổng trong 15 phút sau lần thanh toán gần nhất, phí gửi được tính như tại thời điểm thanh toán. Ví dụ: vào lúc 08:00, trả lúc 10:55 cho 3 giờ, ra lúc 11:05 thì không trả thêm dù đã sang giờ thứ tư (NT8); ra lúc 11:15 thì trả thêm 1 giờ.

**Đề xuất cho spec.** Viết lại QT15 theo công thức trên.

### MF-10. Thiếu lớp yêu cầu hoàn tiền

**Vấn đề.** UC02 ("hoàn tiền thất bại: lưu yêu cầu để xử lý lại"), UC03, UC01 6b và UC09 4c đều cần lưu một yêu cầu hoàn tiền có trạng thái riêng, nhưng biểu đồ lớp §6.1 không có lớp nào đảm nhận.

**Đề xuất.** Thêm lớp `YeuCauHoanTien` (số tiền, lý do, trạng thái, số lần thử), liên kết với `ThanhToan` gốc, và biểu đồ trạng thái hai trạng thái "Chờ hoàn" → "Đã hoàn", với mũi tên tự quay về "Chờ hoàn" khi hoàn tiền thất bại (xem [generated/trang-thai.md](generated/trang-thai.md#yeucauhoantien)).

### MF-11. Biểu đồ trạng thái cho ThanhToan

**Vấn đề.** `ThanhToan` có thuộc tính `trangThai` và UC10 dùng trạng thái "Thành công", nhưng spec không có biểu đồ. UC10 4b ("không nhận được phản hồi: truy vấn lại trạng thái trước khi cho tạo giao dịch mới") cần một trạng thái trung gian mà spec chưa đặt tên.

**Đề xuất.** Thêm biểu đồ §7.5 với các trạng thái "Chờ xử lý", "Thành công", "Thất bại", "Chờ đối soát" (xem [generated/trang-thai.md](generated/trang-thai.md#thanhtoan)). Trường hợp thông báo trùng (UC10 4c, PCN5) được bảo đảm tự nhiên: "Thành công" là trạng thái kết thúc nên thông báo thứ hai bị từ chối.

### MF-12. Vé tháng quá hạn thanh toán

**Vấn đề.** Spec §7.2 có "Chờ thanh toán → [*] : Quá hạn thanh toán", tức đối tượng biến mất. Như vậy không còn dấu vết để tra cứu khi khách khiếu nại, và ràng buộc QT7 (mỗi biển số tối đa một vé còn hiệu lực) phải dựa vào việc xóa dữ liệu.

**Đề xuất.** Thay bằng trạng thái kết thúc "Đã hủy": "Chờ thanh toán → Đã hủy : Quá hạn thanh toán".

### MF-13. Sự kiện thời gian và độ trễ của bộ định thời

**Vấn đề.** Các biểu đồ §7.1, §7.2 mô hình hóa "Quá 10 phút chưa cọc", "Quá giờ hẹn 30 phút", "Đến ngày hết hạn" là sự kiện do Bộ định thời kích hoạt (UC03). Bộ định thời chạy theo chu kỳ nên luôn trễ một chút. Trong khoảng trễ đó:

- đặt chỗ chưa cọc đã quá 10 phút vẫn ở "Chờ đặt cọc" và vẫn bị đếm là giữ chỗ, nên người khác không đặt được (ảnh hưởng PCN4, NT2);
- tiền cọc về lúc này sẽ được xác nhận, trái với UC01 6b;
- vé tháng đã qua ngày hết hạn vẫn ở "Hiệu lực", nên gia hạn bị tính là gia hạn sớm, trái với QT9.

**Đề xuất.** Ghi rõ trong spec: điều kiện thời gian được kiểm tra tại thời điểm sử dụng; Bộ định thời chỉ cập nhật trạng thái lưu trữ. Cách hiện thực xem TK-09 trong [design-model.md](design-model.md).

### MF-14. Số chỗ còn lại của một khung giờ

**Vấn đề.** UC01 hậu điều kiện ghi "số chỗ khả dụng của khung giờ giảm 1", và §8.1 có bước "Đếm chỗ đặt trước còn lại", nhưng spec không nói đếm thế nào khi các đặt chỗ có khung giờ khác nhau. Cách đơn giản là đếm mọi đặt chỗ giao với khung giờ mới, nhưng cách này từ chối nhầm. Ví dụ: khu có 2 ô đặt trước, đã có đặt chỗ 8–9 giờ và 10–11 giờ. Yêu cầu mới 8–11 giờ giao với cả hai nên bị coi là hết chỗ, trong khi lúc nào cũng còn ít nhất một ô trống.

**Đề xuất.** Định nghĩa: số chỗ còn lại của khung giờ = số ô nhóm đặt trước − số đặt chỗ đang giữ chỗ chồng nhau nhiều nhất tại một thời điểm bất kỳ trong khung. Mã tính bằng cách quét các mốc bắt đầu, kết thúc (`datcho.SoChoCanDongThoi`).

### MF-15. Một khoản phải trả được thanh toán hai lần

**Vấn đề.** UC01 6a cho tài xế thử thanh toán lại. Nếu giao dịch đầu chỉ chậm chứ không thất bại, cả hai giao dịch có thể cùng thành công. UC10 4b chặn tạo giao dịch mới khi giao dịch cũ chưa rõ kết quả, nhưng không chặn được trường hợp giao dịch cũ đang "Chờ xử lý" (tài xế đóng trang thanh toán rồi mở lại). Spec không nói xử lý số tiền thừa.

**Đề xuất.** Ghi rõ trong UC10: khi một khoản phải trả đã được thanh toán, mọi giao dịch thành công sau đó cho cùng khoản được hoàn toàn bộ. Mã hiện thực trong hàm gọi lại của từng phân hệ (TK-12).

### MF-16. Xe đặt chỗ đến sớm khi nhóm ô đặt trước đầy

**Vấn đề.** QT12: "Xe đến sớm hơn giờ hẹn chỉ được vào khi nhóm ô đặt trước còn trống." Spec không nói khi nhóm đó đầy thì làm gì: từ chối, hay cho vào như khách vãng lai rồi chuyển sang đặt chỗ khi tới giờ hẹn. UC08 3b chỉ áp dụng cho xe đến đúng giờ.

**Giả định tạm.** Từ chối, barrier giữ đóng, màn hình báo giờ hẹn; đặt chỗ giữ nguyên "Đã xác nhận" để tài xế quay lại đúng giờ (`control.ErrDenSomHetCho`). Lý do: cho vào như vãng lai sẽ tạo một lượt gửi có hai hình thức gửi, không khớp QT11. Test: `TestQT12_DenSom`.

### MF-17. Đặt chỗ "Đã nhận chỗ" thôi chiếm chỗ quá sớm

**Vấn đề.** Theo §7.1, khi xe vào bãi đặt chỗ chuyển sang "Đã nhận chỗ", một trạng thái kết thúc. Nếu chỉ đếm các đặt chỗ chưa kết thúc (như mã ở giai đoạn 3), thì ngay khi xe vào, chỗ của nó được coi là trống trong khung giờ đã đặt. Người khác đặt được chỗ đó, trong khi xe vẫn đang đỗ ở ô đặt trước. Khi người sau tới, nhóm ô đặt trước đầy và họ rơi vào UC08 3b, dù không có xe nào ở quá giờ.

**Đề xuất.** Ghi rõ trong QT2, QT3: đặt chỗ "Đã nhận chỗ" vẫn chiếm một chỗ cho tới giờ đi dự kiến. Xe ở quá giờ đi dự kiến là trường hợp UC08 3b đã mô tả. Mã sửa `datcho.DangGiuCho`. Test: `TestMF17_DaNhanChoVanChiemCho`; bỏ sửa đổi thì test thất bại.

Đây là ví dụ một lỗi chỉ lộ ra khi hai phân hệ (Đặt chỗ ở giai đoạn 3, Kiểm soát ra vào ở giai đoạn 4) chạy chung trên một mô hình.

### MF-18. Xe đỗ sai ô: không biết ô đã gán nào cần trả

**Vấn đề.** UC08 7a: "ô thực tế chuyển sang Có xe … Ô đã gán trở về Trống." Biểu đồ §7.4 có hai sự kiện "Xe khác đỗ sai ô" và "Xe đỗ ở ô khác" như thể xảy ra cùng lúc. Nhưng cảm biến chỉ biết một ô có xe, không biết xe nào. Khi nhiều xe vừa vào, hệ thống không thể tự biết ô "Đã gán" nào là của xe đỗ sai.

**Đề xuất.** Tách 7a thành hai bước: (1) cảm biến báo ô "Trống" có xe → ô sang "Có xe" và tạo sự cố; (2) nhân viên xác nhận xe nào đỗ ở đó → ô đã gán của xe ấy trở về "Trống", lượt gửi ghi ô thực tế. Nếu nhân viên không xác nhận, MF-03 trả ô sau thời gian chờ. Mã: `QuanLyODo.CamBienBao`, `DieuKhienSuCo.XacNhanDoSaiO`; test `TestUC08_7a_DoSaiO`.
