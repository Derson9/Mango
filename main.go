package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
)

// ============================================================
// 1. MERGE SORT (Divide & Conquer — work happens on the way UP)
// ============================================================

func mergeSort(prices []int) []int {
	if len(prices) <= 1 {
		return prices
	}

	mid := len(prices) / 2
	left := mergeSort(prices[:mid])
	right := mergeSort(prices[mid:])

	return merge(left, right)
}

func merge(left, right []int) []int {
	result := make([]int, 0, len(left)+len(right))
	i, j := 0, 0

	for i < len(left) && j < len(right) {
		if left[i] <= right[j] {
			result = append(result, left[i])
			i++
		} else {
			result = append(result, right[j])
			j++
		}
	}

	result = append(result, left[i:]...)
	result = append(result, right[j:]...)
	return result
}

// ============================================================
// 2. QUICK SORT (Divide & Conquer — work happens on the way DOWN)
// ============================================================

func quickSort(prices []int, low, high int) {
	if low >= high {
		return
	}

	pivotIdx := partition(prices, low, high)
	quickSort(prices, low, pivotIdx-1)
	quickSort(prices, pivotIdx+1, high)
}

func partition(prices []int, low, high int) int {
	pivot := prices[high]
	i := low - 1

	for j := low; j < high; j++ {
		if prices[j] <= pivot {
			i++
			prices[i], prices[j] = prices[j], prices[i]
		}
	}

	prices[i+1], prices[high] = prices[high], prices[i+1]
	return i + 1
}

// ============================================================
// 3. DATASET GENERATORS (Normal Traffic vs. Sorted DoS Attack)
// ============================================================

func makeRandomPrices(n int) []int {
	rng := rand.New(rand.NewPCG(42, 99)) // fixed seed for repeatable results
	prices := make([]int, n)
	for i := range prices {
		prices[i] = rng.IntN(10000) + 1 // random values from 1 to 10,000
	}
	return prices
}

func makeSortedPrices(n int) []int {
	prices := make([]int, n)
	for i := range prices {
		prices[i] = i + 1
	}
	return prices
}

// ============================================================
// 4. CUSTOM INPUT & BENCHMARK RUNNER
// ============================================================

func runCustomInput(reader *bufio.Reader) {
	fmt.Print("Enter numbers separated by spaces (e.g. 45 12 99 5 23): ")
	line, _ := reader.ReadString('\n')
	fields := strings.Fields(line)

	prices := make([]int, 0, len(fields))
	for _, f := range fields {
		val, err := strconv.Atoi(f)
		if err != nil {
			fmt.Println("Invalid number:", f, "— please enter integers only.")
			return
		}
		prices = append(prices, val)
	}

	if len(prices) == 0 {
		fmt.Println("No values entered.")
		return
	}

	mInput := make([]int, len(prices))
	copy(mInput, prices)
	start := time.Now()
	mOut := mergeSort(mInput)
	mTime := time.Since(start)

	qInput := make([]int, len(prices))
	copy(qInput, prices)
	start = time.Now()
	quickSort(qInput, 0, len(qInput)-1)
	qTime := time.Since(start)

	fmt.Println("\nOriginal: ", prices)
	fmt.Println("MergeSort:", mOut, "Time:", mTime)
	fmt.Println("QuickSort:", qInput, "Time:", qTime)
}

func runBenchmark() {
	sizes := []int{1000, 10000, 50000}
	cases := []struct {
		name string
		gen  func(int) []int
	}{
		{"Random", makeRandomPrices},
		{"Sorted (Attack)", makeSortedPrices},
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Size\t| Case\t| MergeSort (ms)\t| QuickSort (ms)\t| Valid")
	fmt.Fprintln(w, "------\t| ---------------\t| --------------\t| --------------\t| -----")

	for _, size := range sizes {
		for _, c := range cases {
			base := c.gen(size)

			// Copy slice so each algorithm gets the exact same input
			mInput := make([]int, len(base))
			copy(mInput, base)
			start := time.Now()
			mOut := mergeSort(mInput)
			mTime := float64(time.Since(start).Microseconds()) / 1000.0

			qInput := make([]int, len(base))
			copy(qInput, base)
			start = time.Now()
			quickSort(qInput, 0, len(qInput)-1)
			qTime := float64(time.Since(start).Microseconds()) / 1000.0

			// Verify both outputs match Go's built-in sort
			expected := make([]int, len(base))
			copy(expected, base)
			slices.Sort(expected)
			valid := slices.Equal(mOut, expected) && slices.Equal(qInput, expected)

			fmt.Fprintln(w, size, "\t|", c.name, "\t|", mTime, "\t|", qTime, "\t|", valid)
		}
	}
	w.Flush()
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Algorithms Project — QuickSort DoS Attack vs. MergeSort")
	fmt.Println("1. Enter your own numbers")
	fmt.Println("2. Run benchmark (Random vs. Sorted attack: 1k / 10k / 50k)")
	fmt.Print("Choose (1 or 2): ")

	choice, _ := reader.ReadString('\n')
	switch strings.TrimSpace(choice) {
	case "1":
		runCustomInput(reader)
	case "2":
		runBenchmark()
	default:
		fmt.Println("Invalid choice. Please run again and choose 1 or 2.")
	}
}
