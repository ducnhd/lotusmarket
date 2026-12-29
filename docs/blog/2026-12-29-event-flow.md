---
title: "Dòng tiền VN30 nghiêng bán hôm nay 29/12 — regime nào đang dẫn dắt?"
date: 2026-12-29
topic: flow
---

## Áp lực bán tràn qua ngưỡng cảnh báo — dòng tiền VN30+HNX30 nói gì?

Hôm nay buy-pressure tổng hợp của rổ VN30+HNX30 chỉ còn **31.7%** — tức là gần 7 đồng bán ra trên mỗi 10 đồng khớp lệnh. Con số này rơi thẳng vào vùng mà hệ thống phân loại **CRISIS regime**. Câu hỏi đặt ra: khi dòng tiền nghiêng lệch đến mức này, lịch sử 9 năm cho thấy thị trường đã đi về đâu trong 60 phiên tiếp theo?

---

### ① Chuyện gì đang xảy ra

Buy-pressure 31.7% không phải con số bình thường. Để đặt vào ngữ cảnh: vùng **neutral** của thị trường thường dao động quanh 45–55%, tức hai phía mua/bán tương đối cân bằng. Khi buy-pressure tụt xuống dưới 35%, dòng tiền chủ động đang nghiêng hẳn về phía bán — không phải bán nhỏ lẻ, mà là áp lực xả có hệ thống trên cả hai sàn lớn cùng lúc.

Hệ thống Lotus AI phân loại ngày hôm nay vào **CRISIS regime** — một trong hai trạng thái chính được backtested trên dữ liệu 9 năm. Đây không phải nhãn chủ quan; nó được xác định thuần túy bằng ngưỡng định lượng từ chính chuỗi dữ liệu dòng tiền nội tổng.

---

### ② Vì sao áp lực bán lại dồn về đây

Dữ liệu không giải thích nguyên nhân vĩ mô — đó không phải việc của một mô hình định lượng. Nhưng **cơ chế** thì rõ: khi buy-pressure giảm đồng loạt trên cả VN30 lẫn HNX30, không có nhóm ngành nào đang "hứng" dòng tiền rút ra từ nhóm kia. Đây là dấu hiệu của một đợt điều chỉnh mang tính **thị trường rộng** (broad-based selling), khác với rotation ngành thông thường.

Trong các giai đoạn tương tự từ dữ liệu lịch sử, áp lực bán kiểu này thường xuất hiện khi: (1) nhà đầu tư tổ chức tái cơ cấu danh mục, (2) margin call lan rộng qua nhiều tài khoản cùng lúc, hoặc (3) sentiment chung đang đứng trước một thông tin vĩ mô có tính bất định cao. Mô hình không phân biệt ba trường hợp này — nhưng nó nhận ra **hành vi dòng tiền** là giống nhau.

---

### ③ Cohort lịch sử 9 năm đã đi tiếp ra sao

Đây là phần data nói thẳng nhất.

Trong 9 năm backtesting, những ngày thị trường rơi vào **CRISIS regime** (buy-pressure thấp tương tự hôm nay), **forward return trung bình 60 phiên là +8.53%**, với **win rate 67%**.

So sánh với **STABLE regime** — tức những ngày thị trường yên tĩnh, dòng tiền cân bằng — forward return chỉ đạt **+3.20%**, thấp hơn cả baseline lịch sử **+4.75%**, và win rate chỉ **48%** (gần như tung đồng xu).

Nghịch lý này không phải lỗi mô hình. Đây là hiệu ứng được ghi nhận rộng rãi trong tài chính hành vi: **drawdown tạo ra kỳ vọng lợi suất cao hơn**, vì giá đã được chiết khấu bởi nỗi sợ hãi. Khi mọi người đang bán, tài sản rẻ hơn so với giá trị kỳ vọng. 67% win rate trên cohort CRISIS — tức cứ 3 lần rơi vào trạng thái này, có 2 lần thị trường phục hồi dương trong 60 phiên — là một con số đáng để ghi nhớ, dù không phải đảm bảo cho bất kỳ lần nào cụ thể.

Điều cần nhấn mạnh: **STABLE regime lại tệ hơn**. Win rate 48% và return +3.20% thấp hơn baseline +4.75% cho thấy khi thị trường "ổn định", giá đã phản ánh hết kỳ vọng tốt — không còn nhiều dư địa.

---

### ④ Cần theo dõi gì trong những phiên tới

Ba tín hiệu cần quan sát:

**Buy-pressure có hồi phục về trên 40% không?** Đây là ngưỡng đầu tiên cho thấy áp lực xả đang giảm bớt. Nếu buy-pressure tiếp tục ở vùng 30–35% qua nhiều phiên liên tiếp, cohort lịch sử tương ứng có thể thay đổi.

**Hai rổ VN30 và HNX30 có phân kỳ không?** Nếu một rổ bắt đầu hồi phục buy-pressure trong khi rổ kia vẫn yếu, đó là tín hiệu rotation — tức tiền không rút ra khỏi thị trường mà đang chuyển nhóm. Kịch bản đó khác về chất so với hôm nay.

**Regime có flip sang STABLE không?** Theo định nghĩa của mô hình, một khi buy-pressure ổn định lại, regime chuyển — và theo data, paradox là lúc đó forward return kỳ vọng lại thấp hơn. 🔍

---

### Verify reproducible

Muốn tự kiểm tra cohort analysis này:

```bash
pip install lotusmarket
```

```python
from lotusmarket import flow, regime
df = flow.load("VN30+HNX30", lookback="9y")
regime.cohort_forward_return(df, forward_days=60)
```

Hoặc dùng CLI:

```bash
lmcli regime cohort --universe VN30+HNX30 --forward 60d
```

Toàn bộ methodology và source: [https://github.com/ducnhd/lotusmarket](https://github.com/ducnhd/lotusmarket) 📊

---

*Bài viết phân tích dữ liệu định lượng thuần túy. Không phải lời khuyên đầu tư. Mọi quyết định giao dịch là trách nhiệm cá nhân của nhà đầu tư.*
