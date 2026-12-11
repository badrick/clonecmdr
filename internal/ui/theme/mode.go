package theme

// Mode identifies a selectable theme. Its value is what gets persisted, so
// existing values must not change.
type Mode string

const (
	Dracula        Mode = "dracula"
	Obsidian       Mode = "obsidian"
	Nord           Mode = "nord"
	SolarizedDark  Mode = "solarizedDark"
	GruvboxDark    Mode = "gruvbox"
	OneDark        Mode = "oneDark"
	TokyoNight     Mode = "tokyoNight"
	Monokai        Mode = "monokai"
	SolarizedLight Mode = "solarizedLight"
	GithubLight    Mode = "githubLight"
	OneLight       Mode = "oneLight"
	GruvboxLight   Mode = "gruvboxLight"
	TokyoDay       Mode = "tokyoDay"
	NuclearWombat  Mode = "nuclearWombat"
	UnicornBarf    Mode = "unicornBarf"
	HackerVoid     Mode = "hackerVoid"
	LavaLampLounge Mode = "lavaLampLounge"
	CloggedToilet  Mode = "cloggedToilet"

	// DefaultMode is used when nothing valid is persisted.
	DefaultMode = Dracula
)

// Parse converts a persisted value into a mode, falling back to DefaultMode
// for empty or unknown values.
func Parse(s string) Mode {
	if _, ok := find(Mode(s)); ok {
		return Mode(s)
	}
	return DefaultMode
}

// Labels returns the display names of all themes in selector order.
func Labels() []string {
	labels := make([]string, len(themes))
	for i, e := range themes {
		labels[i] = e.label
	}
	return labels
}

// Label returns the display name of mode.
func Label(mode Mode) string {
	e, _ := find(mode)
	return e.label
}

// ModeFromLabel reverses Label, falling back to DefaultMode.
func ModeFromLabel(label string) Mode {
	for _, e := range themes {
		if e.label == label {
			return e.mode
		}
	}
	return DefaultMode
}

// find returns the entry for mode, or the DefaultMode entry if unknown.
func find(mode Mode) (entry, bool) {
	for _, e := range themes {
		if e.mode == mode {
			return e, true
		}
	}
	for _, e := range themes {
		if e.mode == DefaultMode {
			return e, false
		}
	}
	panic("theme: DefaultMode missing from themes")
}
