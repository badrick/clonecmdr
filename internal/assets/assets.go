package assets

import (
	_ "embed"

	"fyne.io/fyne/v2"
)

//go:embed Icon.png
var iconPNG []byte

// Icon is the app / window icon, embedded from Icon.png at build time.
var Icon fyne.Resource = fyne.NewStaticResource("Icon.png", iconPNG)
