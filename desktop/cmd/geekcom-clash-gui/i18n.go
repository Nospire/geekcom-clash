package main

import "fyne.io/fyne/v2"

var lang = "ru"

func loadLang() {
	if fyne.CurrentApp().Preferences().StringWithFallback("lang", "ru") == "en" {
		lang = "en"
	}
}

func langSwitch(onChange func()) fyne.CanvasObject {
	codes := []string{"ru", "en"}
	s := newSegments([]string{"RU", "EN"}, func(i int) {
		if lang == codes[i] {
			return
		}
		lang = codes[i]
		fyne.CurrentApp().Preferences().SetString("lang", lang)
		onChange()
	})
	if lang == "en" {
		s.Select(1)
	} else {
		s.Select(0)
	}
	return s.box
}

func tr(ru, en string) string {
	if lang == "en" {
		return en
	}
	return ru
}
