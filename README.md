# FastExchange

A limit-order matching engine fronted by an HTTP (Echo) API, with Memcache-backed nonce/signature authentication.

## Design

The matching engine pre-allocates two large fixed arrays at startup — one indexed directly by price level and one acting as an arena of order entries — so that submitting and matching orders requires no heap allocation on the hot path. Orders rest as linked-list nodes within the price-indexed array and are matched in price-time priority, with the inside of the book tracked by `askMin`/`bidMax` to bound matching scans.
