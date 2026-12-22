package memory_test

import (
	"context"
	"testing"
	"time"

	"github.com/Kabhyan-Technologies/Anvil/adapters/driven/memory"
)

func TestCacheTTLExpiration(t *testing.T) {
	ctx := context.Background()
	clk := memory.NewFixedClock(time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC))
	cache := memory.NewCache(clk)

	if err := cache.Set(ctx, "k1", []byte("val1"), 5*time.Second); err != nil {
		t.Fatal(err)
	}

	got, ok, err := cache.Get(ctx, "k1")
	if err != nil || !ok || string(got) != "val1" {
		t.Fatalf("expected cache hit with val1, got ok=%v val=%q err=%v", ok, got, err)
	}

	clk.Advance(6 * time.Second)
	_, ok, err = cache.Get(ctx, "k1")
	if err != nil || ok {
		t.Fatalf("expected cache miss after TTL expiry, got ok=%v err=%v", ok, err)
	}
}
