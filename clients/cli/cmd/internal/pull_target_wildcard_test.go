package internal

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/antihax/optional"
	"github.com/phrase/phrase-go/v4"
)

func TestExpandWildcardTags(t *testing.T) {
	const totalTags, perPage = 305, 100
	var queries []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queries = append(queries, r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		first, last := (page-1)*perPage, min(page*perPage, totalTags)
		if last < totalTags {
			w.Header().Set("Link", fmt.Sprintf("<http://%s/projects/proj1/tags?page=%d>; rel=next", r.Host, page+1))
		}
		items := []string{}
		for i := first; i < last; i++ {
			items = append(items, fmt.Sprintf(`{"name":"Tag__%d"}`, i))
		}
		fmt.Fprintf(w, "[%s]", strings.Join(items, ","))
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
	names := strings.Split(target.Params.Tags.Value(), ",")
	if len(names) != totalTags || names[0] != "Tag__0" || names[totalTags-1] != "Tag__304" {
		t.Errorf("got %d tags (%v ... %v), want %d", len(names), names[0], names[len(names)-1], totalTags)
	}
	if len(queries) != 4 {
		t.Errorf("requests = %d, want 4 pages", len(queries))
	}
	for _, query := range queries {
		if !strings.Contains(query, "exclude_system_tags=true") || !strings.Contains(query, "per_page=100") {
			t.Errorf("unexpected query %q", query)
		}
	}

	explicit := newTarget("./<file_path>.json", "A,B")
	if err := explicit.expandWildcardTags(client); err != nil || explicit.Params.Tags.Value() != "A,B" {
		t.Errorf("explicit tags must stay untouched, got %q, %v", explicit.Params.Tags.Value(), err)
	}

	if err := newTarget("./en.json", "*").expandWildcardTags(client); err == nil {
		t.Error("expected error for * without placeholder")
	}
}

func TestLocaleFilesFromLocaleTokenTags(t *testing.T) {
	params := &PullParams{}
	params.Tags = optional.NewString("Mod__Strings__LOCALE_NAME.lproj__Passkey,Mod__NoLocale")
	target := &Target{
		File:          "./<file_path>.strings",
		ProjectID:     "proj1",
		Params:        params,
		RemoteLocales: []*phrase.Locale{{Id: "1", Name: "en", Code: "en"}, {Id: "2", Name: "de", Code: "de"}},
	}

	if err := containsAmbiguousLocaleInformation(target); err != nil {
		t.Fatalf("locale information must come from the tag: %v", err)
	}

	files, err := target.LocaleFiles()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Fatalf("got %d files, want 2 (tag without locale part is skipped)", len(files))
	}
	for i, locale := range []string{"en", "de"} {
		want := "Mod/Strings/" + locale + ".lproj/Passkey.strings"
		if got := files[i].RelPath(); got != want {
			t.Errorf("path = %q, want %q", got, want)
		}
		if files[i].Tag != "Mod__Strings__LOCALE_NAME.lproj__Passkey" {
			t.Errorf("tag filter = %q", files[i].Tag)
		}
	}
}
