package route_test

import (
	"testing"

	"github.com/LYH2263/go-route-table/internal/route"
)

func TestLookupEmpty(t *testing.T) {
	defer func() {
		if rec := recover(); rec != nil {
			t.Fatalf("panic: %v", rec)
		}
	}()
	tab := route.New()
	if _, ok := tab.Lookup("/x"); ok {
		t.Fatal()
	}
}
