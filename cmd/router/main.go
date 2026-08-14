package main

import (
	"fmt"

	"github.com/LYH2263/go-route-table/internal/httpx"
)

func main() {
	m := httpx.NewMux()
	fmt.Println(m.Match("/"))
}
