# 波形笔记 · 两个频率的叠加

将基波与二次谐波相加，再乘以 $0.68$，得到图中的**薄荷绿色曲线**。

![两种频率的正弦波与合成波形](signal.png)

$$
y(t) = 0.68 \left(\sin(2\pi f t)+\frac{1}{2}\sin(4\pi f t)\right)
$$

| 分量 | 频率 | 缩放前振幅 | 曲线颜色 |
| :--- | :---: | ---: | ---: |
| 基波 | $f$ | 1.00 | 蓝色 |
| 二次谐波 | $2f$ | 0.50 | 金色 |

## 从公式到代码

```python
from math import sin, pi

def sample(t, f):
    x = 2 * pi * f * t
    return 0.68 * (sin(x) + 0.5 * sin(2*x))
```

> 令 $x_i = 2\pi f t_i$。矩阵的行对应采样时刻，两列分别对应基波和二次谐波。

$$
\begin{bmatrix} y(t_1) \\ y(t_2) \end{bmatrix}
= 0.68 \begin{bmatrix} \sin(x_1) & \sin(2x_1) \\ \sin(x_2) & \sin(2x_2) \end{bmatrix}
\begin{bmatrix} 1 \\ 0.5 \end{bmatrix}
$$
