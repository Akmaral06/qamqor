package pagination

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/gin-gonic/gin"
)

func contextWithQuery(rawQuery string) *gin.Context {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = &http.Request{URL: &url.URL{RawQuery: rawQuery}}
	return c
}

func TestFromQuery_Defaults(t *testing.T) {
	c := contextWithQuery("")
	p := FromQuery(c, map[string]string{"created_at": "c.created_at"}, "c.created_at")

	if p.Page != DefaultPage {
		t.Errorf("expected default page %d, got %d", DefaultPage, p.Page)
	}
	if p.PageSize != DefaultPageSize {
		t.Errorf("expected default page size %d, got %d", DefaultPageSize, p.PageSize)
	}
	if p.Sort != "c.created_at" {
		t.Errorf("expected default sort column, got %q", p.Sort)
	}
}

func TestFromQuery_PageSizeClampedToMax(t *testing.T) {
	c := contextWithQuery("page_size=9999")
	p := FromQuery(c, nil, "c.created_at")

	if p.PageSize != MaxPageSize {
		t.Errorf("expected page size clamped to %d, got %d", MaxPageSize, p.PageSize)
	}
}

func TestFromQuery_InvalidPageFallsBackToDefault(t *testing.T) {
	for _, raw := range []string{"page=0", "page=-5", "page=not-a-number"} {
		c := contextWithQuery(raw)
		p := FromQuery(c, nil, "c.created_at")
		if p.Page != DefaultPage {
			t.Errorf("query %q: expected default page %d, got %d", raw, DefaultPage, p.Page)
		}
	}
}

func TestFromQuery_SortWhitelistAndDescending(t *testing.T) {
	allowed := map[string]string{"title": "c.title"}

	c := contextWithQuery("sort=title")
	p := FromQuery(c, allowed, "c.created_at")
	if p.Sort != "c.title" {
		t.Errorf("expected whitelisted sort column, got %q", p.Sort)
	}

	c = contextWithQuery("sort=-title")
	p = FromQuery(c, allowed, "c.created_at")
	if p.Sort != "c.title DESC" {
		t.Errorf("expected descending sort column, got %q", p.Sort)
	}

	c = contextWithQuery("sort=; DROP TABLE cases;--")
	p = FromQuery(c, allowed, "c.created_at")
	if p.Sort != "c.created_at" {
		t.Errorf("expected an unknown sort column to fall back to the default, got %q", p.Sort)
	}
}

func TestOffsetAndLimit(t *testing.T) {
	p := Params{Page: 3, PageSize: 20}
	if got := p.Offset(); got != 40 {
		t.Errorf("expected offset 40, got %d", got)
	}
	if got := p.Limit(); got != 20 {
		t.Errorf("expected limit 20, got %d", got)
	}
}

func TestBuildMeta_ExactMultiple(t *testing.T) {
	meta := BuildMeta(Params{Page: 1, PageSize: 10}, 30)
	if meta.TotalPages != 3 {
		t.Errorf("expected 3 total pages for 30 items / 10 per page, got %d", meta.TotalPages)
	}
}

func TestBuildMeta_RoundsUpPartialPage(t *testing.T) {
	meta := BuildMeta(Params{Page: 1, PageSize: 10}, 21)
	if meta.TotalPages != 3 {
		t.Errorf("expected 3 total pages for 21 items / 10 per page, got %d", meta.TotalPages)
	}
}

func TestBuildMeta_ZeroItemsStillHasOnePage(t *testing.T) {
	meta := BuildMeta(Params{Page: 1, PageSize: 10}, 0)
	if meta.TotalPages != 1 {
		t.Errorf("expected at least 1 total page even with zero items, got %d", meta.TotalPages)
	}
	if meta.TotalItems != 0 {
		t.Errorf("expected TotalItems 0, got %d", meta.TotalItems)
	}
}
