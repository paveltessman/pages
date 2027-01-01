package markdown

import (
	"strings"
	"testing"
)

func TestRender(t *testing.T) {
	article, err := Render("~~removed~~\n\n<script>alert(1)</script>\n\n[link](javascript:alert)")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(article, "<del>removed</del>") || strings.Contains(article, "alert") {
		t.Fatalf("unexpected article %q", article)
	}
}
