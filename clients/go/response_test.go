package phrase

import (
	"net/http"
	"testing"
)

func TestAPIResponsePagination(t *testing.T) {
	const link = "<https://api.phrase.com/v2/projects/p/keys?page=1>; rel=first, <https://api.phrase.com/v2/projects/p/keys?page=3>; rel=last, <https://api.phrase.com/v2/projects/p/keys?page=3>; rel=next"

	cases := []struct {
		name       string
		link       string
		pagination string
		want       APIResponse
	}{
		{
			name:       "link and pagination headers",
			link:       link,
			pagination: `{"total_count":59,"total_pages_count":3,"current_page":2,"current_per_page":25,"previous_page":1,"next_page":3}`,
			want:       APIResponse{NextPage: 3, FirstPage: 1, LastPage: 3, CurrentPage: 2, PreviousPage: 1, PerPage: 25, TotalCount: 59, TotalPages: 3},
		},
		{
			name:       "only pagination header (non-GET endpoints such as search)",
			pagination: `{"total_count":59,"total_pages_count":3,"current_page":1,"current_per_page":25,"previous_page":null,"next_page":2}`,
			want:       APIResponse{NextPage: 2, CurrentPage: 1, PerPage: 25, TotalCount: 59, TotalPages: 3},
		},
		{
			name:       "last page",
			pagination: `{"total_count":59,"total_pages_count":3,"current_page":3,"current_per_page":25,"previous_page":2,"next_page":null}`,
			want:       APIResponse{CurrentPage: 3, PreviousPage: 2, PerPage: 25, TotalCount: 59, TotalPages: 3},
		},
		{
			name:       "pagination header without page info (batch endpoints)",
			pagination: `{"total_count":2,"affected":2}`,
		},
		{
			name:       "invalid pagination header",
			pagination: "not json",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := http.Header{}
			if c.link != "" {
				h.Set("Link", c.link)
			}
			if c.pagination != "" {
				h.Set("Pagination", c.pagination)
			}
			got := NewAPIResponse(&http.Response{Header: h})

			if got.NextPage != c.want.NextPage || got.FirstPage != c.want.FirstPage || got.LastPage != c.want.LastPage ||
				got.CurrentPage != c.want.CurrentPage || got.PreviousPage != c.want.PreviousPage || got.PerPage != c.want.PerPage ||
				got.TotalCount != c.want.TotalCount || got.TotalPages != c.want.TotalPages {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
		})
	}
}
