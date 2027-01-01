// Package i18n defines the languages available to readers and publishers.
package i18n

type Labels struct {
	Name, Pages, Sections, Home, Language, Apply, DarkMode, LightMode, Print, Empty string
}

var Catalog = map[string]Labels{
	"en": {
		Name: "English", Pages: "Pages", Sections: "Sections", Home: "Home",
		Language: "Language", Apply: "Apply", DarkMode: "Dark mode", LightMode: "Light mode",
		Print: "Print", Empty: "No pages published yet.",
	},
	"ru": {
		Name: "Русский", Pages: "Страницы", Sections: "Разделы", Home: "Главная",
		Language: "Язык", Apply: "Применить", DarkMode: "Тёмная тема", LightMode: "Светлая тема",
		Print: "Печать", Empty: "Пока нет опубликованных страниц.",
	},
}
