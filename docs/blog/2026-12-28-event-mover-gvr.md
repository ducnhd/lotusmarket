---
title: "GVR giảm 5.6% hôm nay 28/12 — cohort lịch sử nói gì?"
date: 2026-12-28
topic: mover
---

## GVR chạm vùng oversold RSI 28 — lịch sử 1,755 phiên nói gì tiếp theo?

Hôm nay GVR đóng cửa ở 23.700 VND, giảm 5,58% chỉ trong một phiên — mức giảm đủ để khiến không ít nhà đầu tư giật mình. RSI(14) rơi xuống 28,1, chính thức lọt vào vùng oversold. Câu hỏi đặt ra: khi một cổ phiếu rơi mạnh với tín hiệu kỹ thuật như vậy, lịch sử thực sự đã phản ứng thế nào trong 60 phiên tiếp theo?

---

### ① Chuyện gì đã xảy ra hôm nay

Phiên hôm nay của GVR nổi bật ở hai điểm bất thường.

**Thứ nhất, áp lực bán rất mạnh.** Mức giảm 5,58% trong một phiên không phải con số nhỏ với một cổ phiếu thuộc nhóm vốn hóa lớn như GVR. Giá đóng cửa về 23.700 VND, mở ra câu hỏi về việc lực cầu ở đâu khi thị trường chốt phiên.

**Thứ hai, thanh khoản bốc hơi.** Volume hôm nay chỉ đạt 112.320 cổ phiếu — bằng 0,1× MA20 volume. Đây là tín hiệu đáng chú ý: giá giảm mạnh nhưng lực bán lại rất mỏng. Trong phân tích kỹ thuật, một đợt giảm giá trên nền volume thấp thường phản ánh sự vắng mặt của người mua hơn là làn sóng bán tháo có tổ chức. Người bán không nhiều, nhưng người mua còn ít hơn.

**Thứ ba, RSI(14) = 28,1.** Chỉ số này nằm dưới ngưỡng 30 — vùng mà giới phân tích kỹ thuật xem là oversold. Kết hợp với MA trend đang "mixed" (không rõ xu hướng), GVR đang ở một điểm kỹ thuật khá căng thẳng.

---

### ② Vì sao áp lực lại xuất hiện?

Data không cung cấp thông tin cụ thể về tin tức nội tại GVR hôm nay, nhưng bức tranh kỹ thuật nói lên một số điều.

MA trend được mô tả là "mixed" — tức là các đường trung bình động đang xung đột nhau, không hỗ trợ rõ ràng cho bên mua lẫn bên bán. Khi trend không có định hướng rõ, một cú giảm mạnh kèm volume thấp thường phản ánh trạng thái **lưỡng lự của dòng tiền** hơn là một xu hướng bán có chủ đích.

Ngành cao su thiên nhiên — lĩnh vực cốt lõi của GVR — thường nhạy cảm với biến động giá hàng hóa toàn cầu và tỷ giá. Một phiên giảm 5,58% trên nền volume bằng 1/10 trung bình 20 phiên có thể là dấu hiệu của việc thị trường đang "chờ đợi" một catalyst rõ ràng hơn thay vì phân phối thực sự.

---

### ③ Cohort lịch sử 1.755 phiên nói gì

Đây là phần data thực sự đáng đọc kỹ.

Lotus AI đã quét toàn bộ lịch sử dữ liệu và xác định **1.755 phiên** có cùng đặc điểm: RSI(14) dưới 30 — tức là vùng oversold tương tự GVR hôm nay. Kết quả forward 60 phiên của cohort này:

- **Lợi nhuận trung bình: +6,32%**
- **Tỷ lệ thắng: 60%**
- **Edge so với baseline: +1,57%**

Nói thẳng từ data: trong 6 lần 10, khi một cổ phiếu chạm RSI dưới 30, giá sau 60 phiên cao hơn thời điểm tín hiệu xuất hiện. Edge +1,57% cho thấy cohort này vượt trội so với mức trung bình thị trường, không phải chỉ do may mắn thống kê.

Tất nhiên, 4 lần trong 10 lịch sử không thuận — điều đó có nghĩa là tín hiệu oversold **không phải bảo đảm**, mà là một **lợi thế xác suất** có thể đo lường được. Đây là sự khác biệt quan trọng giữa phân tích định lượng và nhận định cảm tính.

---

### ④ Cần theo dõi gì trong những phiên tới

Dựa trên data hiện tại, có ba yếu tố đáng quan sát:

**Volume phục hồi hay không.** Nếu các phiên tiếp theo volume bắt đầu quay về gần MA20, đó là dấu hiệu dòng tiền đang quay lại quan tâm đến GVR ở vùng giá này.

**RSI có tiếp tục lao dốc hay bắt đầu phân kỳ.** RSI ở 28,1 đã rất thấp. Nếu giá tiếp tục giảm nhưng RSI không lập đáy mới, đó là tín hiệu phân kỳ dương — một trong những tín hiệu kỹ thuật đáng tin cậy nhất.

**MA trend có hội tụ không.** Hiện tại MA đang "mixed". Khi các đường MA bắt đầu xếp hàng theo một chiều, hướng di chuyển của GVR sẽ rõ ràng hơn nhiều.

---

### Verify reproducible 🔍

Toàn bộ cohort analysis trên có thể tái hiện bằng [lotusmarket](https://github.com/ducnhd/lotusmarket):

```bash
pip install lotusmarket
```

```python
from lotusmarket import backtest
result = backtest.cohort("GVR", signal="RSI_below_30", forward_days=60)
print(result.summary())
```

Hoặc dùng CLI:

```bash
lmcli cohort --ticker GVR --signal rsi_oversold --fwd 60
```

---

> **Disclaimer:** Bài viết này chỉ mang tính chất phân tích dữ liệu và thông tin tham khảo — không phải lời khuyên đầu tư. Mọi quyết định giao dịch thuộc trách nhiệm cá nhân của nhà đầu tư.
