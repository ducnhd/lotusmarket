---
title: "Dòng tiền VN30 nghiêng bán hôm nay 11/12 — regime nào đang dẫn dắt?"
date: 2026-12-11
topic: flow
---

## Áp lực bán phủ kín VN30+HNX30 — dữ liệu nói gì về 60 ngày tới?

Phiên hôm nay, buy-pressure đo trên rổ tổng hợp VN30 và HNX30 chỉ còn 24.1% — ngưỡng mà hệ thống phân loại thẳng là **"bán mạnh"**. Con số này không phải cảm tính; nó là tỉ lệ dòng tiền mua thực sự so với toàn bộ thanh khoản khớp lệnh nội tổng. Câu hỏi đặt ra: lịch sử 9 năm từng ghi nhận những phiên tương tự, và thị trường đã đi về đâu sau đó?

---

### ① Chuyện gì đang xảy ra

Buy-pressure 24.1% nghĩa là cứ 100 đồng thanh khoản được khớp, chưa đến 25 đồng đến từ phía mua chủ động. Phần còn lại — hơn 75 đồng — là áp lực xả hàng. Đây không phải thị trường đứng yên chờ đợi; đây là thị trường đang bị bán.

Tín hiệu này xuất hiện đồng thời trên cả VN30 (bluechip HOSE) lẫn HNX30 (bluechip Hà Nội), tức là áp lực không khu trú ở một sàn hay một nhóm ngành — nó lan rộng. Khi buy-pressure của **toàn bộ rổ đầu ngành** cùng lúc xuống vùng 24%, thị trường đang phát đi tín hiệu regime rõ ràng.

---

### ② Vì sao điều này đáng chú ý

Hệ thống Lotus AI phân loại trạng thái thị trường theo **regime** — không phải theo cảm giác hay tin tức. Dựa trên bộ dữ liệu 9 năm, hai chế độ chính được xác định: **STABLE** (thị trường đi ngang/tăng bình thường) và **CRISIS** (áp lực bán kéo dài, biến động tăng cao).

Phiên hôm nay với buy-pressure ở mức 24.1% đẩy tín hiệu vào vùng **CRISIS regime**. Đây không phải nhãn bi quan được gán tùy tiện — đây là output của mô hình phân loại định lượng, dựa trên phân phối lịch sử của chính chỉ số buy-pressure này.

---

### ③ Cohort lịch sử tương tự đã đi tiếp ra sao

Đây là phần thú vị nhất, và cũng là nơi nhiều người bị bất ngờ.

Trong **9 năm dữ liệu**, khi thị trường rơi vào regime CRISIS — tức áp lực bán áp đảo tương tự hôm nay — forward return trung bình sau **60 ngày** là **+8.53%**, với tỉ lệ thắng **67%** (tức 2 trong 3 trường hợp, thị trường hồi phục dương sau 60 ngày).

Ngược lại, khi thị trường ở chế độ STABLE bình thường, forward return 60 ngày chỉ là **+3.20%**, với tỉ lệ thắng **48%** — thấp hơn cả baseline lịch sử toàn bộ giai đoạn (**+4.75%**).

Nói thẳng từ data: **CRISIS regime có return kỳ vọng cao hơn gấp đôi so với STABLE**, và tỉ lệ thắng vượt 50% một cách đáng kể. Nghịch lý này không phải ngẫu nhiên — nó phản ánh một nguyên lý cũ: thị trường thường trả phần bù rủi ro cao nhất đúng vào lúc áp lực bán đạt đỉnh, khi tâm lý bi quan nhất.

Điều đó **không** có nghĩa là thị trường sẽ tăng ngay ngày mai. 60 ngày là khung thời gian trung hạn; con đường đi đến đó có thể tiếp tục giảm thêm trước khi hồi. Tỉ lệ thắng 67% cũng đồng nghĩa 33% còn lại là các trường hợp thị trường vẫn âm sau 60 ngày — không nên bỏ qua.

---

### ④ Cần theo dõi gì trong những phiên tới

Ba tín hiệu đáng quan sát để xác nhận (hoặc bác bỏ) kịch bản hồi phục theo cohort lịch sử:

**Buy-pressure có tạo đáy không?** Nếu buy-pressure tiếp tục trượt xuống dưới 20%, áp lực bán còn gia tăng. Nếu nó bắt đầu phục hồi dần lên 30–35%, đó là dấu hiệu dòng tiền mua đang quay lại.

**Độ đồng thuận giữa VN30 và HNX30.** Hiện tại cả hai đều bán mạnh đồng thời — một tín hiệu CRISIS "sạch". Nếu HNX30 phục hồi buy-pressure trước VN30 (hoặc ngược lại), thị trường đang phân hóa, và cohort CRISIS đơn thuần có thể không còn áp dụng được.

**Khung 60 ngày bắt đầu tính từ hôm nay.** Đây là window mà dữ liệu lịch sử cho thấy cohort CRISIS thể hiện alpha +8.53%. Mọi diễn biến trong window này đều là signal, không phải noise.

---

### Verify reproducible

Dữ liệu và mô hình regime classification có thể tự kiểm tra:

```bash
pip install lotusmarket
```

```python
from lotusmarket import flow, regime

bp = flow.buy_pressure(tickers=["VN30", "HNX30"], date="today")
r  = regime.classify(bp)
cohort = regime.cohort_returns(r, forward_days=60, lookback_years=9)
print(cohort)
```

Hoặc xem thêm tại [github.com/ducnhd/lotusmarket](https://github.com/ducnhd/lotusmarket). 📊

---

*Bài viết phân tích dữ liệu định lượng thuần túy. Không phải lời khuyên đầu tư.*
