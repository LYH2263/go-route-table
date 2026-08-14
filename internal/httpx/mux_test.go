package httpx_test

import (
	"testing"

	"github.com/LYH2263/go-route-table/internal/httpx"
	"github.com/LYH2263/go-route-table/internal/model"
)

func TestEmptyMatch(t *testing.T) {
	m := httpx.NewMux()
	if _, ok := m.Match("/"); ok {
		t.Fatal("empty table")
	}
}

func TestInsertMatch(t *testing.T) {
	m := httpx.NewMux()
	m.Handle(model.Route{Pattern: "/v1", Name: "v1"})
	if name, ok := m.Match("/v1"); !ok || name != "v1" {
		t.Fatalf("%s %v", name, ok)
	}
}
