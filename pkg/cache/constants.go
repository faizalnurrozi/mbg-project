package cache

import "time"

const (
	// DefaultCacheTTL is the default cache time-to-live (5 minutes)
	DefaultCacheTTL = 5 * time.Minute
	
	// Short TTL for frequently changing data (1 minute)
	ShortCacheTTL = 1 * time.Minute
	
	// Long TTL for rarely changing data (30 minutes)
	LongCacheTTL = 30 * time.Minute
)
