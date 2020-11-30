package perf

import (
	"testing"
)

func BenchmarkOrderNoAlloc(b *testing.B) {
	bookEntries = new([maxNumOrders]orderBookEntry)
	b.Run("BenchmarkOrderNoAlloc", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			OrderNoAlloc(Order{Symbol: "USD", Trader: "test", Side: Bid, Price: 10000, Size: 2000})
		}
	})
}

func BenchmarkOrderAlloc(b *testing.B) {
	pBookEntries = new([maxNumOrders]*orderBookEntry)

	b.Run("BenchmarkOrderAlloc", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			OrderAlloc(Order{Symbol: "USD", Trader: "test", Side: Bid, Price: 10000, Size: 2000})
		}
	})
}
