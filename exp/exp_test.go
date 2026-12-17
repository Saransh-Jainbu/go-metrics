package exp

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Saransh-Jainbu/go-metrics"
)

// A registry that holds a healthcheck used to panic the expvar handler.
func TestHandlerSkipsHealthcheck(t *testing.T) {
	r := metrics.NewRegistry()
	c := metrics.NewCounter()
	c.Inc(3)
	_ = r.Register("hits", c)
	_ = r.Register("db", metrics.NewHealthcheck(func(h metrics.Healthcheck) { h.Healthy() }))

	rec := httptest.NewRecorder()
	ExpHandler(r).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/metrics", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"hits": 3`) {
		t.Fatalf("counter missing from %s", rec.Body.String())
	}
}
