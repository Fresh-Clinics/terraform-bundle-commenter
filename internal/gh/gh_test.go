package gh

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/google/go-github/v60/github"
	"go.uber.org/zap"
)

func TestDeleteExistingCommentsReadsEveryPage(t *testing.T) {
	var deleted []string
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			deleted = append(deleted, r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:])
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.URL.Query().Get("page") == "2" {
			fmt.Fprint(w, `[{"id":3,"body":"mine"}]`)
			return
		}
		w.Header().Set("Link", fmt.Sprintf(`<%s%s?page=2>; rel="next"`, server.URL, r.URL.Path))
		fmt.Fprint(w, `[{"id":1,"body":"mine"},{"id":2,"body":"theirs"}]`)
	}))
	defer server.Close()

	api := github.NewClient(nil)
	api.BaseURL, _ = url.Parse(server.URL + "/")
	client := &Client{gh: api, logger: zap.NewNop()}

	count, err := client.DeleteExistingComments(context.Background(), "o", "r", 7, func(body string) bool { return body == "mine" })
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(deleted, ","); count != 2 || got != "1,3" {
		t.Errorf("deleted %d comments (%s), want 2 (1,3)", count, got)
	}
}
