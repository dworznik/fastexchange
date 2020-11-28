package orderbook

import (
	"fmt"
	"sync"
)

type Engine struct {

	// Optional callback function that is called when a trade is executed.
	Execute func(Execution)

	// An array of pricePoint structures representing the entire limit order
	// book.
	pricePoints *[uint(maxPrice) + 1]pricePoint

	//PricePoints

	curOrderId OrderId // Monotonically-increasing orderID.
	askMin     uint64  // Minimum Ask Price.
	bidMax     uint64  // Maximum Bid Price.

	// Statically-allocated memory arena for order book entries. This data
	// structure allows us to avoid the overhead of heap-based memory
	// allocation.
	bookEntries *[maxNumOrders]orderBookEntry

	M *sync.Mutex
}

// struct orderBookEntry: Describes a single outstanding limit order (Buy or
// Sell).
type orderBookEntry struct {
	size   Size
	next   *orderBookEntry
	trader string
}

// struct pricePoint: Describes a single Price point in the limit order book.
type pricePoint struct {
	listHead *orderBookEntry
	listTail *orderBookEntry
}

func (e *Engine) Reset() {
	if e.M != nil {
		e.M.Lock()
		defer e.M.Unlock()
	}

	for _, pricePoint := range e.pricePoints {
		pricePoint.listHead = nil
		pricePoint.listTail = nil
	}

	for _, bookEntry := range e.bookEntries {
		bookEntry.size = 0
		bookEntry.next = nil
		bookEntry.trader = ""
	}

	e.curOrderId = 0
	e.askMin = uint64(maxPrice) + 1
	e.bidMax = uint64(minPrice) - 1
}

// Limit func processes an incoming limit order
func (e *Engine) Limit(order Order) OrderId {
	if e.M != nil {
		e.M.Lock()
		defer e.M.Unlock()
	}

	var price Price = order.Price
	var orderSize Size = order.Size

	if order.Side == Bid { // Buy order.
		// Look for outstanding sell orders that cross with the incoming order.
		if uint64(price) >= e.askMin {
			ppEntry := &e.pricePoints[e.askMin]

			for {
				bookEntry := ppEntry.listHead

				for bookEntry != nil {
					if bookEntry.size < orderSize {
						execute(e.Execute, order.Symbol, order.Trader, bookEntry.trader, price, bookEntry.size)

						orderSize -= bookEntry.size
						bookEntry = bookEntry.next
					} else {
						execute(e.Execute, order.Symbol, order.Trader, bookEntry.trader, price, orderSize)

						if bookEntry.size > orderSize {
							bookEntry.size -= orderSize
						} else {
							bookEntry = bookEntry.next
						}

						ppEntry.listHead = bookEntry
						e.curOrderId++
						return e.curOrderId
					}
				}

				// We have exhausted all orders at the askMin Price point. Move
				// on to the next Price level.
				ppEntry.listHead = nil
				e.askMin++
				ppEntry = &e.pricePoints[e.askMin]

				if uint64(price) < e.askMin {
					break
				}
			}
		}

		e.curOrderId++
		entry := &e.bookEntries[e.curOrderId]
		entry.size = orderSize
		entry.trader = order.Trader
		ppInsertOrder(&e.pricePoints[price], entry)

		if e.bidMax < uint64(price) {
			e.bidMax = uint64(price)
		}

		return e.curOrderId
	} else { // Sell order.
		// Look for outstanding Buy orders that cross with the incoming order.
		if uint64(price) <= e.bidMax {
			ppEntry := &e.pricePoints[e.bidMax]

			for {
				bookEntry := ppEntry.listHead

				for bookEntry != nil {
					if bookEntry.size < orderSize {
						execute(e.Execute, order.Symbol, bookEntry.trader, order.Trader, price, bookEntry.size)

						orderSize -= bookEntry.size
						bookEntry = bookEntry.next
					} else {
						execute(e.Execute, order.Symbol, bookEntry.trader, order.Trader, price, orderSize)

						if bookEntry.size > orderSize {
							bookEntry.size -= orderSize
						} else {
							bookEntry = bookEntry.next
						}

						ppEntry.listHead = bookEntry
						e.curOrderId++
						return e.curOrderId
					}
				}

				// We have exhausted all orders at the bidMax Price point. Move
				// on to the next Price level.
				ppEntry.listHead = nil
				e.bidMax--
				ppEntry = &e.pricePoints[e.bidMax]

				if uint64(price) > e.bidMax {
					break
				}
			}
		}

		e.curOrderId++
		entry := &e.bookEntries[e.curOrderId]
		entry.size = orderSize
		entry.trader = order.Trader
		ppInsertOrder(&e.pricePoints[price], entry)

		if e.askMin > uint64(price) {
			e.askMin = uint64(price)
		}

		return e.curOrderId
	}
}

func (e *Engine) Cancel(orderID OrderId) {
	if e.M != nil {
		e.M.Lock()
		defer e.M.Unlock()
	}

	e.bookEntries[orderID].size = 0
}

func (e *Engine) PrintPriceLevels() {
	for price, point := range e.pricePoints {
		p := point.listHead
		i := 0
		if p != nil {
			for ; p != nil; i++ {
				p = p.next
			}
			fmt.Printf("%d: %d\n", price, i)
		}
	}
}

// Report trade execution.
func execute(hook func(Execution), symbol, buyTrader, sellTrader string, price Price, size Size) {
	if hook == nil {
		return // No callback defined.
	}

	if size == 0 {
		return // Skip orders that have been cancelled.
	}

	var exec Execution = Execution{Symbol: symbol, Price: price, Size: size}

	exec.Side = Bid
	exec.Trader = buyTrader

	hook(exec) // Report the buy-Side trade.

	exec.Side = Ask
	exec.Trader = sellTrader
	hook(exec) // Report the sell-Side trade.
}

// Insert a new order book entry at the tail of the Price point list.
func ppInsertOrder(ppEntry *pricePoint, entry *orderBookEntry) {
	if ppEntry.listHead != nil {
		ppEntry.listTail.next = entry
	} else {
		ppEntry.listHead = entry
	}
	ppEntry.listTail = entry
}

func NewEngine(mutex *sync.Mutex) Engine {
	eng := Engine{M: mutex}
	eng.pricePoints = new([uint(maxPrice) + 1]pricePoint)
	eng.bookEntries = new([maxNumOrders]orderBookEntry)
	return eng
}
