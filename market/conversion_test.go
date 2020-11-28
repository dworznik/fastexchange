package market

import (
	"testing"
)

func TestOrderbook(t *testing.T) {
	//g := goblin.Goblin(t)
	//RegisterFailHandler(func(m string, _ ...int) { g.Fail(m) })
	//
	//g.Describe("toUint", func() {
	//	g.It("Should round decimals and convert to integer", func() {
	//		num, _ := decimal.NewFromString("2500.123456789123")
	//		Ω(toUint(num, 5, decimal.New(1, 5))).Should(Equal(uint64(250012346)))
	//	})
	//
	//	g.It("Should convert to integer", func() {
	//		num, _ := decimal.NewFromString("1234.010")
	//		Ω(toUint(num, 5, decimal.New(1, 5))).Should(Equal(uint64(123401000)))
	//	})
	//
	//	g.It("Should fit max uint64", func() {
	//		num, _ := decimal.NewFromString("18446744073709551615")
	//		ret, err := toUint(num, 0, decimal.NewFromInt(1))
	//		Ω(err).Should(BeNil())
	//		Ω(ret).Should(Equal(uint64(math.MaxUint64)))
	//	})
	//
	//	g.It("Should fit max uint64 after converting to decimals", func() {
	//		num, _ := decimal.NewFromString("1844674407370955161.5")
	//		ret, err := toUint(num, 1, decimal.NewFromInt(10))
	//		Ω(err).Should(BeNil())
	//		Ω(ret).Should(Equal(uint64(math.MaxUint64)))
	//	})
	//
	//	g.It("Should return error when val overflows", func() {
	//		num, _ := decimal.NewFromString("18446744073709551616")
	//		ret, err := toUint(num, 0, decimal.NewFromInt(1))
	//		Ω(err.Error()).Should(Equal("val overflows uint64"))
	//		Ω(ret).Should(Equal(uint64(math.MaxUint64)))
	//	})
	//
	//	g.It("Should return error when val overflows", func() {
	//		num, _ := decimal.NewFromString("1844674407370955.1616")
	//		ret, err := toUint(num, 4, decimal.NewFromInt(10000))
	//		Ω(err.Error()).Should(Equal("val overflows uint64"))
	//		Ω(ret).Should(Equal(uint64(math.MaxUint64)))
	//	})
	//})
	//
	//g.Describe("toDecimal", func() {
	//	g.It("Should convert to decimal ", func() {
	//		wat, _ := decimal.NewFromString("990090.12345")
	//		Ω(toDecimal(int64(99009012345), 5, decimal.New(1, 5)).Equal(wat)).
	//			Should(BeTrue())
	//	})
	//	g.It("Should convert to decimal (string)", func() {
	//		Ω(toDecimal(int64(99009012345), 5, decimal.New(1, 5)).String()).
	//			Should(Equal("990090.12345"))
	//	})
	//})
	//
	//g.Describe("toString", func() {
	//	g.It("Should convert to string", func() {
	//		Ω(toString(123456789012312345)).Should(Equal("1234567890123.12345"))
	//	})
	//})
	//
	//g.Describe("PriceIn", func() {
	//	g.It("convert", func() {
	//		market := NewMarket("xxx", "zzz", 4, 8)
	//		price, _ := decimal.NewFromString("1003.15839876")
	//		Ω(market.PriceIn(price)).Should(Equal(uint64(100315839876)))
	//	})
	//
	//	g.It("round and convert", func() {
	//		market := NewMarket("xxx", "zzz", 4, 8)
	//		price, _ := decimal.NewFromString("1.0012456999999")
	//		Ω(market.PriceIn(price)).Should(Equal(uint64(100124570)))
	//	})
	//
	//	g.It("should fit uint64", func() {
	//		market := NewMarket("xxx", "zzz", 4, 8)
	//		price, _ := decimal.NewFromString("184467440737.09551615")
	//		Ω(market.PriceIn(price)).Should(Equal(uint64(math.MaxUint64)))
	//	})
	//
	//	g.It("should not overflow", func() {
	//		market := NewMarket("xxx", "zzz", 4, 8)
	//		price, _ := decimal.NewFromString("184467440737.09551616")
	//		ret, err := market.PriceIn(price)
	//		Ω(err.Error()).Should(Equal("val overflows uint64"))
	//		Ω(ret).Should(Equal(uint64(math.MaxUint64)))
	//	})
	//})
	//
	//g.Describe("AmountIn", func() {
	//	g.It("convert", func() {
	//		market := NewMarket("xxx", "zzz", 4, 8)
	//		price, _ := decimal.NewFromString("1003.0900")
	//		Ω(market.AmountIn(price)).Should(Equal(uint64(10030900)))
	//	})
	//
	//	g.It("round and convert", func() {
	//		market := NewMarket("xxx", "zzz", 4, 8)
	//		price, _ := decimal.NewFromString("1.0012456999999")
	//		Ω(market.AmountIn(price)).Should(Equal(uint64(10012)))
	//	})
	//})
}
