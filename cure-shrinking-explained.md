# Giải thích chi tiết: Tại sao CURE di chuyển Representative Points về phía Centroid?

## Mục lục
1. [Giới thiệu về CURE](#1-giới-thiệu-về-cure)
2. [Vấn đề với các thuật toán cũ](#2-vấn-đề-với-các-thuật-toán-cũ)
3. [Representative Points là gì?](#3-representative-points-là-gì)
4. [Tại sao phải SHRINK (co lại) về centroid?](#4-tại-sao-phải-shrink-co-lại-về-centroid)
   - 4.1. QUAN TRỌNG: Representative Points được CHỌN từ đâu?
   - 4.2. "Well-scattered" nghĩa là gì?
   - 4.3. Minh họa bằng hình
   - 4.4. Vậy Outliers xử lý thế nào?
   - 4.5. Mục đích chính: Giảm ảnh hưởng của Outliers
5. [Giải thích bằng hình ảnh trực quan](#5-giải-thích-bằng-hình-ảnh-trực-quan)
6. [Công thức toán học](#6-công-thức-toán-học)
7. [Tóm tắt](#7-tóm-tắt)

---

## 1. Giới thiệu về CURE

**CURE (Clustering Using REpresentatives)** là thuật toán clustering dùng để xử lý dữ liệu lớn, được đề xuất năm 1998 bởi Guha, Rastogi, và Shim.

### Điểm đặc biệt của CURE:
- Thay vì dùng **1 điểm centroid** để đại diện cho cluster → CURE dùng **nhiều điểm representative**
- Có thể phát hiện các cluster **không hình cầu** (non-spherical)
- Xử lý tốt với outliers (điểm nhiễu)

---

## 2. Vấn đề với các thuật toán cũ

### 2.1. Centroid-based (như K-means)

```
       • centroid                    • centroid
      /    |    \                   /    |    \
     •     •     •                 •     •     •
    •   cluster   •               •   cluster   •
     \         /                   \         /
      •       •                     •       •
```

**Vấn đề:** Chỉ dùng 1 điểm centroid → Không thể capture được hình dạng phức tạp của cluster

### 2.2. All-points (như Hierarchical truyền thống)

Dùng TẤT CẢ các điểm trong cluster → Rất nhạy cảm với outliers

### 2.3. Vấn đề Outliers

```
    • • • • •                          Outlier •
    •   cluster   •                    • cluster •
    • • • • •
              \                          \
               • outlier                  •
```

**Outliers** là các điểm nằm xa so với phần lớn dữ liệu, có thể gây:
- Sai lệch khi tính khoảng cách giữa các cluster
- Gây hiện tượng "chaining" - các cluster không liên quan bị merge vào nhau

---

## 3. Representative Points là gì?

### Ý tưởng:
Thay vì dùng 1 điểm (centroid) hoặc tất cả điểm, CURE chọn **c điểm representative** từ mỗi cluster.

### Cách chọn:
1. Chọn **c điểm well-scattered** (phân tán tốt) trong cluster
   - Các điểm này phải **xa nhau** và **nằm ở rìa** của cluster
   - Thường chọn các điểm xa centroid nhất

2. Các điểm này sẽ "capture" được hình dạng thực của cluster

### Ví dụ:
```
                • r3
           •
        • r1   • centroid   • r2
           •
                • r4
```

---

## 4. Tại sao phải SHRINK (co lại) về centroid?

### 4.1. QUAN TRỌNG: Representative Points được CHỌN từ đâu?

Một điểm quan trọng mà nhiều người bỏ qua:

**Representative Points KHÔNG phải mọi điểm đều bị shrink!**

Chỉ những điểm được **CHỌN** mới bị shrink. Và CURE chọn rất cẩn thận:

```
Quy trình trong CURE:

1. Cluster có N điểm (ví dụ: 10,000 điểm)
   ↓
2. CURE chọn c điểm representative (c = 10-20)
   ↓
3. Điều kiện: phải là "well-scattered"
   ↓
4. Outliers KHÔNG được chọn!
   ↓
5. Chỉ shrink c điểm representative này
```

### 4.2. "Well-scattered" nghĩa là gì?

**Well-scattered** có nghĩa là:
- Các điểm **phân bố đều** trong cluster
- Các điểm **xa nhau** (không quá gần nhau)
- Các điểm **nằm trong vùng dày đặc** của cluster

**Outliers KHÔNG đáp ứng được vì:**
- Outliers nằm **tách biệt**, cô lập
- Outliers không "đại diện" cho cluster
- Nếu chọn outliers → không capture được hình dạng cluster

```
Ví dụ cụ thể:

Cluster có 1000 điểm:
├── 985 điểm chính (cluster thật)
├── 10 điểm ở rìa (edge points)  ← ĐƯỢC CHỌN
└── 5 outliers (nằm xa)         ← KHÔNG được chọn

CURE chỉ chọn 15 representative từ 985 điểm chính
→ Outliers hoàn toàn không nằm trong số representative!
```

### 4.3. Minh họa bằng hình

```
Trước khi chọn Representative Points:

                  outlier •
                         |
    • • • • • • • • • • •|• • • • • • • • • •
    • • • • • • • • • • •|• • • • • • • • • •
    • • • • • • • • • • •|• • • • • • • • • •
                         |
                  outlier •

    → Các điểm • (trong vùng đậm) sẽ được chọn
    → Outliers KHÔNG được chọn
```

### 4.4. Vậy Outliers xử lý thế nào?

CURE có 2 cơ chế xử lý outliers:

**Cơ chế 1: Không chọn làm representative**
- Như đã giải thích ở trên

**Cơ chế 2: Gán điểm mới (Labeling Phase)**

Sau khi có k clusters, CURE gán các điểm còn lại:
- Mỗi điểm được gán vào cluster có representative **gần nhất**
- Outliers sẽ nằm xa TẤT CẢ representatives → **không bị gán nhầm**

```
Ví dụ:

Cluster A: có 10 representatives
Cluster B: có 10 representatives

Điểm X cần gán:
- Khoảng cách đến A: 5.0
- Khoảng cách đến B: 50.0 (vì X là outlier)

→ X được gán vào A

Outlier Y:
- Khoảng cách đến A: 100.0
- Khoảng cách đến B: 120.0

→ Y cách xa cả A và B → KHÔNG được gán vào cluster nào
  (hoặc bị loại bỏ)
```

### 4.6. Tránh hiện tượng "Chaining"

**Vấn đề Chaining:**
```
    Cluster A                              Cluster B
    • • • • •    outlier      outlier   • • • • •
    • • • • •    • • • • •    • • • • •   • • • • •
         \          \          /         /
          \__________\________/________/
                    \/
             Hai cluster bị merge sai
             vì outliers nối liền
```

**Giải pháp của Shrinking:**
- Khi co các điểm representative về phía centroid
- Các outliers (nằm xa) sẽ bị "kéo" lại gần centroid
- Khoảng cách giữa 2 cluster tính qua representative points sẽ **giảm đi**
- Điều này giúp **tránh** việc merge nhầm do outliers

### 4.7. Cân bằng giữa Centroid-based và All-points

```
α = 0:      Giống như dùng tất cả các điểm (all-points)
            → Nhạy cảm với outliers, dễ bị chaining

α = 1:      Giống như dùng centroid
            → Mất thông tin hình dạng cluster

α = 0.2-0.5: CURE
            → Cân bằng, vừa capture hình dạng, vừa giảm outliers
```

### 4.8. Giúp cluster merging chính xác hơn

Khi merge 2 clusters, CURE tính khoảng cách giữa các representative points:
- Nếu **không shrink**: khoảng cách có thể bị ảnh hưởng bởi outliers ở rìa
- Nếu **có shrink**: các điểm representative "thực" hơn, phản ánh đúng vị trí của cluster

---

## 5. Giải thích bằng hình ảnh trực quan

### 5.1. Không Shrink vs Có Shrink

```
Ban đầu (chọn representative points):
        x                             x
      x   x                         x   x
        • C                       x   • C   x
      x   x                         x   x
        x                             x

    (các x là representative)    (các x bị co về C)

    → Outliers bị kéo lại gần centroid
    → Giảm ảnh hưởng khi tính khoảng cách
```

### 5.2. Ví dụ với 2 clusters có outliers

```
Không Shrink:
    • • • • • • • • •     → Khoảng cách representatives: A3-B1
      A1 A2 A3               Rất gần nhau (do outliers)
                               → Có thể merge nhầm!

Có Shrink:
    • • • • • • • • •
      A1 A2 A3               → Khoảng cách representatives xa hơn
                               → Không merge nhầm!
```

### 5.3. Hình dạng cluster bất kỳ

```
Cluster hình cong (non-spherical):

    Shrink 0%          Shrink 50%         Shrink 100%
    (all-points)       (CURE α=0.5)       (centroid)

  •             •           •      •           •
 •   •     •   •        •  •  •  •         •   •
•  •   • •   •       •  •  •  •  •       •   •
 •   •     •   •        •  •  •  •         •   •
  •             •           •      •           •

  - Giữ được       - Giảm outliers  - Chỉ còn 1 điểm
    hình dạng      - Gần centroid     (mất hình dạng)
```

---

## 6. Công thức toán học

### 6.1. Công thức Shrink

```
p' = p + α × (centroid - p)

Trong đó:
- p:       điểm representative ban đầu
- p':     điểm representative sau khi shrink
- centroid: tâm của cluster
- α (alpha): hệ số shrink, 0 ≤ α ≤ 1
            (thường chọn α = 0.2 hoặc 0.3)
```

### 6.2. Ví dụ tính toán

```
Cho:
- Centroid C = (10, 10)
- Representative point P = (20, 20)
- α = 0.2 (20%)

Tính P' = P + α × (C - P)
       = (20, 20) + 0.2 × ((10, 10) - (20, 20))
       = (20, 20) + 0.2 × (-10, -10)
       = (20, 20) + (-2, -2)
       = (18, 18)

Kết quả: Điểm (20, 20) bị co lại thành (18, 18)
         → Tiến 20% về phía centroid
```

### 6.3. Diễn giải công thức

```
p' = (1 - α) × p + α × centroid

- α = 0:   p' = p        → Không co lại (giữ nguyên vị trí)
- α = 1:   p' = centroid → Co hoàn toàn về centroid
- α = 0.2: p' = 80%p + 20%centroid → Co 20%
```

---

## 7. Tóm tắt

| Vấn đề | Giải pháp của Shrinking |
|--------|------------------------|
| **Outliers ảnh hưởng** | Điểm xa centroid (outliers) bị co nhiều hơn |
| **Chaining** | Giảm khoảng cách "giả tạo" do outliers |
| **Hình dạng cluster** | Vẫn giữ được shape nhờ nhiều representative points |
| **Cluster merging** | Chính xác hơn, không bị outliers làm sai lệch |

### Ý nghĩa cuối cùng:

> **Shrinking giống như "điều chỉnh" vị trí các điểm representative để chúng phản ánh TRUNG TÂM thực sự của cluster, không bị kéo ra ngoài bởi outliers.**

Đây là lý do tại sao bước **"pick representatives by moving them 20% toward the centroid"** là quan trọng trong thuật toán CURE!

---

## Tài liệu tham khảo

- Guha, S., Rastogi, R., & Shim, K. (1998). CURE: An Efficient Clustering Algorithm for Large Databases.
- GeeksforGeeks: Basic Understanding of CURE Algorithm
- Wikipedia: CURE algorithm
