package cast

import (
	"net/http"
	"testing"
	"time"
)

func TestCloseCancelsActiveStream(t *testing.T) {
	s, err := NewServer(t.Context(), "127.0.0.1:9")
	if err != nil {
		t.Fatal(err)
	}
	defer closeQuietly(s.srv)
	// Simulate a converter that is still using the request context.
	done := make(chan struct{})
	mux := s.srv.Handler.(*http.ServeMux)
	mux.HandleFunc("/stream", func(w http.ResponseWriter, r *http.Request) {
		defer close(done)
		if err := http.NewResponseController(w).Flush(); err != nil {
			t.Error(err)
			return
		}
		<-r.Context().Done()
	})
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+s.host+"/stream", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer closeQuietly(resp.Body)
	if err := s.Close(); err != nil {
		t.Error(err)
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("stream still running after closing server")
	}
}
