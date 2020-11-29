package middleware_test

import (
	"github.com/bradfitz/gomemcache/memcache"
	"github.com/dworznik/fastexchange/cache"
	"github.com/dworznik/fastexchange/middleware"
	"github.com/dworznik/fastexchange/mocks"
	"github.com/franela/goblin"
	"github.com/golang/mock/gomock"
	"github.com/labstack/echo/v4"
	. "github.com/onsi/gomega"
	"net/http"
	"testing"
)

func TestNonceCheck(t *testing.T) {
	logger, _ := initLogger()
	g := goblin.Goblin(t)
	RegisterFailHandler(func(m string, _ ...int) { g.Fail(m) })

	g.Describe("Nonce check", func() {
		var (
			ctrl         *gomock.Controller
			mockMemcache *mocks.MockMemcache
			e            *echo.Echo
		)

		g.BeforeEach(func() {
			ctrl = gomock.NewController(t)
			mockMemcache = mocks.NewMockMemcache(ctrl)
			e = echo.New()
		})

		g.AfterEach(func() {
			ctrl.Finish()
		})

		g.It("should accept valid nonce header", func() {
			req, _, c, h := newReq(e, http.MethodPost, "/", "")

			mockMemcache.EXPECT().Get(gomock.Any()).Times(1).Return(&memcache.Item{Value: []byte("100")}, nil)
			mockMemcache.EXPECT().CompareAndSwap(gomock.Any()).Times(1).Return(nil)

			req.Header.Set("FEX-API-User", "0x5674d7e97b72773f637c5336355fa51caa0d079c")
			req.Header.Set("FEX-API-Nonce", "123")

			he := middleware.NonceCheck(cache.NewClient(mockMemcache), logger)(h)(c)
			Ω(he).Should(BeNil())
		})

		g.It("should reject missing nonce header", func() {
			req, _, c, h := newReq(e, http.MethodPost, "/", "")

			req.Header.Set("FEX-API-User", "0x5674d7e97b72773f637c5336355fa51caa0d079c")

			he := middleware.NonceCheck(cache.NewClient(mockMemcache), logger)(h)(c)
			Ω(he).Should(Not(BeNil()))
			Ω(he.Error()).Should(Equal("missing nonce header"))
		})

		g.It("should reject invalid nonce header", func() {
			req, _, c, h := newReq(e, http.MethodPost, "/", "")

			req.Header.Set("FEX-API-User", "0x5674d7e97b72773f637c5336355fa51caa0d079c")
			req.Header.Set("FEX-API-Nonce", "xdfa")

			he := middleware.NonceCheck(cache.NewClient(mockMemcache), logger)(h)(c)
			Ω(he).Should(Not(BeNil()))
			Ω(he.Error()).Should(Equal("invalid nonce header"))
		})

		g.It("should fetch the last nonce from mockMemcache", func() {
			req, _, c, h := newReq(e, http.MethodPost, "/", "")

			const addr = "0x5674d7e97b72773f637c5336355fa51caa0d079c"
			req.Header.Set("FEX-API-User", addr)
			req.Header.Set("FEX-API-Nonce", "123")

			mockMemcache.EXPECT().Get(cache.NonceKeyPrefix+addr).Times(1).Return(&memcache.Item{Value: []byte("100")}, nil)
			mockMemcache.EXPECT().CompareAndSwap(gomock.Any()).Times(1).Return(nil)

			he := middleware.NonceCheck(cache.NewClient(mockMemcache), logger)(h)(c)
			Ω(he).Should(BeNil())
		})

		g.It("should accept any nonce if the last nonce is missing", func() {
			req, _, c, h := newReq(e, http.MethodPost, "/", "")

			const addr = "0x5674d7e97b72773f637c5336355fa51caa0d079c"
			req.Header.Set("FEX-API-User", addr)
			req.Header.Set("FEX-API-Nonce", "123")

			key := cache.NonceKeyPrefix + addr

			mockMemcache.EXPECT().Get(key).Times(1).Return(nil, memcache.ErrCacheMiss)
			mockMemcache.EXPECT().Set(gomock.Eq(&memcache.Item{Key: key, Value: []byte("123")})).Times(1).Return(nil)

			he := middleware.NonceCheck(cache.NewClient(mockMemcache), logger)(h)(c)
			Ω(he).Should(BeNil())
		})

		g.It("should accept a higher nonce", func() {
			req, _, c, h := newReq(e, http.MethodPost, "/", "")

			const addr = "0x5674d7e97b72773f637c5336355fa51caa0d079c"
			req.Header.Set("FEX-API-User", addr)
			req.Header.Set("FEX-API-Nonce", "123")

			key := cache.NonceKeyPrefix + addr

			mockMemcache.EXPECT().Get(key).Times(1).Return(&memcache.Item{Key: key, Value: []byte("10")}, nil)
			mockMemcache.EXPECT().CompareAndSwap(&memcache.Item{Key: key, Value: []byte("123")}).Times(1).Return(nil)

			he := middleware.NonceCheck(cache.NewClient(mockMemcache), logger)(h)(c)
			Ω(he).Should(BeNil())
		})

		g.It("should reject a lower nonce", func() {
			req, _, c, h := newReq(e, http.MethodPost, "/", "")

			const addr = "0x5674d7e97b72773f637c5336355fa51caa0d079c"
			req.Header.Set("FEX-API-User", addr)
			req.Header.Set("FEX-API-Nonce", "123")

			mockMemcache.EXPECT().Get(cache.NonceKeyPrefix+addr).Times(1).Return(&memcache.Item{Value: []byte("200")}, nil)

			he := middleware.NonceCheck(cache.NewClient(mockMemcache), logger)(h)(c)
			Ω(he).Should(Not(BeNil()))
			Ω(he.Error()).Should(Equal("nonce too low"))
		})
	})
}
