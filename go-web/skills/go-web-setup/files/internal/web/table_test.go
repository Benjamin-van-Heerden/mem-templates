package web

import (
	"net/url"
	"testing"
)

func TestParseTableQueryRejectsUnknownSort(t *testing.T) {
	v, _ := url.ParseQuery("sort=password_hash;drop&dir=desc&page=3&q=+milk+&status=open")
	q := ParseTableQuery(v, []string{"created", "title"}, true, 20)
	if q.Sort != "created" || !q.Descending || q.Page != 3 || q.Search != "milk" || q.Filters.Get("status") != "open" {
		t.Fatalf("got %+v", q)
	}
	if got := q.Offset(); got != 40 {
		t.Errorf("offset = %d", got)
	}
}

func TestWithSortTogglesAndResetsPage(t *testing.T) {
	q := TableQuery{Sort: "title", Page: 4, PageSize: 20}
	if s := q.WithSort("title"); !s.Descending || s.Page != 1 {
		t.Errorf("toggle: %+v", s)
	}
	if s := q.WithSort("created"); s.Sort != "created" || s.Descending {
		t.Errorf("switch: %+v", s)
	}
	if got := q.Pages(41); got != 3 {
		t.Errorf("pages = %d", got)
	}
}
