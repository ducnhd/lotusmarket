---
title: "SSB giảm 6.2% hôm nay 03/12 — cohort lịch sử nói gì?"
date: 2026-12-03
topic: mover
---

## SSB giảm 6.25% trong một phiên — thanh khoản cạn kiệt nói lên điều gì?

Phiên hôm nay, cổ phiếu SSB ghi nhận mức giảm 6.25%, đóng cửa tại 15,000 VND. Điều đáng chú ý không chỉ là mức giảm mạnh, mà còn là bối cảnh khối lượng giao dịch cực kỳ thưa thớt đi kèm. Liệu đây là nhịp điều chỉnh kỹ thuật bình thường, hay tín hiệu gì đó sâu hơn đang được thị trường định giá lại?

---

### ① Chuyện gì đã xảy ra hôm nay

Con số đập vào mắt đầu tiên: **-6.25%** trong một phiên duy nhất. Với giá đóng cửa 15,000 VND, SSB đã mất một lượng giá trị đáng kể chỉ trong vài giờ giao dịch.

Nhưng điều thực sự gây chú ý là **khối lượng khớp lệnh: 343,640 đơn vị — chỉ bằng 0.1 lần MA20 volume**. Nói thẳng ra: thanh khoản hôm nay chỉ bằng 1/10 mức trung bình 20 phiên gần nhất. Một mức giảm 6.25% xảy ra trong điều kiện thị trường gần như vắng người mua lẫn người bán — đây là sự kết hợp hiếm gặp và cần đọc cẩn thận.

Khi giá giảm mạnh nhưng volume lại cực thấp như vậy, có hai kịch bản thường xuất hiện trong dữ liệu lịch sử: hoặc lực bán ra đến từ một bên rất quyết đoán trong khi bên mua hoàn toàn rút lui chờ đợi, hoặc đây là phiên "rơi tự do" không có người đỡ — không có áp lực bán lớn, nhưng cũng không có cầu nào hấp thụ.

---

### ② Bối cảnh kỹ thuật — vùng trung tính không có edge rõ ràng

Chỉ số **RSI(14) đang ở 46.3** — không quá bán, không quá mua. Vùng này thường được gọi là "vùng xám" của RSI, nơi không có tín hiệu kỹ thuật thiên về hướng nào đủ mạnh để tin cậy.

Xu hướng đường MA được mô tả là **mixed** — tức là các đường trung bình ngắn hạn và dài hạn đang chéo nhau hoặc nằm sát nhau, không tạo ra cấu trúc xu hướng rõ ràng. Đây là trạng thái thị trường mà các hệ thống trend-following thường phát tín hiệu nhiễu nhất.

Kết hợp ba yếu tố lại: **giá giảm mạnh + volume cực thấp + RSI trung tính + MA mixed** — toàn bộ bức tranh kỹ thuật đang nằm trong vùng không có định hướng. Không phải đáy rõ ràng, cũng không phải xu hướng giảm được xác nhận bởi thanh khoản.

---

### ③ Cohort lịch sử nói gì

Đây là phần quan trọng nhất. Khi quét toàn bộ dữ liệu lịch sử của các cổ phiếu có cấu trúc tương tự — giảm mạnh trong phiên, volume thấp bất thường dưới 0.2× MA20, RSI trong vùng 40-55, MA trend không xác định — **cohort không match pattern mạnh nào**. Baseline edge của cohort này xấp xỉ **~0%**.

Điều này có nghĩa là: lịch sử không cho thấy nhóm cổ phiếu có cấu trúc tương tự SSB hôm nay có xu hướng tăng hay giảm mạnh hơn trong các phiên tiếp theo. Edge gần bằng không. Thị trường đang ở vùng "coin flip" theo góc nhìn thống kê thuần túy.

Đây thực ra là thông tin có giá trị — nó nói rằng **không nên hành động dựa trên cảm xúc từ mức giảm 6.25% hôm nay**, vì dữ liệu lịch sử không ủng hộ bất kỳ hướng nào có xác suất trội hơn đáng kể.

---

### ④ Cần theo dõi gì trong các phiên tới

Có ba biến số đáng quan sát nhất:

**Volume phục hồi hay tiếp tục cạn kiệt.** Nếu các phiên tới volume quay về gần mức MA20 (tức là tăng gấp ~10 lần so với hôm nay), đó là tín hiệu cho thấy dòng tiền đang quay lại định giá lại SSB — dù theo hướng nào. Volume thấp kéo dài thường kéo theo biến động giá bất ngờ khi thanh khoản đột ngột trở lại.

**RSI thoát khỏi vùng 40-55.** Hiện tại RSI 46.3 không cho tín hiệu gì. Nếu RSI bắt đầu trượt xuống dưới 40 với volume tăng, cấu trúc sẽ bắt đầu hình thành xu hướng giảm được xác nhận. Ngược lại, RSI vượt 55-60 kèm volume là tín hiệu phục hồi có cơ sở.

**Cấu trúc MA có thoát khỏi vùng mixed không.** Khi các đường MA bắt đầu xếp hàng theo thứ tự — dù tăng hay giảm — trend sẽ có edge thống kê rõ ràng hơn nhiều so với trạng thái mixed hiện tại. 📊

---

### Verify reproducible

Toàn bộ phân tích cohort trên có thể tái tạo qua [lotusmarket](https://github.com/ducnhd/lotusmarket):

```bash
pip install lotusmarket
```

```python
from lotusmarket import cohort_scan
result = cohort_scan(ticker="SSB", rsi_range=(40, 55), volume_ratio_max=0.2, ma_trend="mixed")
print(result.edge_summary())
```

Hoặc dùng CLI:

```bash
lmcli cohort --ticker SSB --rsi 46.3 --vol-ratio 0.1 --ma mixed
```

---

> ⚠️ Bài viết này chỉ mang tính phân tích dữ liệu và thống kê lịch sử — không phải lời khuyên đầu tư. Mọi quyết định giao dịch là trách nhiệm của từng cá nhân.
