package main

import (
	"database/sql"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/paveltessman/oneliners/db"
)

type testApp struct {
	conn    *sql.DB
	handler http.Handler
	t       *testing.T
}

func newTestApp(t *testing.T, path string) *testApp {
	t.Helper()
	conn, err := db.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Error(err)
		}
	})
	return &testApp{conn, newHandler(conn), t}
}

func (a *testApp) request(method, path string, form url.Values, origin string) *httptest.ResponseRecorder {
	a.t.Helper()
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req := httptest.NewRequest(method, path, body)
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	response := httptest.NewRecorder()
	a.handler.ServeHTTP(response, req)
	return response
}

func (a *testApp) checkStatus(response *httptest.ResponseRecorder, want int) {
	a.t.Helper()
	if response.Code != want {
		a.t.Fatalf("status = %d, want %d", response.Code, want)
	}
}

func TestPublishingAndVersionHistory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "storage.sqlite")
	a := newTestApp(t, path)
	request, checkStatus := a.request, a.checkStatus
	sample := []byte("<p>helow</p>")

	const slug = "llm-cost-calculator"
	const publicURL = "/public/" + slug + "/document"
	const editorURL = "/manage/" + slug

	checkStatus(request("GET", publicURL, nil, ""), http.StatusNotFound)
	checkStatus(request("GET", "/manage", nil, ""), http.StatusOK)
	form := url.Values{"slug": {slug}, "source": {string(sample)}}
	checkStatus(request("POST", "/manage", form, ""), http.StatusSeeOther)
	checkStatus(request("POST", "/manage", form, ""), http.StatusConflict)
	checkStatus(request("GET", publicURL, nil, ""), http.StatusNotFound)
	a.publishPage(slug)

	live := request("GET", publicURL, nil, "")
	checkStatus(live, http.StatusOK)
	if live.Body.String() != string(sample) {
		t.Fatal("hosted HTML differs from the submitted sample")
	}
	if live.Header().Get("Content-Security-Policy") != "sandbox allow-scripts; frame-ancestors 'self'" {
		t.Fatal("hosted HTML is missing its sandbox policy")
	}

	const replacement = "</textarea><script>document.title = 'Updated'</script>"
	edit := url.Values{"source": {replacement}}
	checkStatus(request("POST", editorURL, edit, "null"), http.StatusForbidden)
	checkStatus(request("POST", editorURL, edit, ""), http.StatusSeeOther)
	if err := a.conn.Close(); err != nil {
		t.Fatal(err)
	}
	request = newTestApp(t, path).request
	live = request("GET", publicURL, nil, "")
	checkStatus(live, http.StatusOK)
	if live.Body.String() != replacement {
		t.Fatal("stable URL did not serve the latest revision after reopening the database")
	}
	current := request("GET", editorURL, nil, "")
	checkStatus(current, http.StatusOK)
	if strings.Contains(current.Body.String(), "textarea") || !strings.Contains(current.Body.String(), `id="editor"`) {
		t.Fatal("expected only the React editor shell")
	}
	checkStatus(request("GET", editorURL+"?version=1", nil, ""), http.StatusOK)
	checkStatus(request("GET", editorURL+"?version=3", nil, ""), http.StatusNotFound)
}
