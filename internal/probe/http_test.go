package probe

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pksorensen/pks-agent-pulse/internal/model"
)

// The connection itself is what is refused, whatever a name lookup said earlier.
func TestMeasureNeverReachesALocalServer(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits++ }))
	defer srv.Close()
	port := srv.URL[strings.LastIndex(srv.URL, ":"):]
	// A proxy would make the check see the proxy's address, not the target's.
	t.Setenv("HTTP_PROXY", srv.URL)
	for _, url := range []string{srv.URL, "http://localhost" + port} {
		o := NewHTTP(5*time.Second).Measure(context.Background(), model.Target{ID: "home", URL: url})
		if o.Status != 0 || !strings.Contains(o.Error, "private or local") {
			t.Errorf("%s: %+v", url, o)
		}
	}
	if hits != 0 {
		t.Fatalf("the local server was reached %d times", hits)
	}
}
