package orderbook

import (
	"math/rand"
	"sync"
	"testing"
)

const num = 1000
const price = 1_000_000

func BenchmarkNewOrder(b *testing.B) {
	b.StopTimer()
	engine := NewEngine(nil)
	//engine := NewEngine(&sync.Mutex{})
	var prices [num]Price
	var sizes [num]Size
	//fmt.Println(unsafe.Sizeof(*engine.bookEntries))

	for i := 0; i < num; i++ {
		prices[i] = price + Price(rand.Intn(10000))
		sizes[i] = Size(rand.Intn(10000))
	}

	b.StartTimer()
	b.Run("BenchmarkOrderNoAlloc", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			engine.Limit(Order{Symbol: "USD", Trader: "test", Side: Bid, Price: prices[i%num], Size: sizes[i%num]})
		}
	})
	//engine.PrintPriceLevels()
}

func BenchmarkNewOrderMutex(b *testing.B) {
	b.StopTimer()
	engine := NewEngine(&sync.Mutex{})
	var prices [num]Price
	var sizes [num]Size
	//fmt.Println(unsafe.Sizeof(*engine.bookEntries))

	for i := 0; i < num; i++ {
		prices[i] = price + Price(rand.Intn(10000))
		sizes[i] = Size(rand.Intn(10000))
	}

	b.StartTimer()
	b.Run("BenchmarkOrderNoAlloc", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			engine.Limit(Order{Symbol: "USD", Trader: "test", Side: Bid, Price: prices[i%num], Size: sizes[i%num]})
		}
	})
	//engine.PrintPriceLevels()
}
