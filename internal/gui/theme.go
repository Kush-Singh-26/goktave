package gui

import (
	"image/color"

	"charm.land/lipgloss/v2"
	ui "github.com/egoist/mygo/ui"

	tui "github.com/Kush-Singh-26/goktave/internal/ui"
)

func toColor(c color.Color) ui.Color {
	if c == nil {
		return ui.Hex("#000000")
	}
	r, g, b, a := c.RGBA()
	return ui.RGBA(uint8(r>>8), uint8(g>>8), uint8(b>>8), float32(a)/65535)
}

func themeIndexByName(name string) int {
	for i := range tui.Themes {
		if tui.Themes[i].Name == name {
			return i
		}
	}
	return 0
}

func spectrumOf(name string) []string {
	return tui.Themes[themeIndexByName(name)].Spectrum
}

func accentIndex(value string) int {
	for i, p := range tui.AccentPresets {
		if p == value {
			return i
		}
	}
	return 0
}

func accentLabel(value string) string {
	if value == "" {
		return "Theme default"
	}
	return value
}

func buildTheme(name, accent string) *ui.Theme {
	t := tui.Themes[themeIndexByName(name)]
	th := ui.DarkTheme()
	th.Background = toColor(t.BgBase)
	th.Surface = toColor(t.BgPanel)
	th.SurfaceHover = toColor(t.BgHover)
	th.SurfacePressed = toColor(t.BgElevate)
	th.Border = toColor(t.BorderMid)
	th.Text = toColor(t.FgPrimary)
	th.TextMuted = toColor(t.FgMuted)
	th.Accent = toColor(t.Accent)
	th.AccentHover = toColor(t.AccentBright)
	th.AccentPressed = toColor(t.AccentDim)
	th.AccentText = toColor(t.BgBase)
	th.InactiveAccent = toColor(t.AccentDim)
	th.Selection = toColor(t.AccentFaint)
	th.Danger = toColor(t.Danger)
	th.Warning = toColor(t.Warm)
	th.Success = toColor(t.Ok)
	th.Radius = 8
	th.Spacing = 4
	th.FontSize = 14
	if accent != "" {
		a := toColor(lipgloss.Color(accent))
		th.Accent = a
		th.AccentHover = a.Mix(ui.Hex("#ffffff"), 0.15)
		th.AccentPressed = a.Mix(ui.Hex("#000000"), 0.2)
		th.InactiveAccent = a.Mix(th.Background, 0.35)
	}
	return th
}
