package ui

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
)

var scaleOptions = []int{80, 90, 100, 110, 120, 130, 140, 150, 175, 200}

// setScale sets FYNE_SCALE for the window; 0 or 100 leaves Fyne's default.
func setScale(percent int) {
	if percent == 0 || percent == 100 {
		os.Unsetenv("FYNE_SCALE")
		return
	}
	os.Setenv("FYNE_SCALE", fmt.Sprintf("%.2f", float64(percent)/100))
}

// applyScale sets the scale and rescales the open windows; Fyne re-reads FYNE_SCALE on every settings change.
func applyScale(percent int) {
	setScale(percent)
	settings := fyne.CurrentApp().Settings()
	settings.SetTheme(settings.Theme())
}

func scaleLabels() []string {
	labels := make([]string, len(scaleOptions))
	for i, p := range scaleOptions {
		labels[i] = scaleLabel(p)
	}
	return labels
}

func scaleLabel(percent int) string {
	return strconv.Itoa(percent) + "%"
}

func scaleFromLabel(label string) int {
	p, err := strconv.Atoi(strings.TrimSuffix(label, "%"))
	if err != nil {
		return 100
	}
	return p
}
