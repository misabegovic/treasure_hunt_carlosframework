package core

import (
	"strconv"
)

// Pager is one page of a list with a page strip, for the pagination
// partial: Page counts from one.
type Pager struct {
	Page, PerPage, Total int
}

// PageItem is one control on the page strip.
type PageItem struct {
	Label   string
	Href    string
	Current bool
	Rel     string
}

// NewPager clamps a requested page to the list's pages.
func NewPager(requested string, perPage, total int) Pager {
	page, err := strconv.Atoi(requested)
	if err != nil || page < 1 {
		page = 1
	}
	pager := Pager{Page: page, PerPage: perPage, Total: total}
	if last := pager.Pages(); last > 0 && page > last {
		pager.Page = last
	}
	return pager
}

// Pages is how many pages the list fills.
func (pager Pager) Pages() int {
	return (pager.Total + pager.PerPage - 1) / pager.PerPage
}

// Offset is how many rows come before this page.
func (pager Pager) Offset() int { return (pager.Page - 1) * pager.PerPage }

// Bounds are the window of rows this page shows out of the list.
func (pager Pager) Bounds() (from, to int) {
	from = min(pager.Offset(), pager.Total)
	return from, min(from+pager.PerPage, pager.Total)
}

// Items are the strip's controls, each page's link made by href; none
// when everything fits on one page.
func (pager Pager) Items(href func(page int) string) []PageItem {
	if pager.Pages() < 2 {
		return nil
	}
	var items []PageItem
	if pager.Page > 1 {
		items = append(items, PageItem{Label: "Previous",
			Href: href(pager.Page - 1), Rel: "prev"})
	}
	for page := 1; page <= pager.Pages(); page++ {
		items = append(items, PageItem{Label: strconv.Itoa(page),
			Href: href(page), Current: page == pager.Page})
	}
	if pager.Page < pager.Pages() {
		items = append(items, PageItem{Label: "Next",
			Href: href(pager.Page + 1), Rel: "next"})
	}
	return items
}

// End is the position of this page's last row in the list.
func (pager Pager) End() int {
	_, to := pager.Bounds()
	return to
}
