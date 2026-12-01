package resend

import (
	"context"
	"sync"
	"testing"

	"github.com/dn2182/MailDatos/api/internal/usecase/provider"
)

// domainKeyLookup simulates the store-backed lookup NewProvider wraps in
// main.go: a per-domain key map plus a call counter/log to assert which
// domain each resolution asked for.
func domainKeyLookup(keys map[string]string) func(context.Context, string) string {
	return func(_ context.Context, domain string) string {
		return keys[domain]
	}
}

func TestNewProviderResolvesPerDomain(t *testing.T) {
	provider := NewProvider(domainKeyLookup(map[string]string{
		"dom1.test": "re_key_one",
		"dom2.test": "re_key_two",
	}))

	c1 := provider(context.Background(), "dom1.test")
	c2 := provider(context.Background(), "dom2.test")
	if c1 == nil || c2 == nil {
		t.Fatalf("expected non-nil clients, got c1=%v c2=%v", c1, c2)
	}
	if c1 == c2 {
		t.Fatalf("expected distinct clients for distinct key values")
	}
}

func TestNewProviderSharesClientForDuplicateKeyValues(t *testing.T) {
	provider := NewProvider(domainKeyLookup(map[string]string{
		"dom1.test": "re_shared",
		"dom2.test": "re_shared",
	}))

	c1 := provider(context.Background(), "dom1.test")
	c2 := provider(context.Background(), "dom2.test")
	if c1 == nil || c2 == nil {
		t.Fatalf("expected non-nil clients, got c1=%v c2=%v", c1, c2)
	}
	if c1 != c2 {
		t.Fatalf("expected duplicate key values to share one cached client")
	}
}

func TestNewProviderRebuildsOnChangedKeyValue(t *testing.T) {
	var mu sync.Mutex
	key := "re_before"
	provider := NewProvider(func(context.Context, string) string {
		mu.Lock()
		defer mu.Unlock()
		return key
	})

	before := provider(context.Background(), "dom1.test")
	mu.Lock()
	key = "re_after"
	mu.Unlock()
	after := provider(context.Background(), "dom1.test")

	if before == nil || after == nil {
		t.Fatalf("expected non-nil clients, got before=%v after=%v", before, after)
	}
	if before == after {
		t.Fatalf("expected a rotated key value to produce a new client")
	}
}

func TestNewProviderEmptyKeyReturnsNilClient(t *testing.T) {
	provider := NewProvider(domainKeyLookup(nil))

	if c := provider(context.Background(), "unconfigured.test"); c != nil {
		t.Fatalf("expected nil client for an unresolved domain, got %v", c)
	}
}

func TestStaticProviderIgnoresDomain(t *testing.T) {
	c := &client{}
	resolve := provider.StaticProvider(c)

	if got := resolve(context.Background(), "dom1.test"); got != c {
		t.Fatalf("StaticProvider changed client across domains: %v", got)
	}
	if got := resolve(context.Background(), "dom2.test"); got != c {
		t.Fatalf("StaticProvider changed client across domains: %v", got)
	}
}
