# 波形笔记 · 两个频率的叠加

把基波与二次谐波相加，再用 $0.68$ 缩放振幅，得到下图的**薄荷绿色曲线**。

![两种频率的正弦波与合成波形](signal.png)

$$
y(t) = 0.68 \left(\sin(2\pi f t)+\frac{1}{2}\sin(4\pi f t)\right)
$$

| 分量 | 频率 | 振幅 | 曲线颜色 |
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

> 把同一组采样点写成矩阵，就能分开观察每个分量对输出的贡献。

$$
\begin{bmatrix} y(t_1) \\ y(t_2) \end{bmatrix}
= 0.68 \begin{bmatrix} \sin(x_1) & \sin(2x_1) \\ \sin(x_2) & \sin(2x_2) \end{bmatrix}
\begin{bmatrix} 1 \\ 0.5 \end{bmatrix}
$$
