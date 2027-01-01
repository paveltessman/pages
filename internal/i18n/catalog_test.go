package i18n

import (
	"reflect"
	"strings"
	"testing"
)

func TestCompleteTranslations(t *testing.T) {
	for code, labels := range Catalog {
		fields := reflect.ValueOf(labels)
		for i := range fields.NumField() {
			if strings.TrimSpace(fields.Field(i).String()) == "" {
				t.Errorf("%s is missing %s", code, fields.Type().Field(i).Name)
			}
		}
	}
}
