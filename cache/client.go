// Package cache is a simple wrapper around a memcache client
//
//go:generate mockgen -source=$GOFILE -destination=$PWD/mocks/${GOFILE} -package=mocks
package cache

import (
	"github.com/bradfitz/gomemcache/memcache"
	"strconv"
)

const KeyPrefix = "fex:"
const NonceKeyPrefix = KeyPrefix + "nonce:"

type Client struct {
	Memcache
}

type Memcache interface {
	Set(item *memcache.Item) error
	Get(key string) (item *memcache.Item, err error)
	Add(item *memcache.Item) error
	Replace(item *memcache.Item) error
	CompareAndSwap(item *memcache.Item) error
	Delete(key string) error
	DeleteAll() error
	Increment(key string, delta uint64) (newValue uint64, err error)
	Decrement(key string, delta uint64) (newValue uint64, err error)
}

func NewClient(client Memcache) *Client {
	return &Client{client}
}

func (c *Client) GetUint(key string) (val uint64, err error) {
	it, err := c.Get(key)
	if err != nil {
		return 0, err
	}
	val, err = strconv.ParseUint(string(it.Value), 10, 64)
	return val, err
}

func (c *Client) SetUint(key string, val uint64) (err error) {
	return c.Set(&memcache.Item{Key: key, Value: []byte(strconv.FormatUint(val, 10))})
}

func (c *Client) GetString(key string) (val string, err error) {
	it, err := c.Get(key)
	if err != nil {
		return
	}
	val = string(it.Value)
	return val, err
}
