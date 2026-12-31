# Signal quality review

**Run SQ-041** · 12 acquisition windows · 2 channels · 48 kHz

This worked example follows a stereo recording from capture to release. The right channel clips during a gain change. A shorter fault interrupts the clock later in the run. Both events affect the review, but only one can be corrected with a new gain setting.

> [!NOTE]
> All observations below are synthetic. The numbers describe a recording session, not the speed or memory usage of the Markdown renderer.

## 01. Capture contract

Each window covers **ten seconds**. The recorder writes *interleaved samples*, a sequence counter and a checksum. The archive keeps ***every original block***, including the blocks excluded from the listening copy.

| Field | Format | Example | Verification |
| :--- | :---: | ---: | :--- |
| Window ID | ASCII | W04 | Unique in a run |
| Sequence | uint32 | 1440000 | Monotonic per channel |
| Sample | int16 | -16384 | Signed little-endian |
| Gain | dB | -6.0 | Taken from the device log |
| Flags | bit mask | 0x02 | Decode `clip\|gap` independently |
| Checksum | hex | 7ac48fb1 | Recompute after transfer |

The old rule ~~discard the entire run~~ has been replaced by ==review the affected windows==. The archive path is `sessions/SQ-041/raw`. Literal delimiters include \*stars\*, \[brackets\], A &amp; B and ``a ` tick``.\
This line begins after a hard break.

### Acquisition checklist

1. **Prepare the source**
   - Confirm that *both inputs* use the same clock.
   - Record the gain before starting.
     - Left channel at `-6 dB`.
     - Right channel at `-6 dB`.
2. **Capture the reference**
   - [x] Save a ten-second block of silence.
   - [x] Check the reference tone against the meter.
3. **Lock the archive**
   - [x] Store the manifest beside the source.
   - [ ] Release the listening copy after review.

### Reference waveform

![Reference signal at native size](signal.png)

The trace is a visual reference. Use the [window ledger](#04-window-ledger) to locate faults and the [format reference][format] to interpret the manifest. The printable version keeps the endpoint <https://example.org/audio> visible.

[format]: https://example.org/audio/format "Sample manifest"

---

## 02. Processing route

```mermaid
flowchart TD
    A[Capture stereo block] --> B{Checksum valid?}
    B -->|No| C[Request another copy]
    B -->|Yes| D[Decode channels]
    D --> E[Measure energy]
    D --> F[Check clock]
    E --> G{Within limits?}
    F --> G
    G -->|Yes| H[Stage listening copy]
    G -->|No| I[Flag for review]
    H --> J[Write manifest]
    I --> J
    C --> J
```

> [!IMPORTANT]
> A matching checksum establishes that the transfer succeeded. It says nothing about clipping in a block recorded by the source.
>
> > [!WARNING]
> > Never normalize before measuring the original peak.
> >
> > > [!TIP]
> > > Compare the waveform with the gain log before deciding whether to repeat a take.

#### Storage layout

![Layout diagram](layout.png =75%)

##### Manifest fragment

```json
{
  "run": "SQ-041",
  "rate": 48000,
  "channels": ["L", "R"],
  "window_seconds": 10,
  "archive": {"immutable": true, "encoding": "pcm_s16le"},
  "review": ["W04", "W09"]
}
```

###### Recorder output

    00:00:00  ready    clocks synchronized
    00:00:30  warning  R peak reached full scale
    00:01:20  warning  missing clock ticks
    00:02:00  closed   manifest saved

## 03. Measuring energy

Let $x_i$ be a normalized sample and \(N=480000\) the nominal number of samples in one channel of a window. Remove the sample mean before estimating the noise level. For missing samples, use the valid count instead of the nominal count.[^gaps]

$$
\bar{x}=\frac{1}{N}\sum_{i=1}^{N}x_i,\qquad
s=\sqrt{\frac{1}{N-1}\sum_{i=1}^{N}(x_i-\bar{x})^2}
$$

| Statistic | Formula | Interpretation |
| :--- | :---: | :--- |
| Energy | $E=\sum_i x_i^2$ | Sum over valid samples |
| Mean square | $E/N$ | Energy per sample |
| RMS | $\sqrt{E/N}$ | Effective amplitude |
| Peak | $\max_i \lvert x_i\rvert$ | Largest absolute excursion |

The meter stores squared amplitude as x^2^. The sensor log also records H~2~O exposure during outdoor sessions. Keep these plain Markdown annotations separate from mathematical expressions.

```go
func rms(samples []float64) float64 {
    if len(samples) == 0 {
        return 0
    }
    var energy float64
    for _, x := range samples {
        energy += x * x
    }
    return math.Sqrt(energy / float64(len(samples)))
}
```

### Channel covariance

\[
\mathbf{C}=\frac{1}{N-1}
\begin{bmatrix}
\sum_i(L_i-\bar L)^2 & \sum_i(L_i-\bar L)(R_i-\bar R)\\
\sum_i(L_i-\bar L)(R_i-\bar R)&\sum_i(R_i-\bar R)^2
\end{bmatrix}
\]

A large off-diagonal term can be expected when the same tone reaches both microphones. Listen to a difference signal before concluding that a channel has been duplicated.

## 04. Window ledger

Each row records one channel. Peak and RMS use dBFS. A missing count applies only to the channel named in that row. The two channels share a window identifier.

| Window | Start | Input | Peak | RMS | Missing | Clips | Disposition |
| :--- | :---: | :---: | ---: | ---: | ---: | ---: | :--- |
| W01 | 00:00 | L | -4.0 | -17.00 | 0 | 0 | Pass |
| W01 | 00:00 | R | -4.3 | -17.25 | 0 | 0 | Pass |
| W02 | 00:10 | L | -4.7 | -17.75 | 0 | 0 | Pass |
| W02 | 00:10 | R | -5.0 | -18.00 | 0 | 0 | Pass |
| W03 | 00:20 | L | -5.4 | -18.50 | 0 | 0 | Pass |
| W03 | 00:20 | R | -5.7 | -18.75 | 0 | 0 | Pass |
| W04 | 00:30 | L | -6.1 | -17.00 | 0 | 0 | Pass |
| W04 | 00:30 | R | 0.0 | -17.25 | 0 | 18 | **Clipped** |
| W05 | 00:40 | L | -6.8 | -17.75 | 0 | 0 | Pass |
| W05 | 00:40 | R | -7.1 | -18.00 | 0 | 0 | Pass |
| W06 | 00:50 | L | -4.0 | -18.50 | 0 | 0 | Pass |
| W06 | 00:50 | R | -4.3 | -18.75 | 0 | 0 | Pass |
| W07 | 01:00 | L | -4.7 | -17.00 | 0 | 0 | Pass |
| W07 | 01:00 | R | -5.0 | -17.25 | 0 | 0 | Pass |
| W08 | 01:10 | L | -5.4 | -17.75 | 0 | 0 | Pass |
| W08 | 01:10 | R | -5.7 | -18.00 | 0 | 0 | Pass |
| W09 | 01:20 | L | -6.1 | -18.50 | 96 | 0 | **Clock gap** |
| W09 | 01:20 | R | -6.4 | -18.75 | 96 | 0 | **Clock gap** |
| W10 | 01:30 | L | -6.8 | -17.00 | 0 | 0 | Pass |
| W10 | 01:30 | R | -7.1 | -17.25 | 0 | 0 | Pass |
| W11 | 01:40 | L | -4.0 | -17.75 | 0 | 0 | Pass |
| W11 | 01:40 | R | -4.3 | -18.00 | 0 | 0 | Pass |
| W12 | 01:50 | L | -4.7 | -18.50 | 0 | 0 | Pass |
| W12 | 01:50 | R | -5.0 | -18.75 | 0 | 0 | Pass |

### Triage

```mermaid
pie title Window decisions
    "Pass" : 10
    "Repeat for clipping" : 1
    "Clock review" : 1
```

The review unit is a window, so the two missing-channel entries for W09 count as one incident. Ten windows pass without intervention. Each flagged window retains its source identifier through the rest of the process.

## 05. Incident A / gain change

**W04** starts at `00:30`. The right input reaches full scale for 18 samples while the left input remains below the threshold. Neither counter skips a sample. The recorder log shows a gain change just before the peak.

> Operator report
>
> The level jumped when the second microphone was connected.
>
> > Reviewer note
> >
> > Lowering the output level makes the recording quieter but cannot recover the missing shape of the clipped peak.

![Waveform enlarged for inspection](signal.png =920x)

### Replacement protocol

```mermaid
sequenceDiagram
    participant R as Recorder
    participant A as Archive
    participant Q as Reviewer
    R->>A: Upload W04
    A-->>R: Checksum accepted
    A->>Q: Peak alert on channel R
    Q->>R: Request lower gain
    R->>A: Upload candidate W04b
    A->>Q: Send original and candidate
    Q-->>A: Keep both until signoff
```

A replacement needs a new identifier. The original entry stays searchable by its window and channel, while the replacement carries a link to the observation that triggered the request.

```sql
SELECT window_id, channel, peak_db, clipped_samples
FROM observations
WHERE run_id = 'SQ-041'
  AND (clipped_samples > 0 OR missing_samples > 0)
ORDER BY window_id, channel;
```

## 06. Incident B / lost clock ticks

**W09** contains a gap in both channels. A difference of 96 samples at 48 kHz corresponds to two milliseconds. Keep the timeline intact by recording the missing interval explicitly.

$$
\Delta t=\frac{96}{48000}\,\mathrm{s}=2\,\mathrm{ms}
$$

> [!NOTE]
> Matching gaps suggest a shared timing fault. Inspect the recorder clock before inspecting the individual microphones.
>
> ![Signal inside the review note](signal.png =65%)

### Reconstruction policy

```math
\hat{x}_i=\begin{cases}
x_i & i\notin G\\
(1-t)x_a+t x_b & i\in G
\end{cases}
\qquad t=\frac{i-a}{b-a}
```

Here $G$ is the open interval between valid samples $a$ and $b$. A linear estimate is useful for a listening copy. The measurement pipeline excludes the reconstructed samples.[^copy]

| View | Native interval | Missing region | Export |
| :--- | :--- | :--- | :--- |
| Archive | Original bytes | Explicit gap | Read only |
| Listening | Original level | Interpolated | Preview |
| Statistics | Valid samples | Excluded | CSV |
| Review | Synchronized tracks | Marked | Annotated |

### Inspecting scale and aspect ratio

| Fixed width | Fixed height | Explicit dimensions |
| :---: | :---: | :---: |
| ![Width example](signal.png =210x) | ![Height example](signal.png =x68) | ![Thumbnail](layout.png =164x90) |

## 07. Diagnostic model

A review record owns its observations. A decision refers to a window and stores the reason independently of the measured values. The application can therefore recompute a decision under a new policy without changing the original recording.

```mermaid
classDiagram
    Run "1" --> "12" Window
    Window "1" --> "2" Observation
    Window --> Decision
    class Run {
        string id
        int sampleRate
    }
    class Window {
        int start
        int duration
    }
    class Observation {
        float peak
        int missing
    }
    class Decision {
        string reason
    }
```

### Probability of a repeat

In a separate calibration set, event $A$ means the operator requested a repeat and event $B$ means the peak detector fired. A request can also follow a listening test, so neither event implies the other.

$$
P(A\mid B)=\frac{P(B\mid A)P(A)}{P(B)}
$$

```latex
\begin{aligned}
P(B)&=P(B\mid A)P(A)+P(B\mid A^c)P(A^c)\\
&=0.8\cdot0.1+0.05\cdot0.9\\
&=0.125
\end{aligned}
```

The resulting conditional probability is $\boxed{0.64}$. Use this model for queue ordering only. A human reviewer still decides whether the source is usable.

## 08. Queue and recovery

```mermaid
stateDiagram-v2
    [*] --> Received
    Received --> Verified
    Verified --> Ready
    Verified --> Review
    Review --> Retake
    Retake --> Received
    Review --> Ready
    Ready --> Archived
    Archived --> [*]
```

### Worker notes

- A transfer retry reuses the **same source checksum**.
- A recording retry creates a **new source checksum**.
- A reviewer can attach multiple notes to either action.
  1. Capture the clock offset before changing settings.
  2. Compare the raw block with the proposed listening copy.
  3. Record a decision and retain the rejected alternatives.

```python
def windows(samples, size, step):
    if not 0 < step <= size:
        raise ValueError("invalid overlap")
    for start in range(0, len(samples) - size + 1, step):
        yield start, samples[start:start + size]
```

### Frequency checks

Use a Hann window for spectral inspection. The example uses a transform length of 1024 and a hop of 512 samples. A single lost block can influence several neighboring transforms.

$$
w_n=\frac12\left(1-\cos\frac{2\pi n}{N-1}\right)
$$

$$
X_k=\sum_{n=0}^{N-1}w_n x_n e^{-2\pi i kn/N}
$$

| Transform | Hop | Bin spacing | Purpose |
| ---: | ---: | ---: | :--- |
| 256 | 128 | 187.5 Hz | Short transients |
| 512 | 256 | 93.75 Hz | Quick preview |
| 1024 | 512 | 46.875 Hz | Standard review |
| 2048 | 1024 | 23.4375 Hz | Harmonic inspection |
| 4096 | 2048 | 11.71875 Hz | Stable tones |

## 09. Release plan

```mermaid
gantt
    title Review schedule
    dateFormat YYYY-MM-DD
    axisFormat %m-%d
    section Capture
    Archive originals :done, raw, 2026-01-05, 1d
    Check counters :done, check, after raw, 2d
    section Review
    Repeat W04 :active, repeat, after check, 2d
    Inspect W09 :crit, inspect, after check, 3d
    Listening test :test1, after repeat inspect, 2d
    Acceptance :milestone, uat, after test1, 1d
    section Delivery
    Package report :pack, after uat, 1d
    Release :milestone, after pack, 0d
```

### Handoff

> [!CAUTION]
> The listening copy may contain synthesized samples. Include the review manifest whenever the copy leaves the archive.

![Handoff layout at fixed width](layout.png =580x)

#### Delivery checklist

- [x] Archive the original files and checksums.
- [x] Identify the two affected windows.
- [ ] Verify the replacement gain on both channels.
- [ ] Confirm the gap annotation survives export.
- [ ] Sign off the listening copy.

---

## 10. Final reconciliation

Ten accepted windows and two pending reviews account for all twelve input windows. Before release, the operator should be able to reconstruct the count from the ledger alone.

$$
\begin{aligned}
N_{\mathrm{nominal}}&=12\cdot 10\cdot 48000=5760000\\
N_{\mathrm{valid}}&=5760000-96=5759904
\end{aligned}
$$

The totals are per channel. Clipped samples remain in the count because their timestamps are valid. They carry a separate quality flag.

~~~text
run             SQ-041
windows         12
measurements    24
accepted        10
pending         2
status          REVIEW
~~~

[^gaps]: Both channels lost the same 96 timestamps. Count the interval once when reporting elapsed time.
[^copy]: The original samples and the listening copy have separate checksums.

**End of run SQ-041** · 12 windows accounted for.
