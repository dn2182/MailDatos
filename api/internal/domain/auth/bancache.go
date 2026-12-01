package auth

import (
	"sync"
	"time"
)

// BanCache is the in-memory active-ban set shared by the SMTP, IMAP, and API
// listeners. Checked at connection accept — a banned IP costs a map lookup.
// Warmed from sp_ip_ban_active_set at boot, updated on every new ban.
type BanCache struct {
	mu   sync.RWMutex
	bans map[string]time.Time // ip → banned_until (far future = permanent)
}

func NewBanCache() *BanCache {
	return &BanCache{bans: make(map[string]time.Time)}
}

func (c *BanCache) IsBanned(ip string) bool {
	c.mu.RLock()
	until, ok := c.bans[ip]
	c.mu.RUnlock()
	if !ok {
		return false
	}
	if time.Now().After(until) {
		c.mu.Lock()
		delete(c.bans, ip)
		c.mu.Unlock()
		return false
	}
	return true
}

func (c *BanCache) Ban(ip string, until time.Time) {
	c.mu.Lock()
	c.bans[ip] = until
	c.mu.Unlock()
}

func (c *BanCache) Lift(ip string) {
	c.mu.Lock()
	delete(c.bans, ip)
	c.mu.Unlock()
}

func (c *BanCache) Replace(entries map[string]time.Time) {
	c.mu.Lock()
	c.bans = entries
	c.mu.Unlock()
}
