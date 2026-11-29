package mal

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMutationRequiresStatusAndAllowsExplicitZero(t *testing.T) {
	for _, body := range []string{"", "  ", "null", "{}", `{"status":`} {
		t.Run(body, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
			defer srv.Close()
			c := NewClient("fixture", WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
			zero := 0
			if _, _, err := c.Manga.UpdateStatus(context.Background(), 1, &UpdateMangaStatusInput{Score: &zero}); err == nil {
				t.Fatal("invalid mutation response accepted")
			}
		})
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			w.WriteHeader(204)
			return
		}
		fmt.Fprint(w, `{"status":"reading","score":0,"num_chapters_read":0}`)
	}))
	defer srv.Close()
	c := NewClient("fixture", WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
	zero := 0
	if row, _, err := c.Manga.UpdateStatus(context.Background(), 1, &UpdateMangaStatusInput{Score: &zero}); err != nil || row.Score != 0 {
		t.Fatalf("valid zero score rejected: %+v %v", row, err)
	}
	if _, err := c.Manga.DeleteStatus(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
}
