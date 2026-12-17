package main

import "time"

type RateLimiter struct {
	tokens chan struct{}
	refillTime time.Duration
}

func NewRateLimiter(ratelimit int, refillTime time.Duration) *RateLimiter {
	rl := &RateLimiter{
		tokens: make(chan struct{}, ratelimit),
		refillTime: refillTime,
	}
	for range ratelimit {
		rl.tokens <- struct{}{}// we sent empty struct instead of any type of value here because we just need to send a signal to the channel that a token is available, and we don't need to store any actual data. Using an empty struct saves memory and is more efficient.
	}
	return rl
}
