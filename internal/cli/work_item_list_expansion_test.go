package cli

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestWorkItemListStateExpansion(t *testing.T) {
	catalog := workItemCatalog(t)
	for _, tc := range []struct {
		name, version, scope string
		args                 []string
		queries              []string
	}{
		{"project traversal", "v2", "project", []string{"--all", "--paginate=cursor", "--search=login"}, []string{"expand=state&paginate=cursor&search=login", "cursor=next%2Btoken%3D&expand=state&paginate=cursor&search=login"}},
		{"workspace traversal", "v2", "workspace", []string{"--all"}, []string{"expand=state"}},
		{"manual project page", "v2", "project", []string{"--all=false", "--offset=7"}, []string{"offset=7"}},
		{"manual workspace page", "v2", "workspace", nil, []string{""}},
		{"legacy traversal", "v1", "project", []string{"--all"}, []string{""}},
		{"explicit fields", "v2", "project", []string{"--all", "--fields=id,name"}, []string{"fields=id%2Cname"}},
		{"explicit expansion", "v2", "workspace", []string{"--all", "--expand=labels,assignees"}, []string{"expand=labels%2Cassignees"}},
		{"explicit empty expansion", "v2", "project", []string{"--all", "--expand="}, []string{"expand="}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			transportEnv(t)
			t.Setenv("PLANE_CLI_API_KEY", "fixture-token")
			path := "/api/" + tc.version + "/workspaces/team"
			if tc.scope == "project" {
				path += "/projects/" + workItemTestProject
			}
			path += "/work-items/"
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				i := int(calls.Add(1)) - 1
				if i >= len(tc.queries) {
					t.Errorf("unexpected additional request: %s %s", r.Method, r.URL)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if r.Method != http.MethodGet || r.URL.Path != path || r.URL.RawQuery != tc.queries[i] {
					t.Errorf("request %d: %s %s; want GET %s with query %q", i+1, r.Method, r.URL, path, tc.queries[i])
				}
				w.Header().Set("Content-Type", "application/json")
				switch {
				case tc.version == "v1":
					_, _ = io.WriteString(w, `{"results":[],"next_page_results":false}`)
				case len(tc.queries) == 1:
					_, _ = io.WriteString(w, `{"data":[],"next":null,"pagination":{"style":"offset"}}`)
				case i == 0:
					_, _ = io.WriteString(w, `{"data":[{"id":"one","state_id":"state","state":{"id":"state","name":"In Progress"}}],"next_cursor":"next+token=","has_more":true,"pagination":{"style":"cursor"}}`)
				default:
					_, _ = io.WriteString(w, `{"data":[],"next_cursor":null,"has_more":false,"pagination":{"style":"cursor"}}`)
				}
			}))
			defer server.Close()
			args := []string{"work-item", "list", "--api-version", tc.version, "--scope", tc.scope, "--workspace", "team", "--base-url", server.URL}
			if tc.scope == "project" {
				args = append(args, "--project", workItemTestProject)
			}
			code, out, stderr := invoke(t, catalog, append(args, tc.args...), workItemHandlers())
			if code != 0 || stderr != "" || int(calls.Load()) != len(tc.queries) {
				t.Fatalf("exit=%d calls=%d want %d stdout=%s stderr=%s", code, calls.Load(), len(tc.queries), out, stderr)
			}
		})
	}
}
