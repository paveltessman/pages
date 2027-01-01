package pages

import (
	"regexp"
	"strings"
)

const MaxSourceSize = 2 << 20

var validSlug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

var validLanguage = regexp.MustCompile(`^[a-zA-Z]{2,8}(-[a-zA-Z0-9]{1,8})*$`)

type ValidationError string

func (e ValidationError) Error() string { return string(e) }

func (in PublishInput) validate() error {
	switch {
	case in.Format != "html" && in.Format != "markdown":
		return ValidationError("Choose HTML or Markdown.")
	case !validSlug.MatchString(in.Slug) || len(in.Slug) > 100:
		return ValidationError("Use up to 100 lowercase letters, digits, and single hyphens between words.")
	case in.Language != "" && !validLanguage.MatchString(in.Language):
		return ValidationError("Use a language code such as en or pt-BR.")
	case strings.TrimSpace(in.Source) == "":
		return ValidationError("Paste the source before publishing.")
	case len(in.Source) > MaxSourceSize:
		return ValidationError("Source must be 2 MiB or smaller.")
	}
	for _, tag := range in.Tags {
		if strings.TrimSpace(tag) == "" || strings.ContainsRune(tag, 0) {
			return ValidationError("Tags cannot be blank.")
		}
	}
	return nil
}
