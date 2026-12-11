# Kịch bản thuyết trình: Mô hình hóa và phân tích hệ thống bãi đỗ xe thông minh

Đi kèm file [slide-mo-hinh-hoa-phan-tich.pptx](slide-mo-hinh-hoa-phan-tich.pptx), 23 slide. Nói đầy đủ mất khoảng 22–25 phút (kịch bản dài khoảng 5.000 âm tiết lời nói, tính với tốc độ khoảng 220 âm tiết mỗi phút).

**Cách đọc kịch bản**

- Đoạn văn thường là lời nói. Có thể đọc gần nguyên văn hoặc nói lại bằng lời của mình.
- Mục **Đi theo sơ đồ** dùng cho các slide có hình: chỉ tay vào từng phần theo đúng thứ tự đánh số. Phần trong ngoặc vuông `[...]` là hành động, không đọc ra.
- Mục **Chuyển** là câu nối sang slide sau.
- Thời lượng ghi ở mỗi slide là gợi ý. Nếu bị giới hạn 15 phút, có thể nói ngắn slide 4, 5, 10, 20, 21 và bỏ phần "Nếu còn thời gian".

**Phân bổ thời gian**

| Phần | Slide | Thời lượng |
| --- | --- | --- |
| Mở đầu | 1–2 | 1,5 phút |
| Hiểu bài toán | 3–8 | 6 phút |
| Mô hình phân tích | 9–13 | 6 phút |
| Kiểm chứng mô hình | 14–19 | 5,5 phút |
| Từ mô hình đến thiết kế | 20–21 | 2 phút |
| Kết luận | 22–23 | 1 phút |

---

## Slide 1 · Mô hình hóa và phân tích hệ thống bãi đỗ xe thông minh

*Khoảng 45 giây*

Kính chào thầy cô và các bạn. Nhóm em xin trình bày đề tài "Mô hình hóa và phân tích hệ thống bãi đỗ xe thông minh".

Trọng tâm của bài không phải là một phần mềm chạy được, mà là cách nhóm đi từ một đặc tả bằng lời tới một mô hình phân tích, và cách nhóm kiểm chứng rằng mô hình đó đúng.

**Đi theo sơ đồ:**

1. [Chỉ vào hàng số ở dưới] Bốn con số này là quy mô của mô hình: 17 quy tắc nghiệp vụ, 15 use case, 7 biểu đồ trạng thái.
2. [Chỉ vào số 18 màu cam] Con số thứ tư là quan trọng nhất: 18 chỗ sai hoặc thiếu mà nhóm tự tìm ra trong chính đặc tả của mình. Phần sau của bài sẽ giải thích nhóm tìm ra chúng bằng cách nào.

**Chuyển:** Trước hết, em xin nói về cách nhóm tiếp cận bài toán.

---

## Slide 2 · Mô hình đi trước, mã dùng để kiểm chứng

*Khoảng 45 giây*

Nhóm làm theo bốn bước, và thứ tự của chúng là điểm khác biệt chính.

**Đi theo sơ đồ:** đọc bốn thẻ từ trái sang phải.

1. [Thẻ 01] Bước một là đặc tả và phân tích: xác định tác nhân, quy tắc nghiệp vụ, use case, rồi vẽ biểu đồ lớp, trạng thái, tuần tự.
2. [Thẻ 02, màu cam] Bước hai là kiểm chứng bằng mã. Nhóm không viết mã trước rồi vẽ biểu đồ sau. Biểu đồ có trước, rồi được chuyển thành mã chạy được. Tên trạng thái và tên sự kiện trên biểu đồ được dùng nguyên văn làm giá trị trong mã, nên test có thể so từng mũi tên với đặc tả.
3. [Thẻ 03] Bước ba là thiết kế kiến trúc dựa trên mô hình đã kiểm chứng.
4. [Thẻ 04] Bước bốn là truy vết: mọi yêu cầu đều nối được tới mã và test.
5. [Chỉ vào ba nhãn bên dưới] Kết quả của từng bước: bước hai cho ra 18 phản hồi về mô hình, bước ba ghi lại 18 quyết định thiết kế, bước bốn truy vết đủ 52 trên 52 yêu cầu.

Bài trình bày hôm nay tập trung vào bước một và bước hai.

**Chuyển:** Bước đầu tiên của phân tích là hiểu bài toán và vẽ ranh giới của hệ thống.

---

## Slide 3 · Bài toán và ranh giới của hệ thống

*Khoảng 1 phút 15 giây*

Bài toán là tự động hóa việc gửi xe: nhận diện xe vào ra, hướng dẫn chỗ đỗ, tính phí, thanh toán, đặt chỗ trước, vé tháng và báo cáo.

[Chỉ vào cột chữ bên trái] Phạm vi gồm một bãi, cho ô tô và xe máy. Nằm ngoài phạm vi là thuật toán nhận diện biển số, phần cứng thiết bị, và chuỗi nhiều bãi. Hệ thống chỉ nhận kết quả từ camera, không tự nhận diện.

**Đi theo sơ đồ ngữ cảnh** (hình bên phải), đọc từ trên xuống dưới:

1. [Khung lớn ở giữa] Đây là hệ thống. Bên trong có sáu phân hệ: kiểm soát ra vào, đặt chỗ và vé tháng, thanh toán, quản lý ô đỗ, xử lý sự cố, báo cáo và cấu hình. Mỗi ô ghi các use case thuộc phân hệ đó.
2. [Hình trụ ở đáy khung] Sáu phân hệ dùng chung một cơ sở dữ liệu. Chi tiết này quan trọng về sau: vì dùng chung dữ liệu nên các phân hệ ảnh hưởng lẫn nhau.
3. [Ba hình người ở trên] Phía trên là ba vai trò con người: tài xế, nhân viên, quản lý. Mũi tên hai chiều vì họ vừa gửi yêu cầu vừa nhận kết quả.
4. [Bốn ô ở dưới, đọc từ trái sang phải] Phía dưới là thiết bị và hệ thống ngoài. Để ý chiều mũi tên:
   - Camera gửi lên hệ thống biển số, và xác nhận xe đã qua cổng.
   - Cảm biến gửi lên trạng thái ô có xe hoặc trống.
   - Barrier chỉ nhận một thứ từ hệ thống: lệnh mở.
   - Cổng thanh toán trao đổi hai chiều: giao dịch và hoàn tiền.
5. [Dòng chữ nhỏ cuối hình] Bộ định thời là tác nhân thời gian, kích hoạt các xử lý quá hạn.

Điều cần nhớ từ hình này: hệ thống chỉ biết những gì thiết bị báo lên. Ở phần kiểm chứng, nhóm sẽ quay lại điểm này.

**Chuyển:** Từ sơ đồ ngữ cảnh, nhóm liệt kê đầy đủ các tác nhân.

---

## Slide 4 · Tám tác nhân: con người, thiết bị và thời gian

*Khoảng 50 giây*

[Chỉ vào bảng] Có tám tác nhân, chia bốn loại: ba người, ba thiết bị, một hệ thống ngoài là cổng thanh toán, và thời gian.

Có hai quyết định đáng chú ý.

[Thẻ xám bên phải] Thứ nhất, thời gian được coi là một tác nhân. "Quá 10 phút chưa đặt cọc" hay "vé tháng đến hạn" không do người nào bấm nút, nhưng vẫn là sự kiện từ bên ngoài làm hệ thống thay đổi. Coi bộ định thời là tác nhân thì các sự kiện này có use case riêng là UC03.

[Thẻ cam bên phải] Thứ hai, nhóm ghi rõ mỗi thiết bị biết gì. Cảm biến biết ô có xe, nhưng không biết đó là xe nào. Dòng này nghe hiển nhiên, nhưng chính nó làm lộ ra lỗi MF-18 ở cuối bài.

**Chuyển:** Sau tác nhân là các quy tắc nghiệp vụ.

---

## Slide 5 · 17 quy tắc nghiệp vụ được tách khỏi use case

*Khoảng 50 giây*

[Chỉ vào năm thẻ] Nhóm gom 17 quy tắc thành năm nhóm: đặt chỗ, vé tháng, ra vào, tính phí và sự cố. Mỗi thẻ có một ví dụ. Chẳng hạn QT11: khi xe vào, hệ thống xét đặt chỗ trước, rồi đến vé tháng, cuối cùng mới coi là vãng lai.

[Thẻ cam bên trái] Vì sao tách quy tắc ra khỏi use case? Vì nhiều use case dùng chung một quy tắc. QT13 về cách tính phí xuất hiện ở UC09, UC10 và tiêu chí nghiệm thu NT6. Nếu viết lại ba lần thì dễ mâu thuẫn. Viết một lần, các nơi khác dẫn chiếu tới.

[Thẻ cam bên phải] Mỗi quy tắc có một mã như QT13. Mã này là khóa để truy vết: chú thích trong mã nguồn và tên test đều nhắc tới nó.

**Chuyển:** Trong 17 quy tắc, có một quy tắc ảnh hưởng tới mô hình nhiều nhất.

---

## Slide 6 · Ô đỗ ô tô được chia thành ba nhóm

*Khoảng 50 giây*

Đây là quyết định phân tích quan trọng nhất, quy tắc QT2.

Vấn đề là: hệ thống không biết khi nào khách vãng lai rời bãi. Nếu mọi người dùng chung các ô, thì khi một người đặt chỗ trước cho 9 giờ, hệ thống không thể hứa rằng lúc 9 giờ sẽ còn chỗ, vì có thể khách vãng lai đã lấp hết.

**Đi theo sơ đồ:**

1. [Thanh ngang, đọc từ trái sang phải] Vì vậy ô đỗ ô tô được chia thành ba nhóm: 60% cho vãng lai, 20% cho đặt trước, 20% cho vé tháng.
2. Hệ quả: mọi câu hỏi "còn chỗ không" đều phải hỏi theo nhóm. Quyết định này xuất hiện trên biểu đồ lớp dưới dạng thuộc tính nhóm ô của lớp ODo.
3. [Dòng chữ nhỏ dưới thanh] Tỷ lệ 60/20/20 là giá trị tạm, cấu hình được, vì đặc tả chưa chốt với bãi khảo sát.

**Chuyển:** Có tác nhân và quy tắc, nhóm xây biểu đồ use case.

---

## Slide 7 · 15 use case và hai loại quan hệ giữa chúng

*Khoảng 1 phút 30 giây*

**Đi theo sơ đồ use case** (hình bên trái):

1. [Khung lớn] Khung chữ nhật là ranh giới hệ thống. 15 hình elip bên trong là 15 use case, sắp thành ba cột.
2. [Hình người bên trái, phía trên] Tài xế nối với cột trái và cột giữa: đặt chỗ, hủy đặt chỗ, xem chỗ trống, đăng ký và gia hạn vé tháng, xe vào bãi, xe ra bãi, thanh toán.
3. [Hình người bên trái, phía dưới] Nhân viên làm thay tài xế việc đăng ký, gia hạn vé tháng, đổi biển số vé tháng, và xử lý sự cố tại cổng UC12.
4. [Hình người bên phải] Quản lý nối với cột phải: khóa vé tháng, quản lý khu vực và ô đỗ, cấu hình giá, xem báo cáo.
5. [Hình người góc trên bên phải] Bộ định thời chỉ nối với một use case: UC03 Xử lý đặt chỗ quá hạn.
6. [Hai ô màu ở trên và dưới khung] Cổng thanh toán nối với UC10. Camera, cảm biến và barrier nối với UC08 Xe vào và UC09 Xe ra.

Phần đáng chú ý nhất là các đường nét đứt, đó là quan hệ giữa các use case. Ký hiệu trong ngoặc kép như «include», «extend» là stereotype của UML.

7. [Ba đường nét đứt cùng đi vào UC10 Thanh toán] Quan hệ **include** đi từ UC01 Đặt chỗ, UC04 Đăng ký vé tháng, UC05 Gia hạn vé tháng tới UC10 Thanh toán. Include nghĩa là bước con *luôn* xảy ra: đặt chỗ thì luôn phải đặt cọc, mua vé tháng thì luôn phải trả tiền. Mũi tên đi từ use case gốc tới use case được bao gồm.
8. [Đường nét đứt từ UC10 đi vòng xuống UC09] Quan hệ **extend** từ UC10 tới UC09 Xe ra bãi. Extend nghĩa là bước con *chỉ đôi khi* xảy ra: khi xe ra, chỉ phải thanh toán nếu còn tiền phải trả. Người có vé tháng, hoặc đã trả trước, thì không. Chú ý chiều mũi tên ngược với include: mũi tên đi từ use case mở rộng tới use case gốc.
9. [Hai đường nét đứt từ UC12] UC12 Xử lý sự cố mở rộng cả UC08 Xe vào và UC09 Xe ra, vì sự cố chỉ xảy ra khi có vấn đề, như mất vé hay biển số không khớp.

[Ba thẻ bên phải] Ba thẻ bên phải tóm tắt đúng ba nhóm quan hệ vừa nói. Ở phần thiết kế, hai loại quan hệ này sẽ trở thành chiều gọi giữa các lớp điều khiển.

**Chuyển:** Mỗi use case quan trọng được đặc tả chi tiết. Em lấy ví dụ UC09.

---

## Slide 8 · Đặc tả use case: ví dụ UC09 Xe ra bãi

*Khoảng 1 phút*

Năm use case quan trọng nhất được đặc tả đầy đủ: tiền điều kiện, hậu điều kiện, quy tắc liên quan, luồng chính và ngoại lệ.

**Đi theo luồng:**

1. [Cột trái, đọc từ trên xuống] Luồng chính có bảy bước. Camera gửi biển số. Hệ thống tìm lượt gửi chưa hoàn tất của xe đó. Tài xế quét vé QR, hệ thống đối chiếu với biển số. Hệ thống tính phí, trừ tiền cọc và các khoản đã trả. Nếu còn tiền thì chuyển sang thanh toán, tức UC10. Thanh toán xong thì mở barrier. Camera xác nhận xe đã qua cổng thì lượt gửi hoàn tất.
2. [Cột phải] Các ngoại lệ mang số của bước gốc. "3a" là ngoại lệ của bước 3: vé không khớp biển số thì barrier giữ đóng và chuyển sang xử lý sự cố. "4a", "4b", "4c" là ba nhánh của bước 4 tính phí: đã trả trước và còn trong 15 phút thì đi thẳng tới bước 6; vé tháng còn hiệu lực thì phí bằng 0; tiền cọc lớn hơn phí thì hoàn phần dư.
3. [Ngoại lệ 6a] Nhánh "6a": đã trả tiền mà barrier không mở, thì nhân viên mở thủ công và không thu thêm.

[Thẻ cam dưới cùng] Lý do nhóm đánh số kỹ như vậy: số bước là địa chỉ của yêu cầu. Trong mã nguồn có chú thích "UC09 bước 6", và test nghiệm thu dùng lại đúng số đó. Nhờ vậy truy vết được tới từng nhánh.

**Chuyển:** Từ đặc tả bằng lời, nhóm chuyển sang mô hình phân tích, bắt đầu bằng biểu đồ lớp.

---

## Slide 9 · Biểu đồ lớp mức phân tích

*Khoảng 1 phút 30 giây*

Biểu đồ lớp mức phân tích chỉ có thuộc tính và thao tác có ý nghĩa nghiệp vụ, chưa có kiểu dữ liệu.

**Đi theo sơ đồ:** nên đọc từ lớp trung tâm ra ngoài, không đọc từ góc trái.

1. [Lớp LuotGui ở giữa hình] Lớp trung tâm là LuotGui, lượt gửi xe. Mỗi lần một xe vào bãi tạo ra một lượt gửi, với thời điểm vào, thời điểm ra, mã vé QR, trạng thái, và hai thao tác tính phí và hoàn tất.
2. [Đi sang trái, tới PhuongTien] Lượt gửi gắn với một phương tiện. Một phương tiện có nhiều lượt gửi, nhiều đặt chỗ, nhiều vé tháng. Phương tiện có thể thuộc về một tài xế.
3. [Đi lên trên, tới DatCho, và sang trái, tới VeThang] Lượt gửi có thể đến từ một đặt chỗ hoặc dùng một vé tháng. Đó là các quan hệ 0..1, vì khách vãng lai không có cả hai.
4. [Đi sang phải, tới ODo và BangGia] Lượt gửi được gán vào một ô đỗ, và áp dụng một bảng giá.
5. [Góc trên bên phải: BaiDo, KhuVuc, ODo] Hình thoi đặc là quan hệ hợp thành: bãi đỗ gồm các khu vực, khu vực gồm các ô đỗ. Dùng hợp thành vì ô đỗ không tồn tại ngoài khu vực. Còn đặt chỗ, lượt gửi thì có vòng đời riêng nên chỉ là quan hệ kết hợp thường.
6. [Phía dưới: ThanhToan] Thanh toán nối với ba lớp: lượt gửi, đặt chỗ, vé tháng. Ràng buộc là mỗi thanh toán thuộc đúng một trong ba. Đây là cơ sở để về sau thiết kế một phân hệ thanh toán dùng chung.
7. [Phía dưới: SuCo] Sự cố gắn với lượt gửi hoặc thiết bị, và do một nhân viên xử lý.
8. [Hai lớp có chữ «abstract»: NguoiDung, ThietBi] Mũi tên tam giác rỗng là kế thừa. NguoiDung là lớp trừu tượng của tài xế, nhân viên, quản lý. ThietBi là lớp trừu tượng của camera, cảm biến, barrier. Cảm biến nối một-một với ô đỗ mà nó theo dõi.
9. [Lớp BangGia và ChinhSachDatCho] Hai lớp này có thời gian hiệu lực. Nhờ vậy quy tắc QT14, lượt gửi áp dụng bảng giá có hiệu lực lúc xe vào, thể hiện được ngay trên mô hình: quản lý đổi giá thì xe đang gửi vẫn tính theo giá cũ.

**Chuyển:** Biểu đồ lớp cho biết cấu trúc. Để mô tả hành vi theo thời gian, nhóm dùng biểu đồ trạng thái.

---

## Slide 10 · Bảy biểu đồ trạng thái

*Khoảng 45 giây*

[Chỉ vào bảng] Những lớp có vòng đời phức tạp được mô hình bằng biểu đồ trạng thái. Có bảy biểu đồ.

Đọc bảng theo cột:

1. [Cột Nguồn] Bốn dòng đầu là bốn biểu đồ có sẵn trong đặc tả: đặt chỗ, vé tháng, lượt gửi, ô đỗ. Ba dòng cuối ghi "Mới": thanh toán, yêu cầu hoàn tiền, sự cố. Ba biểu đồ này không có trong đặc tả ban đầu, mà phát sinh trong lúc kiểm chứng.
2. [Cột Thay đổi sau kiểm chứng] Cột cuối cho thấy cả bốn biểu đồ gốc đều phải sửa. Mỗi thay đổi có một mã MF, là mã phản hồi cho mô hình.

[Dòng chữ dưới bảng] Một quyết định quan trọng: tên trạng thái và tên sự kiện trên biểu đồ được dùng nguyên văn làm giá trị trong mã. Nhờ vậy máy so được biểu đồ với mã.

**Chuyển:** Em xin đi chi tiết vào biểu đồ quan trọng nhất, biểu đồ của lượt gửi.

---

## Slide 11 · Lượt gửi: vòng đời trung tâm của mô hình

*Khoảng 1 phút 30 giây*

**Đi theo sơ đồ:** đi theo luồng chính trước, rồi mới tới các nhánh phụ.

1. [Chấm đen bên trái] Xe vào bãi, lượt gửi bắt đầu ở trạng thái **Đang gửi**.
2. [Mũi tên từ Đang gửi sang phải] Khi tài xế muốn ra, hoặc trả trước qua ứng dụng, hệ thống tính phí. Có hai ngả:
   - Còn tiền phải trả thì sang **Chờ thanh toán**. Thanh toán thành công thì sang **Đã thanh toán**.
   - Không còn tiền phải trả, ví dụ dùng vé tháng hoặc tiền cọc đã đủ, thì đi thẳng sang **Đã thanh toán**. [Chỉ vào mũi tên vòng phía trên] Đó là mũi tên cong phía trên cùng.
3. [Từ Đã thanh toán sang Hoàn tất] Camera xác nhận xe đã qua cổng thì lượt gửi **Hoàn tất** và kết thúc.

Đó là luồng bình thường. Giờ là hai nhánh phụ.

4. [Mũi tên ngắn từ Đã thanh toán quay về Chờ thanh toán] Mũi tên quay ngược này là quy tắc QT15: đã trả tiền nhưng quá 15 phút mà xe chưa ra, thì có phí phát sinh và lượt gửi quay lại Chờ thanh toán.
5. [Trạng thái Sự cố ở dưới] Ba trạng thái phía trên đều có mũi tên xuống **Sự cố** khi mất vé hoặc biển số không khớp. Đã thanh toán còn có thêm một mũi tên: barrier không mở.
6. [Hai mũi tên đi ra từ Sự cố] Thoát khỏi Sự cố có hai đường: đã xác minh mà còn tiền phải trả thì về Chờ thanh toán; đã xử lý xong, không còn tiền phải trả thì về Đã thanh toán.

[Thẻ cam MF-01] Hai mũi tên tới Sự cố đi từ Chờ thanh toán và Đã thanh toán không có trong đặc tả gốc. Đặc tả chỉ cho phép đi tới Sự cố từ Đang gửi. Nhưng khi tài xế trả trước qua ứng dụng, lượt gửi đã rời Đang gửi trước khi xe tới cổng quét vé. Nếu lúc đó vé không khớp thì mô hình không có đường đi. Đây là phản hồi MF-01.

**Chuyển:** Biểu đồ thứ hai là của đặt chỗ, với một lỗi nhỏ nhưng điển hình.

---

## Slide 12 · Đặt chỗ: một mũi tên đang gộp hai sự kiện

*Khoảng 1 phút*

**Đi theo sơ đồ:**

1. [Chấm đen bên trái] Tài xế tạo đặt chỗ, đặt chỗ ở trạng thái **Chờ đặt cọc**.
2. [Hai mũi tên ra từ Chờ đặt cọc] Hai ngả: đặt cọc thành công thì sang **Đã xác nhận**; quá 10 phút chưa cọc thì **Hết hạn** và kết thúc. Sự kiện "quá 10 phút" do bộ định thời tạo ra, đúng tác nhân thời gian đã nói ở slide 4.
3. [Bốn mũi tên ra từ Đã xác nhận, đọc từ trên xuống] Từ Đã xác nhận có bốn ngả:
   - Xe đúng biển số vào bãi thì **Đã nhận chỗ**.
   - Khách hủy thì **Đã hủy**.
   - Bãi không còn chỗ thì cũng **Đã hủy**.
   - Quá giờ hẹn 30 phút mà xe chưa tới thì **Không đến**.
4. [Các chấm tròn có viền bên phải] Cả bốn trạng thái cuối đều là trạng thái kết thúc.

[Chỉ vào hai mũi tên cùng tới Đã hủy] Lỗi nằm ở đây. Trong đặc tả gốc, hai mũi tên này là một mũi tên duy nhất, nhãn "Khách hủy hoặc bãi không còn chỗ", vì chúng cùng dẫn tới Đã hủy.

[Hai thẻ bên phải] Nhưng khi cài đặt, hành động đi kèm khác nhau. Khách tự hủy thì hoàn cọc theo QT5: hủy trước giờ hẹn một giờ thì được hoàn, muộn hơn thì mất cọc. Còn bãi hết chỗ khi xe tới là lỗi của bãi, nên luôn hoàn toàn bộ cọc.

[Dòng in đậm ở dưới] Bài học: hai sự kiện có hệ quả khác nhau thì phải là hai mũi tên. Đây là MF-05.

**Chuyển:** Biểu đồ trạng thái mô tả một đối tượng. Để thấy các đối tượng phối hợp ra sao, nhóm dùng biểu đồ tuần tự.

---

## Slide 13 · Biểu đồ tuần tự UC01 Đặt chỗ trước

*Khoảng 1 phút 30 giây*

**Đi theo sơ đồ:** đầu tiên đọc hàng tiêu đề, rồi đọc các thông điệp từ trên xuống.

1. [Hàng tiêu đề, từ trái sang phải] Sáu thành phần tham gia: tài xế, giao diện đặt chỗ, điều khiển đặt chỗ, hai lớp thực thể KhuVuc và DatCho, và cổng thanh toán. Ba loại: giao diện và hệ thống ngoài ở rìa, lớp điều khiển ở giữa điều phối, lớp thực thể giữ dữ liệu.
2. [Bốn thông điệp đầu] Tài xế chọn xe, khu vực, khung giờ. Giao diện hỏi điều khiển đặt chỗ kiểm tra khả dụng. Điều khiển hỏi khu vực đếm số chỗ đặt trước còn lại. Khu vực trả về số chỗ.
3. [Khung "alt" thứ nhất] Khung alt là rẽ nhánh. Nhánh "Hết chỗ": hệ thống gợi ý khu vực hoặc giờ khác. Nhánh "Còn chỗ": hệ thống báo phí dự kiến, tiền cọc và chính sách hủy.
4. [Trong nhánh Còn chỗ] Tài xế xác nhận. Điều khiển tạo đặt chỗ ở trạng thái Chờ đặt cọc, đúng trạng thái đầu tiên của biểu đồ slide trước. Rồi điều khiển yêu cầu cổng thanh toán thu cọc, tài xế thanh toán, cổng trả kết quả về.
5. [Khung "alt" thứ hai] Kết quả có ba nhánh. Thành công và còn thời gian giữ chỗ: gọi xacNhan, trả mã đặt chỗ. Thành công nhưng đã hết thời gian giữ chỗ: yêu cầu hoàn tiền. Thất bại: cho phép thử lại.

[Ghi chú màu vàng ở giữa hình] Ghi chú "Kiểm tra lại và giữ chỗ trong một giao dịch" rất quan trọng. Từ lúc hệ thống báo còn chỗ tới lúc tài xế bấm xác nhận có một khoảng thời gian. Nếu hai người cùng nhắm vào chỗ cuối cùng, cả hai đều thấy còn chỗ. Vì vậy lúc tạo đặt chỗ phải kiểm tra lại và giữ chỗ trong cùng một giao dịch, để chỉ một người được. Đây là yêu cầu phi chức năng PCN4 hiện ra ngay trên biểu đồ.

[Thẻ xám bên phải] Cách chia ba loại thành phần này về sau trở thành kiến trúc Boundary–Control–Entity của hệ thống.

**Chuyển:** Đến đây nhóm đã có một mô hình đầy đủ. Câu hỏi tiếp theo là: làm sao biết mô hình này đúng?

---

## Slide 14 · Kiểm chứng mô hình bằng cách cho nó chạy

*Khoảng 1 phút*

Đọc biểu đồ thì rất khó thấy lỗi. Nhóm kiểm chứng bằng cách cho mô hình chạy, qua ba cơ chế.

[Ba thẻ, từ trái sang phải]

1. Đối chiếu biểu đồ trạng thái. Test đọc thẳng biểu đồ trong file đặc tả, rồi so từng mũi tên với bảng chuyển trạng thái trong mã. Chỗ nào khác mà chưa được khai báo thì test thất bại.
2. Chạy tình huống nghiệm thu. 54 test chạy qua các lớp điều khiển, với đồng hồ, thiết bị và cổng thanh toán đều giả lập. Lỗi do các phân hệ phối hợp với nhau lộ ra ở đây.
3. Truy vết yêu cầu. Công cụ quét chú thích và tên test để dựng bảng truy vết. Lần chạy đầu tiên đã tìm ra yêu cầu PCN2 chưa được mã hay test nào nhắc tới.

**Đi theo sơ đồ** (dải mũi tên dưới cùng, từ trái sang phải):

Biểu đồ được chuyển thành mã, với nhãn trùng với biểu đồ. Mã được chạy qua test. Test phát hiện chỗ lệch. Mỗi chỗ lệch được ghi thành một phản hồi MF, và đề xuất sửa lại đặc tả. [Chỉ vào ô cam cuối cùng] Đặc tả sửa xong lại quay về đầu vòng.

**Chuyển:** Ba cơ chế này tìm ra 18 vấn đề.

---

## Slide 15 · 18 chỗ thiếu, mơ hồ hoặc mâu thuẫn

*Khoảng 45 giây*

[Số 18 bên trái] Tổng cộng 18 phản hồi MF. Mỗi phản hồi kèm đề xuất sửa cho đặc tả phiên bản 0.2.

**Đi theo sơ đồ** (bốn thanh, từ trên xuống):

1. Sáu lỗi là biểu đồ trạng thái thiếu hoặc sai, như MF-01 và MF-05 vừa xem.
2. Sáu lỗi là định nghĩa chưa đủ chính xác để cài đặt.
3. [Thanh màu cam] Bốn lỗi về thời gian và phối hợp giữa các phân hệ. Thanh này tô màu khác vì đây là loại đáng chú ý nhất: từng biểu đồ riêng lẻ đều đúng về hình thức, lỗi chỉ hiện ra khi mô hình chạy.
4. Hai lỗi là thiếu lớp hoặc thuộc tính.

**Chuyển:** Em xin phân tích bốn lỗi tiêu biểu, bắt đầu với một lỗi về thời gian.

---

## Slide 16 · MF-13: Bộ định thời luôn đến muộn

*Khoảng 1 phút*

Biểu đồ đặt chỗ vẽ "Quá 10 phút chưa cọc" như một sự kiện xảy ra đúng lúc. Thực tế, bộ định thời chạy theo chu kỳ, nên luôn đến muộn một chút.

**Đi theo sơ đồ** (trục thời gian, từ trái sang phải; mốc giờ là ví dụ):

1. [Chấm đầu] 8 giờ 00, tài xế tạo đặt chỗ, chờ đặt cọc.
2. [Chấm cam] 8 giờ 10, hết 10 phút giữ chỗ. Theo biểu đồ, đặt chỗ phải chuyển sang Hết hạn ngay lúc này.
3. [Chấm cuối] Nhưng phải tới 8 giờ 14 bộ định thời mới chạy. [Chỉ vào đoạn tô cam] Đoạn bốn phút ở giữa là khoảng trễ.

[Ba thẻ cam] Trong khoảng trễ đó có ba hậu quả sai:

- Đặt chỗ đã quá hạn vẫn chiếm chỗ, người khác không đặt được.
- Tiền cọc về trong khoảng này vẫn được xác nhận, trái với UC01.
- Tương tự với vé tháng: quá ngày hết hạn mà vẫn ghi Hiệu lực, nên gia hạn lúc đó bị tính như gia hạn sớm, trái với QT9.

[Thẻ xám dưới cùng] Đề xuất sửa: đối tượng tự kiểm tra điều kiện thời gian ngay lúc được dùng. Bộ định thời chỉ còn nhiệm vụ đưa trạng thái lưu trữ về đúng để hiển thị và báo cáo.

**Chuyển:** Lỗi tiếp theo thuộc loại "định nghĩa chưa đủ để cài đặt".

---

## Slide 17 · MF-14: Số chỗ còn lại của một khung giờ

*Khoảng 1 phút*

Đặc tả UC01 chỉ viết "số chỗ khả dụng giảm 1", mà không nói đếm thế nào khi các đặt chỗ có khung giờ khác nhau.

**Đi theo sơ đồ:**

1. [Câu nhỏ dưới hình] Giả sử khu vực có 2 ô đặt trước.
2. [Hai thanh xanh] Đã có đặt chỗ A từ 8 giờ đến 9 giờ, và đặt chỗ B từ 10 giờ đến 11 giờ. A và B không chồng lên nhau, nên lúc nào cũng có ít nhất một ô trống.
3. [Thanh cam] Một người mới muốn đặt từ 8 giờ đến 11 giờ.
4. [Thẻ xám bên phải] Cách đếm đơn giản nhất là đếm mọi đặt chỗ giao với khung giờ mới. Khung mới giao cả A và B, đếm được 2, bằng số ô, nên báo hết chỗ. Kết quả này sai, vì thực tế lúc nào cũng còn một ô.
5. [Thẻ cam bên phải] Định nghĩa đúng là: số ô đặt trước trừ đi số đặt chỗ chồng nhau nhiều nhất tại một thời điểm bất kỳ. Ở đây nhiều nhất chỉ có 1 đặt chỗ cùng lúc, nên còn 2 trừ 1 bằng 1 chỗ.

[Dòng dưới cùng] Trong mã, số chồng nhau được tính bằng cách quét các mốc bắt đầu và kết thúc theo thứ tự thời gian.

**Chuyển:** Một ví dụ khác cùng loại, lần này về tính phí.

---

## Slide 18 · MF-09: Phí phát sinh, giả định cũ thu tiền hai lần

*Khoảng 1 phút*

Ví dụ này cho thấy một quy tắc nghe hợp lý vẫn có thể sai khi phải tính ra số cụ thể.

**Đi theo ví dụ:**

1. [Cột Ví dụ] Xe vào lúc 8 giờ. Lúc 10 giờ 10, tài xế trả trước qua ứng dụng cho 3 giờ, tức là đã trả tới 11 giờ.
2. [Cột Giả định cũ] Đặc tả cũ hiểu QT15 là: quá 15 phút sau khi trả mà xe chưa ra thì tính một lượt mới, bắt đầu từ 10 giờ 10. Nhưng khoảng 10 giờ 10 tới 11 giờ đã được trả rồi, nên bị thu hai lần.
3. [Khung công thức ở giữa] Nhóm thay giả định đó bằng một công thức duy nhất cho mọi lần tính phí: phí còn phải trả bằng phí cho toàn bộ thời gian gửi, cộng phụ thu, trừ tiền cọc, trừ các khoản đã trả. Vì luôn tính lại trên toàn bộ thời gian rồi trừ phần đã trả, không bao giờ thu hai lần cho cùng một khoảng.

[Dòng dưới cùng] QT15 được viết lại: tới cổng trong 15 phút sau lần trả gần nhất thì phí được tính như lúc trả.

**Chuyển:** Cuối cùng là hai lỗi khó thấy nhất.

---

## Slide 19 · Hai lỗi chỉ lộ ra khi mô hình chạy

*Khoảng 1 phút 15 giây*

[Thẻ trái, MF-17] Lỗi thứ nhất: đặt chỗ thôi chiếm chỗ quá sớm.

Theo biểu đồ đặt chỗ, xe vào bãi thì đặt chỗ sang Đã nhận chỗ, và đó là trạng thái kết thúc. Khi đếm chỗ, hệ thống chỉ đếm những đặt chỗ chưa kết thúc. Vậy là ngay khi xe vào, chỗ đó bị coi là trống, trong khi xe vẫn đang đỗ. Người khác đặt được đúng chỗ đó.

Từng biểu đồ đều đúng. Lỗi chỉ thấy khi phân hệ đặt chỗ và phân hệ ra vào chạy chung. Cách sửa: Đã nhận chỗ vẫn tính là chiếm chỗ cho tới giờ đi dự kiến.

[Thẻ phải, MF-18] Lỗi thứ hai: xe đỗ sai ô.

Đặc tả UC08 viết: khi xe đỗ sai ô, ô thực tế chuyển sang Có xe, còn ô đã gán trở về Trống, như thể hai việc xảy ra cùng lúc. Nhưng nhớ lại slide 4: cảm biến chỉ biết ô có xe, không biết đó là xe nào. Khi một ô lạ báo có xe, hệ thống không biết đó là xe đỗ sai hay một xe khác.

Cách sửa: tách thành hai bước. Ô thực tế chuyển sang Có xe ngay. Nhân viên xác nhận xe nào đỗ sai, rồi ô đã gán mới trở về Trống.

Bài học: yêu cầu được viết theo góc nhìn người dùng, nhưng đòi hỏi thông tin mà tác nhân không cung cấp. Đây là lý do từ đầu nhóm ghi rõ mỗi thiết bị biết gì.

**Chuyển:** Mô hình đã kiểm chứng được dùng để thiết kế kiến trúc.

---

## Slide 20 · Mô hình phân tích quyết định kiến trúc

*Khoảng 1 phút*

Phần thiết kế không bắt đầu từ số không, mà đi thẳng từ mô hình phân tích.

**Đi theo sơ đồ gói** (hình bên trái), đọc từ trên xuống:

1. [Ô xám trên cùng] Hai chương trình chạy: chương trình demo và công cụ kiểm tra mô hình.
2. [Khung vàng bên trái] Nhóm Boundary: các interface ra bên ngoài như đồng hồ, cổng thanh toán, thiết bị cổng, và gói sim chứa bản giả lập của chúng.
3. [Khung xanh ở giữa] Nhóm Control: một lớp điều khiển cho mỗi nhóm use case, như điều khiển đặt chỗ, vé tháng, ra vào, thanh toán, sự cố.
4. [Ô bên phải] Gói repository lưu dữ liệu, có khóa theo tên.
5. [Khung xanh lá dưới cùng] Nhóm Entity: mỗi lớp thực thể một gói, và gói fsm là máy trạng thái dùng chung.
6. [Chỉ theo các mũi tên] Để ý chiều mũi tên: mọi mũi tên đều hướng xuống Entity. Control dùng Boundary, Repository và Entity; Entity không phụ thuộc vào ai, ngoài máy trạng thái. Đây là quy tắc phụ thuộc mà công cụ kiểm tra tự động.

[Bảng bên phải, đọc từng dòng] Bảng cho thấy mỗi khái niệm phân tích trở thành gì:

- Ba loại thành phần trên biểu đồ tuần tự trở thành ba nhóm gói Boundary, Control, Entity.
- Biểu đồ trạng thái trở thành máy trạng thái: trạng thái của thực thể chỉ đổi được qua máy trạng thái.
- Quan hệ include, extend trở thành chiều gọi giữa các lớp điều khiển.
- Ghi chú về đặt chỗ đồng thời trên UC01 trở thành một khóa theo khu vực.

**Chuyển:** Để mô hình và mã không lệch nhau theo thời gian, nhóm có một công cụ kiểm tra.

---

## Slide 21 · Mô hình và mã không được phép lệch nhau

*Khoảng 1 phút*

**Đi theo sơ đồ** (màn hình bên trái, từ trên xuống):

1. [Dòng lệnh đầu tiên] Một lệnh duy nhất chạy ba kiểm tra.
2. [Nhóm "Biểu đồ trạng thái"] Mỗi biểu đồ trong đặc tả được so với mã. Kết quả OK, kèm số chỗ lệch đã khai báo, mỗi chỗ ứng với một phản hồi MF. Dòng cuối của nhóm gộp ba biểu đồ mới.
3. [Nhóm "Truy vết yêu cầu"] 52 yêu cầu đều có mã, có test, hoặc được khai báo là ngoài phạm vi.
4. [Nhóm "Kiến trúc BCE"] 24 gói đều tuân theo quy tắc phụ thuộc vừa nói ở slide trước.

Nếu ai đó sửa biểu đồ mà không sửa mã, hoặc ngược lại, lệnh này báo lỗi.

[Bảng bên phải] Bảng truy vết: 17 quy tắc đều có mã và test. Tiêu chí nghiệm thu ít có chú thích trong mã vì chúng được kiểm chứng chủ yếu bằng test, nên cột "Có test" mới là cột quan trọng. Phần còn lại được khai báo là chỉ thiết kế, chưa cài đặt.

**Chuyển:** Em xin tóm tắt lại những gì nhóm rút ra.

---

## Slide 22 · Đúng về hình thức nhưng vẫn sai khi chạy

*Khoảng 1 phút*

Các lỗi khó nhất mà nhóm tìm thấy đều có chung một đặc điểm: biểu đồ đúng về hình thức, nhưng sai khi chạy. Chúng rơi vào ba nhóm.

[Ba thẻ, từ trái sang phải]

1. Sự kiện được coi là tức thời. Biểu đồ ngầm giả định bộ định thời chạy đúng lúc, như MF-13.
2. Định nghĩa chưa đủ để cài đặt. Đếm chỗ, tính phí nghe rất rõ ràng cho tới khi phải ra một con số cụ thể, như MF-09 và MF-14.
3. Đòi thông tin mà tác nhân không có, như MF-18: cảm biến không biết xe nào đang đỗ.

[Thẻ cam dưới cùng] Bài học chính: dùng đúng nhãn của biểu đồ làm giá trị trong mã. Khi đó biểu đồ không còn chỉ là tài liệu đi kèm, mà trở thành thứ kiểm tra được.

Hướng tiếp theo của nhóm là cập nhật đặc tả lên phiên bản 0.2 theo 18 phản hồi, và chốt các giá trị tạm như tỷ lệ 60/20/20.

---

## Slide 23 · Cảm ơn và hỏi đáp

*Khoảng 15 giây*

Phần trình bày của nhóm em đến đây là hết. Em cảm ơn thầy cô và các bạn đã lắng nghe. Nhóm rất mong nhận được câu hỏi và góp ý.

[Nếu được hỏi về chi tiết thiết kế] Có thể mở báo cáo: chương 5 có biểu đồ lớp và tuần tự mức thiết kế, biểu đồ triển khai và bảng 18 quyết định thiết kế.

---

## Phụ lục · Câu hỏi có thể gặp

**«include» và «extend» khác nhau thế nào? Sao mũi tên lại ngược chiều?**
Include là bước con luôn xảy ra; use case gốc không hoàn thành được nếu thiếu nó, nên mũi tên đi từ gốc tới use case được bao gồm. Extend là bước con chỉ xảy ra khi có điều kiện; use case gốc vẫn đầy đủ khi không có nó, nên mũi tên đi từ use case mở rộng tới use case gốc. Ví dụ: đặt chỗ luôn cần thanh toán (include), xe ra chỉ đôi khi cần thanh toán (extend).

**Vì sao không có use case "Đăng nhập"?**
Đăng nhập và đăng ký xe là tiền điều kiện của các use case khác, không mang lại kết quả nghiệp vụ riêng cho tác nhân, nên nhóm không tách thành use case.

**Vì sao chọn hợp thành giữa KhuVuc và ODo, nhưng chỉ kết hợp giữa ODo và LuotGui?**
Dựa trên vòng đời. Ô đỗ không tồn tại ngoài khu vực: xóa khu vực thì ô đỗ cũng mất. Lượt gửi thì có vòng đời riêng: ô đỗ có thể bảo trì hay đổi nhóm mà lịch sử lượt gửi vẫn còn.

**Vì sao coi bộ định thời là tác nhân, nó đâu phải người dùng?**
Tác nhân là bất cứ thứ gì bên ngoài hệ thống tạo ra sự kiện làm hệ thống phản ứng. "Hết 10 phút giữ chỗ" là một sự kiện như vậy. Coi nó là tác nhân thì các xử lý quá hạn có use case riêng (UC03) và có chỗ trên biểu đồ.

**Nếu không viết mã thì có tìm ra 18 lỗi này không?**
Một số lỗi có thể tìm được khi đọc kỹ, như MF-05. Nhưng bốn lỗi về thời gian và phối hợp, như MF-13, MF-17, MF-18, chỉ hiện ra khi các phân hệ chạy chung trên cùng dữ liệu. Mã ở đây đóng vai trò công cụ kiểm chứng mô hình, không phải sản phẩm cuối.

**Mã nguồn đã hoàn chỉnh chưa?**
Chưa, và đó là chủ ý. Mã cài đặt các luồng chính đủ để kiểm chứng mô hình. Phần còn lại được khai báo rõ là chỉ thiết kế, công cụ truy vết theo dõi được phần nào chưa cài đặt.

**Tỷ lệ 60/20/20 lấy từ đâu?**
Đây là giá trị tạm, cấu hình được, đặc tả ghi rõ là chưa chốt với bãi khảo sát. Mô hình chỉ cần biết có ba nhóm và mọi phép đếm theo nhóm; tỷ lệ cụ thể không làm thay đổi mô hình.
