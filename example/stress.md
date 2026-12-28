# Signal report

**Bold**, *italic*, ***both***, ~~removed~~, `inline code`, ``a ` tick``,
\*escaped stars\* and A &amp; B.\
New line with [a link](https://example.org), [a reference][docs] and <https://example.org>.

[docs]: https://example.org/docs "Documentation"

## Measurements

> Record the input before filtering.
>
> > Keep **all** original samples.

1. Read the signal.
   - Left channel
   - Right channel
2. Validate the result.

- [x] Collect samples
- [ ] Publish report

---

### Results

| Channel | Expression | Value |
| :--- | :---: | ---: |
| **Left** | $\sqrt{81}$ | 9 |
| *Right* | $2^{10}$ | 1024 |
| `L\|R` | $\frac{1}{2}$ | 0.5 |

![Signal plot](signal.png)

#### Calculation

For $i=1,\ldots,n$ the mean is:

$$
\bar{x} = \frac{1}{n}\sum_{i=1}^{n} x_i
$$

```math
\begin{pmatrix}1 & 2 \\ 3 & 4\end{pmatrix}
```

##### Implementation

```go
func mean(samples []float64) float64 {
    var sum float64
    for _, v := range samples {
        sum += v
    }
    return sum / float64(len(samples))
}
```

###### Output

    mean([1, 2, 3]) = 2

~~~
end of report
~~~

## Pipeline diagrams

```mermaid
flowchart LR
    A[Read] --> B[Filter] --> C[Report]
```

```mermaid
sequenceDiagram
    Client->>Server: Request
    Server-->>Client: Result
```

```mermaid
classDiagram
    Signal <|-- Sample
```

```mermaid
stateDiagram-v2
    [*] --> Ready
    Ready --> [*]
```

```mermaid
gantt
    dateFormat YYYY-MM-DD
    Collect :2026-01-01, 2d
    Analyze :2026-01-03, 3d
```

```mermaid
pie title Samples
    "Accepted" : 90
    "Rejected" : 10
```
