package perf

const (
	maxPrice      uint64 = 1000000
	minPrice             = 1
	maxLiveOrders uint64 = 65535
	maxNumOrders  uint   = 1000000000
)

type Side int

const (
	Bid Side = iota
	Ask
)

type Order struct {
	Symbol string
	Trader string
	Side   Side
	Price  uint64
	Size   uint64
}

var curOrderId uint64 // Monotonically-increasing orderID.
var askMin uint64     // Minimum Ask Price.
var bidMax uint64     // Maximum Bid Price.

type pricePoint struct {
	listHead *orderBookEntry
	listTail *orderBookEntry
}

type orderBookEntry struct {
	size   uint64
	next   *orderBookEntry
	trader string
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

var bookEntries *[maxNumOrders]orderBookEntry

var pBookEntries *[maxNumOrders]*orderBookEntry

var pricePoints [uint(maxPrice) + 1]pricePoint

func OrderNoAlloc(order Order) uint64 {
	curOrderId++
	var orderPrice = order.Price
	var orderSize = order.Size
	entry := &bookEntries[curOrderId]
	entry.size = orderSize
	entry.trader = order.Trader
	ppInsertOrder(&pricePoints[orderPrice], entry)

	if bidMax < uint64(orderPrice) {
		bidMax = uint64(orderPrice)
	}

	return curOrderId
}

func OrderAlloc(order Order) uint64 {
	curOrderId++
	var orderPrice = order.Price
	var orderSize = order.Size
	var orderTrader = order.Trader
	entry := orderBookEntry{size: orderSize, trader: orderTrader}
	pBookEntries[curOrderId] = &entry
	ppInsertOrder(&pricePoints[orderPrice], &entry)

	if bidMax < uint64(orderPrice) {
		bidMax = uint64(orderPrice)
	}

	return curOrderId
}
