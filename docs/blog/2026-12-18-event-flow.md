---
title: "Dòng tiền VN30 nghiêng bán hôm nay 18/12 — regime nào đang dẫn dắt?"
date: 2026-12-18
topic: flow
---

## Áp lực bán phủ kín VN30+HNX30 — dữ liệu nói gì về 60 ngày tới?

Hôm nay dòng tiền nội tổng của rổ VN30 và HNX30 ghi nhận chỉ số buy-pressure ở mức **29.1%** — tức là chưa đến một phần ba lực mua so với lực bán. Thị trường đang trong trạng thái bán mạnh rõ rệt. Câu hỏi đặt ra từ dữ liệu: liệu đây là tín hiệu để lo ngại hay lịch sử từng thưởng cho những ai kiên nhẫn trong đúng hoàn cảnh này?

---

### ① Chuyện gì đang xảy ra

Buy-pressure 29.1% không phải con số bình thường. Để đặt vào ngữ cảnh: một thị trường cân bằng thường dao động quanh 45–55%. Xuống đến vùng dưới 30% nghĩa là lực bán đang áp đảo gần như hoàn toàn — người bán không chỉ nhiều hơn mà còn *hung hăng hơn*, sẵn sàng bán ở bất kỳ mức giá nào.

Điều này xảy ra trên cả hai rổ lớn nhất sàn — VN30 (đại diện blue-chip HOSE) và HNX30 (blue-chip Hà Nội) — tức là áp lực không khu trú ở một nhóm ngành hay một sàn riêng lẻ. Đây là hiện tượng có tính đồng bộ, lan rộng.

---

### ② Vì sao áp lực bán lại đồng loạt như vậy

Dữ liệu không ghi nhận một sự kiện đơn lẻ nào làm nguyên nhân, nhưng bức tranh dòng tiền cho thấy rõ: thị trường đang trong **regime CRISIS** theo phân loại của mô hình cohort. Regime này được xác định dựa trên tập hợp các tín hiệu kỹ thuật và thanh khoản — không phải nhãn chủ quan.

Trong 9 năm dữ liệu lịch sử, những phiên mà thị trường rơi vào regime CRISIS thường đi kèm đúng kiểu áp lực bán này: nhà đầu tư ngắn hạn cắt lỗ, margin call kéo theo margin call, và thanh khoản tạm thời co cụm vào nhóm cổ phiếu "an toàn tương đối". Buy-pressure sụt về dưới 30% là biểu hiện điển hình của giai đoạn đó.

---

### ③ Lịch sử các cohort tương tự đã đi về đâu

Đây là phần data nói thẳng nhất.

Trong 9 năm dữ liệu được mô hình hóa, có hai regime chính:

| Regime | Tỷ suất sinh lời 60 ngày tiếp theo | Tỷ lệ thắng |
|---|---|---|
| **CRISIS** | **+8.53%** | **67%** |
| STABLE | +3.20% | 48% |

Baseline toàn thị trường (không phân biệt regime) là **+4.75%**.

Nói cách khác: khi thị trường rơi vào đúng trạng thái mà hôm nay đang quan sát — regime CRISIS — lịch sử cho thấy trong vòng 60 ngày tiếp theo, cohort này sinh lời trung bình **8.53%**, cao hơn gấp đôi so với regime STABLE (+3.20%) và vượt baseline +4.75% một khoảng đáng kể.

Quan trọng hơn: tỷ lệ thắng của cohort CRISIS là **67%** — tức 2 trong 3 trường hợp lịch sử, thị trường đã phục hồi có lãi trong vòng 60 ngày. So với cohort STABLE chỉ thắng 48% (thấp hơn cả tung đồng xu), sự khác biệt là rõ ràng về mặt thống kê.

Điều này không có nghĩa là "mua ngay sẽ thắng". Nó có nghĩa là: **áp lực bán mạnh trong regime CRISIS lịch sử thường là điều kiện tiền đề của đợt phục hồi — không phải báo hiệu của sự sụp đổ kéo dài**.

Một điều thú vị: cohort STABLE — khi thị trường trông có vẻ "bình thường và ổn định" — lại có tỷ lệ thắng thấp hơn baseline. Thị trường ổn định đôi khi là thị trường không còn biên an toàn.

---

### ④ Cần theo dõi gì trong thời gian tới

Từ dữ liệu hiện tại, có ba tín hiệu đáng quan sát để xác nhận (hoặc bác bỏ) kịch bản phục hồi theo đúng pattern lịch sử:

**Buy-pressure có hồi về trên 40% không?** Đây là ngưỡng cân bằng tối thiểu. Nếu buy-pressure tiếp tục cầm cự dưới 35% trong nhiều phiên liên tiếp, regime CRISIS có thể kéo dài bất thường hơn so với median lịch sử.

**Rổ nào phục hồi trước — VN30 hay HNX30?** Hai rổ đang chịu áp lực đồng bộ, nhưng thường sẽ phân kỳ khi dòng tiền quay trở lại. Rổ nào thu hút mua trước sẽ tiết lộ nhóm ngành được ưu tiên trong đợt phục hồi.

**Cửa sổ 60 ngày bắt đầu tính từ hôm nay.** Theo đúng định nghĩa cohort, kết quả +8.53% và win rate 67% được đo tại ngày D+60. Phiên tiếp theo không phản ánh — đây là tín hiệu trung hạn, không phải daytrading.

---

### Verify reproducible 🔍

Tất cả số liệu trên đến từ engine phân tích của [Lotus AI](https://lotus.leo-inc.bid) và có thể tái kiểm tra:

```bash
pip install lotusmarket
```

```python
from lotusmarket import FlowAnalyzer, RegimeBacktest

fa = FlowAnalyzer(tickers="VN30+HNX30")
print(fa.buy_pressure(today=True))

bt = RegimeBacktest(lookback_years=9, forward_days=60)
print(bt.cohort_summary())
```

Hoặc nhanh hơn qua CLI:

```bash
lmcli regime --tickers VN30 HNX30 --fwd 60d --cohort crisis,stable
```

---

*Bài viết phân tích dữ liệu thị trường, không phải lời khuyên đầu tư. Mọi quyết định giao dịch thuộc trách nhiệm của nhà đầu tư.*
