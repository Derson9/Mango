# Algorithm Analysis & Design Project: QuickSort DoS Attack vs. Merge Sort in Go

![Go Version](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)
![Strategy](https://img.shields.io/badge/Strategy-Divide%20%26%20Conquer-4B5563)
![Dependencies](https://img.shields.io/badge/Dependencies-Standard%20Library%20Only-10B981)

An **Algorithm Analysis and Design** project in Go demonstrating a real-world internet security problem — the **Algorithmic Complexity DoS Attack ("QuickSort Killer")** — and comparing how **Quick Sort** and **Merge Sort** behave under normal vs. adversarial inputs.

---

## Real-World Problem: QuickSort DoS Attack

When a backend API sorts user-supplied data using naive **Quick Sort** (last-element pivot), an attacker does not need massive traffic to slow down the server — sending a **single already-sorted list** triggers Quick Sort's $O(n^2)$ worst case, spiking CPU usage dramatically.

**Merge Sort** guarantees $O(n \log n)$ time on every input, making it immune to this worst-case attack.

| Specification | Detail |
| :--- | :--- |
| **Input** | Integer slice `[]int` of size $n$ |
| **Output** | Sorted slice in ascending order |
| **Test Cases** | **Random** (normal traffic) vs. **Sorted (Attack)** (worst-case input) |
| **Sizes** | `1,000`, `10,000`, `50,000` |
| **Verification** | Validated against Go's `slices.Sort` using `slices.Equal` |

---

## Program Flow

```mermaid
flowchart TD
    A["Start (main)"] --> B{"CLI Menu"}
    B -->|"1: Custom Input"| C["Read space-separated integers"]
    C --> D["Clone slice for MergeSort & QuickSort"]
    D --> E["Sort, time, and print results"]
    B -->|"2: Benchmark"| F["Loop Size: 1k, 10k, 50k"]
    F --> G["Loop Case: Random, Sorted (Attack)"]
    G --> H["Clone & time MergeSort and QuickSort"]
    H --> I["Verify with slices.Sort & print row"]
```

---

## Quick Start

Requires **Go 1.22+** (zero external dependencies):

```bash
go run .
```

```text
Algorithms Project — QuickSort DoS Attack vs. MergeSort
1. Enter your own numbers
2. Run benchmark (Random vs. Sorted attack: 1k / 10k / 50k)
Choose (1 or 2):
```

---

## Code Walkthrough (`main.go`)

| Section | Functions | What It Does |
| :--- | :--- | :--- |
| **1. Merge Sort** | `mergeSort`, `merge` | Splits the slice in half recursively and merges sorted halves in $O(n)$ time using `left[i] <= right[j]` (stable). |
| **2. Quick Sort** | `quickSort`, `partition` | Picks the last element as pivot (Lomuto scheme), partitions `<= pivot` left in-place, and recurses on both sides. |
| **3. Dataset Generators** | `makeRandomPrices`, `makeSortedPrices` | Generates reproducible random data (`PCG` seed `42, 99`) and already-sorted attack data `[1..n]`. |
| **4. CLI & Benchmark** | `runCustomInput`, `runBenchmark`, `main` | Reads user input via `*bufio.Reader`, clones slices for fair timing, verifies results with `slices.Equal`, and prints an aligned table using `text/tabwriter`. |

---

## Complexity Comparison

| Metric | Merge Sort | Quick Sort (Last-Element Pivot) |
| :--- | :--- | :--- |
| **Best / Average Time** | $O(n \log n)$ | $O(n \log n)$ |
| **Worst Case Time** | $O(n \log n)$ | $O(n^2)$ *(DoS vulnerability)* |
| **Extra Space** | $O(n)$ | $O(\log n)$ avg / $O(n)$ worst |
| **Stable** | Yes | No |

---

## Benchmark Results

| Size ($n$) | Input Case | Merge Sort (ms) | Quick Sort (ms) | Valid |
| ---: | :--- | ---: | ---: | :---: |
| 1,000 | Random | 0.000 | 0.000 | `true` |
| 1,000 | Sorted (Attack) | 0.000 | 0.515 | `true` |
| 10,000 | Random | 1.039 | 0.000 | `true` |
| 10,000 | Sorted (Attack) | 0.517 | 23.329 | `true` |
| 50,000 | Random | 4.111 | 2.046 | `true` |
| 50,000 | Sorted (Attack) | 2.061 | **560.868** | `true` |

### Key Takeaways
- **Normal Traffic (`50,000` Random):** Quick Sort (`2.046 ms`) is **~2× faster** than Merge Sort (`4.111 ms`) because it sorts **in-place** with better CPU cache locality.
- **Attack Traffic (`50,000` Sorted):** Quick Sort degrades to **`560.868 ms` (~274× slower)** due to $O(n^2)$ unbalanced partitions, while Merge Sort remains flat at **`2.061 ms`**.
- **Real-World Fix:** Modern standard libraries prevent this attack by replacing naive Quick Sort with hybrid algorithms — Go uses **pdqsort**, C++ uses **Introsort**, and Python/Java use **TimSort**.

---

## References & Sources

1. McIlroy, M. D. (1999). *A Killer Adversary for Quicksort*. Software: Practice and Experience, 29(4), 341–344: [https://mcilroy.cs.dartmouth.edu/mdmspe.pdf](https://mcilroy.cs.dartmouth.edu/mdmspe.pdf)
2. Cormen, T. H., Leiserson, C. E., Rivest, R. L., & Stein, C. (2022). *Introduction to Algorithms* (4th ed.). MIT Press — Chapters 2 & 7.
3. Invezoro. *Merge Sort and Quick Sort in Go*: [https://www.invezoro.in/learn/go/merge-and-quick-sort](https://www.invezoro.in/learn/go/merge-and-quick-sort)
4. Go Standard Library Docs: [https://pkg.go.dev/std](https://pkg.go.dev/std) (`slices`, `math/rand/v2`, `bufio`, `text/tabwriter`, `time`)
