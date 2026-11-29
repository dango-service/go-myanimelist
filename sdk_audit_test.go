package mal

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuditSDKMALEmpty200MustNotConfirmMutation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }))
	defer srv.Close()
	c := NewClient("fixture", WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
	progress := 7
	row, _, err := c.Manga.UpdateStatus(context.Background(), 123, &UpdateMangaStatusInput{NumChaptersRead: &progress})
	if err == nil {
		t.Fatalf("empty HTTP 200 accepted as confirmed manga update: status=%+v", row)
	}
}
