package httpx

import (
	"github.com/LYH2263/go-route-table/internal/model"
	"github.com/LYH2263/go-route-table/internal/route"
)

type Mux struct{ T *route.Table }

func NewMux() *Mux { return &Mux{T: route.New()} }

func (m *Mux) Handle(r model.Route) { m.T.Insert(r.Pattern, r.Name) }

func (m *Mux) Match(path string) (string, bool) { return m.T.Lookup(path) }
