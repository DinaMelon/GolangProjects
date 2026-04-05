package gui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

type customTheme struct{}

func (c customTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	// case theme.ColorNameBackground:
	// 	return color.NRGBA{20, 20, 20, 255} // фон
	case theme.ColorNameButton:
		return color.NRGBA{255, 20, 147, 255} // кнопки
	case theme.ColorNamePrimary:
		return color.NRGBA{200, 255, 200, 255} // акцент
	case theme.ColorNameInputBorder:
		return color.NRGBA{255, 20, 29, 255} // граница обводка
	}
	return theme.DefaultTheme().Color(name, variant)
}

func (c customTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (c customTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (c customTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}
