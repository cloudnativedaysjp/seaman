package githubactions

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestDispatchWorkflow(t *testing.T) {
	var gotPath, gotAuth string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.Method + " " + r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &gotBody)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClientImplWithBaseURL("token", srv.URL)
	err := c.DispatchWorkflow(context.Background(), "org", "repo", "stg-sleep.yml", "main",
		map[string]string{"action": "sleep", "requested_by": "alice"})
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "POST /repos/org/repo/actions/workflows/stg-sleep.yml/dispatches" {
		t.Errorf("path = %s", gotPath)
	}
	if gotAuth != "Bearer token" {
		t.Errorf("authorization = %s", gotAuth)
	}
	expected := map[string]any{
		"ref":    "main",
		"inputs": map[string]any{"action": "sleep", "requested_by": "alice"},
	}
	if diff := cmp.Diff(expected, gotBody); diff != "" {
		t.Error(diff)
	}
}

func TestDispatchWorkflow_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	c := NewClientImplWithBaseURL("token", srv.URL)
	if err := c.DispatchWorkflow(context.Background(), "org", "repo", "w.yml", "main", nil); err == nil {
		t.Error("expected error")
	}
}

func TestGetFileContent(t *testing.T) {
	var gotURI string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotURI = r.URL.RequestURI()
		// GitHub は base64 を 60 文字ごとに改行して返す
		_, _ = w.Write([]byte(`{"encoding":"base64","content":"dHJ1ZQo=\n"}`))
	}))
	defer srv.Close()

	c := NewClientImplWithBaseURL("token", srv.URL)
	got, err := c.GetFileContent(context.Background(), "org", "repo", "ecspresso/stg/sleep.json", "main")
	if err != nil {
		t.Fatal(err)
	}
	if gotURI != "/repos/org/repo/contents/ecspresso/stg/sleep.json?ref=main" {
		t.Errorf("uri = %s", gotURI)
	}
	if got != "true\n" {
		t.Errorf("content = %q", got)
	}
}
