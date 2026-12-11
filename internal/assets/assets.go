package assets

import (
	_ "embed"

	"fyne.io/fyne/v2"
)

//go:embed Icon.png
var IconPNG []byte

// Icon is the app / window icon, embedded from Icon.png at build time.
var Icon fyne.Resource = fyne.NewStaticResource("Icon.png", IconPNG)
