package web

import (
	"net/url"
	"strconv"
	"strings"
)

// TableQuery is the state of a server-side table: search, sort, direction and page, read from and written to the
// query string so every view of a table is a URL that can be shared, reloaded and navigated back to.
type TableQuery struct {
	Search     string
	Sort       string // always one of the keys passed to ParseTableQuery
	Descending bool
	Page       int // 1-based
	PageSize   int
	Filters    url.Values // any other parameters, kept in links so filters survive sorting and paging
}

// ParseTableQuery reads a TableQuery from values. sorts lists the allowed sort keys, the first being the default;
// an unknown key falls back to it, so a sort key never reaches SQL unchecked.
func ParseTableQuery(values url.Values, sorts []string, defaultDescending bool, pageSize int) TableQuery {
	q := TableQuery{Search: strings.TrimSpace(values.Get("q")), Sort: sorts[0], Descending: defaultDescending, Page: 1, PageSize: pageSize, Filters: url.Values{}}
	for _, s := range sorts {
		if values.Get("sort") == s {
			q.Sort = s
			q.Descending = values.Get("dir") == "desc"
		}
	}
	if p, err := strconv.Atoi(values.Get("page")); err == nil && p > 1 {
		q.Page = p
	}
	for k, v := range values {
		switch k {
		case "q", "sort", "dir", "page":
		default:
			q.Filters[k] = v
		}
	}
	return q
}

// SearchPtr is the search as sqlc's optional parameter: nil when empty.
func (q TableQuery) SearchPtr() *string {
	if q.Search == "" {
		return nil
	}
	return &q.Search
}

// Offset is the row offset of the current page.
func (q TableQuery) Offset() int32 { return int32((q.Page - 1) * q.PageSize) }

// Limit is the page size as sqlc's parameter type.
func (q TableQuery) Limit() int32 { return int32(q.PageSize) }

// Pages is the number of pages for total rows, at least 1.
func (q TableQuery) Pages(total int64) int {
	return max(1, int((total+int64(q.PageSize)-1)/int64(q.PageSize)))
}

// Values encodes the query, omitting defaults, for building links.
func (q TableQuery) Values() url.Values {
	v := url.Values{}
	for k, vs := range q.Filters {
		v[k] = vs
	}
	if q.Search != "" {
		v.Set("q", q.Search)
	}
	v.Set("sort", q.Sort)
	if q.Descending {
		v.Set("dir", "desc")
	} else {
		v.Set("dir", "asc")
	}
	if q.Page > 1 {
		v.Set("page", strconv.Itoa(q.Page))
	}
	return v
}

// WithSort returns the query sorted by key: toggling direction when it already is, back on page 1.
func (q TableQuery) WithSort(key string) TableQuery {
	if q.Sort == key {
		q.Descending = !q.Descending
	} else {
		q.Sort, q.Descending = key, false
	}
	q.Page = 1
	return q
}

// WithPage returns the query on page p.
func (q TableQuery) WithPage(p int) TableQuery {
	q.Page = p
	return q
}

// URL is path with the query's parameters.
func (q TableQuery) URL(path string) string {
	if enc := q.Values().Encode(); enc != "" {
		return path + "?" + enc
	}
	return path
}
