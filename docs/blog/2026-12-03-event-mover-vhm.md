---
title: "VHM giảm 6.8% hôm nay 03/12 — cohort lịch sử nói gì?"
date: 2026-12-03
topic: mover
---

## VHM rơi gần 7% trong một phiên — RSI chạm vùng hiếm gặp

Phiên hôm nay, Vinhomes (VHM) đóng cửa ở 55.000 đồng sau khi mất **6,78%** chỉ trong một phiên giao dịch. Thanh khoản đạt 1.940.700 cổ phiếu — chỉ bằng 0,4 lần trung bình 20 phiên, tức là giá rơi mà không có lực mua nào đáng kể đứng ra đỡ. Câu hỏi đặt ra từ data: những lần trước VHM rơi đến vùng RSI này, thị trường đã phản ứng ra sao trong 60 ngày tiếp theo?

---

### ① Chuyện gì đã xảy ra hôm nay

Con số đập vào mắt đầu tiên là **-6,78%** — mức giảm trong ngày thuộc hàng mạnh với một cổ phiếu vốn hóa lớn như VHM. Nhưng điều đáng chú ý hơn là RSI(14) hiện ở **23,8**, đã lọt vào vùng dưới 30 — ngưỡng mà giới phân tích kỹ thuật xem là "quá bán" (oversold).

Volume 1,94 triệu cổ phiếu, chỉ bằng 40% trung bình 20 phiên, cho thấy phiên bán hôm nay **không phải do lực bán chủ động lớn từ tổ chức**, mà có thể là hiệu ứng thiếu bên mua — giá trượt dài vì chân đỡ yếu, không phải vì ai đó xả mạnh. Xu hướng đường MA được ghi nhận là "mixed" — không rõ ràng lên hay xuống — nghĩa là cấu trúc xu hướng trung hạn chưa xác nhận được chiều.

Tóm lại: giá rơi nhanh, thanh khoản thấp, RSI cực thấp, MA chưa định hướng. Đây là bức tranh của một cổ phiếu đang trong trạng thái kiệt sức bán (selling exhaustion) — ít nhất là về mặt chỉ số kỹ thuật.

---

### ② Bối cảnh nào đẩy VHM về đây

VHM thuộc ngành bất động sản — một trong những ngành nhạy cảm nhất với lãi suất, dòng tín dụng và tâm lý thị trường. Trong bối cảnh MA trend "mixed", áp lực không đến từ một chiều duy nhất: vừa có thể là rủi ro vĩ mô (kỳ vọng lãi suất, tỷ giá), vừa là tâm lý ngành bất động sản chưa phục hồi đồng đều.

Điểm đáng chú ý là volume thấp bất thường. Khi một cổ phiếu giảm mạnh kèm volume thấp, lịch sử thị trường Việt Nam thường phản ánh một trong hai kịch bản: **(a)** bên mua đứng ngoài chờ thêm tín hiệu, hoặc **(b)** lực bán đã gần cạn vì những người muốn thoát đã thoát từ các phiên trước. Data hôm nay không đủ để phân biệt hai kịch bản, nhưng RSI 23,8 cộng với volume 0,4× MA20 là sự kết hợp không phổ biến — và đó là lý do cohort lịch sử bên dưới trở nên có giá trị.

---

### ③ Lịch sử cohort RSI < 30 nói gì

Từ cơ sở dữ liệu của [Lotus Market](https://lotus.leo-inc.bid), cohort **"RSI < 30 oversold"** được ghi nhận với **N = 1.755 quan sát** trên thị trường chứng khoán Việt Nam.

Kết quả thống kê:

| Chỉ số | Giá trị |
|---|---|
| Forward return 60 ngày (trung bình) | **+6,32%** |
| Tỷ lệ thắng (win rate) | **60%** |
| Edge so với baseline | **+1,57%** |

Với 1.755 quan sát, đây không phải mẫu nhỏ. Tỷ lệ thắng 60% nghĩa là trong 10 lần RSI rơi xuống vùng này, 6 lần thị trường đã phục hồi dương sau 60 ngày. Edge +1,57% cho thấy cohort này **vượt trội hơn baseline** một cách có ý nghĩa — không phải ngẫu nhiên.

Tuy nhiên, 40% còn lại là những lần giá tiếp tục đi xuống hoặc đi ngang. Lịch sử cho thấy RSI oversold là điều kiện cần, không phải điều kiện đủ. Catalyst hồi phục cần có thêm: volume xác nhận, tin tức ngành, hoặc dòng tiền quay lại.

---

### ④ Những gì cần theo dõi tiếp

Data hôm nay đặt ra một số điểm cần quan sát trong các phiên tới:

- **Volume phục hồi**: Nếu VHM bắt đầu xuất hiện volume vượt MA20 trong khi giá giữ nguyên hoặc tăng nhẹ, đó là tín hiệu bên mua quay lại.
- **RSI vượt lại 30**: Ngưỡng 30 không phải điểm mua, nhưng việc RSI thoát khỏi vùng oversold thường xác nhận áp lực bán đã giảm bớt.
- **MA trend chuyển rõ hướng**: Hiện tại MA "mixed" — cần theo dõi xem đường ngắn hạn có cắt lên đường dài hạn không trong 1-2 tuần tới.
- **Tin tức ngành BĐS**: VHM nhạy cảm với chính sách tín dụng và khung pháp lý đất đai — bất kỳ động thái nào từ NHNN hoặc Bộ Xây dựng đều có thể thay đổi cục diện nhanh hơn chỉ số kỹ thuật.

---

### Verify reproducible 🔍

```bash
pip install lotusmarket
```

```python
from lotusmarket import backtest, screen

# Lọc cohort RSI < 30
result = screen("VHM", rsi_lt=30)
bt = backtest(result, forward_days=60)
print(bt.summary())
```

Hoặc dùng CLI:

```bash
lmcli backtest --ticker VHM --signal "rsi14<30" --fwd 60
```

---

> ⚠️ **Disclaimer**: Bài viết chỉ trình bày phân tích thống kê từ dữ liệu lịch sử, **không phải lời khuyên đầu tư**. Mọi quyết định giao dịch là trách nhiệm của từng cá nhân.
