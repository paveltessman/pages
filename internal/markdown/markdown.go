package markdown

import (
	"bytes"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

// Keep Goldmark's safe defaults. Raw HTML and dangerous URLs are disabled.
var renderer = goldmark.New(goldmark.WithExtensions(extension.GFM))

func Render(source string) (string, error) {
	var article bytes.Buffer
	if err := renderer.Convert([]byte(source), &article); err != nil {
		return "", err
	}
	return article.String(), nil
}
