package httptransport

import (
	"fmt"
	"net/url"
)

type Page struct {
	Cursor  string
	Limit   int
	Sort    string
	Filters map[string]string
}

func parsePage(q url.Values) Page {
	limit := 20
	if q.Get("limit") != "" {
		if _, err := fmt.Sscanf(q.Get("limit"), "%d", &limit); err != nil {
			limit = 20
		}
	}
	if limit < 1 {
		limit = 1
	}
	if limit > 100 {
		limit = 100
	}
	return Page{Cursor: q.Get("cursor"), Limit: limit, Sort: q.Get("sort"), Filters: map[string]string{"skill": q.Get("skill"), "status": q.Get("status")}}
}
