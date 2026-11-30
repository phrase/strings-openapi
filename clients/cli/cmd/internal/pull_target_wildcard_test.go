package internal

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/antihax/optional"
	"github.com/phrase/phrase-go/v4"
)

func TestExpandWildcardTags(t *testing.T) {
	var query string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("page") == "1" {
			w.Header().Set("Link", fmt.Sprintf(`<%s/projects/proj1/tags?page=2>; rel=next`, "http://"+r.Host))
			fmt.Fprint(w, `[{"name":"Auth__Login__Widget"}]`)
			return
		}
		fmt.Fprint(w, `[{"name":"Auth__Login__Button"}]`)
	}))
	defer srv.Close()

	previousAuth := Auth
	Auth = context.Background()
	t.Cleanup(func() { Auth = previousAuth })

	cfg := phrase.NewConfiguration()
	cfg.BasePath = srv.URL
	client := phrase.NewAPIClient(cfg)

	newTarget := func(file, tags string) *Target {
		params := &PullParams{}
		params.Tags = optional.NewString(tags)
		return &Target{File: file, ProjectID: "proj1", Params: params}
	}

	target := newTarget("./<file_path>.json", "*")
	if err := target.expandWildcardTags(client); err != nil {
		t.Fatal(err)
	}
	if got := target.Params.Tags.Value(); got != "Auth__Login__Widget,Auth__Login__Button" {
		t.Errorf("tags = %q", got)
	}
	if !strings.Contains(query, "exclude_system_tags=true") {
		t.Errorf("system tags not excluded, query = %q", query)
	}

	explicit := newTarget("./<file_path>.json", "A,B")
	if err := explicit.expandWildcardTags(client); err != nil || explicit.Params.Tags.Value() != "A,B" {
		t.Errorf("explicit tags must stay untouched, got %q, %v", explicit.Params.Tags.Value(), err)
	}

	if err := newTarget("./en.json", "*").expandWildcardTags(client); err == nil {
		t.Error("expected error for * without placeholder")
	}
}
