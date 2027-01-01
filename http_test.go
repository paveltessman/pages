package main

import (
	"database/sql"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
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
	sample, err := os.ReadFile("llm-cost-calculator.html")
	if err != nil {
		t.Fatal(err)
	}

	const slug = "llm-cost-calculator"
	const publicURL = "/public/" + slug + "/document"
	const editorURL = "/manage/" + slug

	checkStatus(request("GET", publicURL, nil, ""), http.StatusNotFound)
	checkStatus(request("GET", "/manage", nil, ""), http.StatusOK)
	form := url.Values{"slug": {slug}, "source": {string(sample)}}
	checkStatus(request("POST", "/manage", form, ""), http.StatusSeeOther)
	checkStatus(request("POST", "/manage", form, ""), http.StatusConflict)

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
	if strings.Contains(current.Body.String(), replacement) || !strings.Contains(current.Body.String(), "&lt;/textarea&gt;&lt;script&gt;") {
		t.Fatal("the management page did not escape the submitted HTML")
	}
	history := request("GET", editorURL+"?version=1", nil, "")
	checkStatus(history, http.StatusOK)
	if !strings.Contains(history.Body.String(), "HTML source for version 1") ||
		!strings.Contains(history.Body.String(), "LLM cost calculator") {
		t.Fatal("version history did not display the original source")
	}
	checkStatus(request("GET", editorURL+"?version=3", nil, ""), http.StatusNotFound)
}
