package theme

import "fyne.io/fyne/v2/theme"

type entry struct {
	mode    Mode
	label   string
	palette palette
}

// themes is the single source of truth for every selectable theme, in
// selector order.
var themes = []entry{
	{Dracula, "Dracula", palette{
		variant:    theme.VariantDark,
		background: hex(0x282a36), input: hex(0x21222c), inputBorder: hex(0x44475a),
		foreground: hex(0xf8f8f2), primary: hex(0xbd93f9), button: hex(0x44475a),
		header: hex(0x44475a), success: hex(0x50fa7b), warning: hex(0xf1fa8c), errorColor: hex(0xff5555),
	}},
	{Obsidian, "Obsidian", palette{
		variant:    theme.VariantDark,
		background: hex(0x1e1e1e), input: hex(0x262626), inputBorder: hex(0x363636),
		foreground: hex(0xdcddde), primary: hex(0xa882ff), button: hex(0x2a2a2a),
		header: hex(0x2a2a2a), success: hex(0x4caf50), warning: hex(0xe5c07b), errorColor: hex(0xe06c75),
	}},
	{Nord, "Nord", palette{
		variant:    theme.VariantDark,
		background: hex(0x2e3440), input: hex(0x3b4252), inputBorder: hex(0x4c566a),
		foreground: hex(0xd8dee9), primary: hex(0x88c0d0), button: hex(0x434c5e),
		header: hex(0x3b4252), success: hex(0xa3be8c), warning: hex(0xebcb8b), errorColor: hex(0xbf616a),
	}},
	{SolarizedDark, "Solarized Dark", palette{
		variant:    theme.VariantDark,
		background: hex(0x002b36), input: hex(0x073642), inputBorder: hex(0x586e75),
		foreground: hex(0x93a1a1), primary: hex(0x268bd2), button: hex(0x073642),
		header: hex(0x073642), success: hex(0x859900), warning: hex(0xb58900), errorColor: hex(0xdc322f),
	}},
	{GruvboxDark, "Gruvbox Dark", palette{
		variant:    theme.VariantDark,
		background: hex(0x282828), input: hex(0x3c3836), inputBorder: hex(0x504945),
		foreground: hex(0xebdbb2), primary: hex(0xfabd2f), button: hex(0x3c3836),
		header: hex(0x3c3836), success: hex(0xb8bb26), warning: hex(0xfe8019), errorColor: hex(0xfb4934),
	}},
	{OneDark, "One Dark", palette{
		variant:    theme.VariantDark,
		background: hex(0x282c34), input: hex(0x21252b), inputBorder: hex(0x3e4451),
		foreground: hex(0xabb2bf), primary: hex(0x61afef), button: hex(0x3a3f4b),
		header: hex(0x21252b), success: hex(0x98c379), warning: hex(0xe5c07b), errorColor: hex(0xe06c75),
	}},
	{TokyoNight, "Tokyo Night", palette{
		variant:    theme.VariantDark,
		background: hex(0x1a1b26), input: hex(0x16161e), inputBorder: hex(0x2a2e42),
		foreground: hex(0xa9b1d6), primary: hex(0x7aa2f7), button: hex(0x24283b),
		header: hex(0x16161e), success: hex(0x9ece6a), warning: hex(0xe0af68), errorColor: hex(0xf7768e),
	}},
	{Monokai, "Monokai", palette{
		variant:    theme.VariantDark,
		background: hex(0x272822), input: hex(0x1e1f1c), inputBorder: hex(0x49483e),
		foreground: hex(0xf8f8f2), primary: hex(0xf92672), button: hex(0x3e3d32),
		header: hex(0x3e3d32), success: hex(0xa6e22e), warning: hex(0xe6db74), errorColor: hex(0xfd971f),
	}},
	{SolarizedLight, "Solarized Light", palette{
		variant:    theme.VariantLight,
		background: hex(0xfdf6e3), input: hex(0xeee8d5), inputBorder: hex(0x93a1a1),
		foreground: hex(0x657b83), primary: hex(0x268bd2), button: hex(0xeee8d5),
		header: hex(0xeee8d5), success: hex(0x859900), warning: hex(0xb58900), errorColor: hex(0xdc322f),
	}},
	{GithubLight, "GitHub Light", palette{
		variant:    theme.VariantLight,
		background: hex(0xffffff), input: hex(0xf6f8fa), inputBorder: hex(0xd0d7de),
		foreground: hex(0x24292f), primary: hex(0x0969da), button: hex(0xf6f8fa),
		header: hex(0xf6f8fa), success: hex(0x1a7f37), warning: hex(0x9a6700), errorColor: hex(0xcf222e),
	}},
	{OneLight, "One Light", palette{
		variant:    theme.VariantLight,
		background: hex(0xfafafa), input: hex(0xeaeaeb), inputBorder: hex(0xd4d4d4),
		foreground: hex(0x383a42), primary: hex(0x4078f2), button: hex(0xeaeaeb),
		header: hex(0xeaeaeb), success: hex(0x50a14f), warning: hex(0xc18401), errorColor: hex(0xe45649),
	}},
	{GruvboxLight, "Gruvbox Light", palette{
		variant:    theme.VariantLight,
		background: hex(0xfbf1c7), input: hex(0xebdbb2), inputBorder: hex(0xbdae93),
		foreground: hex(0x3c3836), primary: hex(0x076678), button: hex(0xebdbb2),
		header: hex(0xebdbb2), success: hex(0x79740e), warning: hex(0xb57614), errorColor: hex(0x9d0006),
	}},
	{TokyoDay, "Tokyo Night Day", palette{
		variant:    theme.VariantLight,
		background: hex(0xe1e2e7), input: hex(0xd0d5e3), inputBorder: hex(0xa8aecb),
		foreground: hex(0x3760bf), primary: hex(0x7847bd), button: hex(0xd0d5e3),
		header: hex(0xd0d5e3), success: hex(0x587539), warning: hex(0x8c6c3e), errorColor: hex(0xf52a65),
	}},
	{NuclearWombat, "Nuclear Wombat", palette{
		variant:    theme.VariantDark,
		background: hex(0x0d1b0d), input: hex(0x142914), inputBorder: hex(0x39ff14), separator: hex(0x1e3b1e),
		foreground: hex(0xd7ffcc), primary: hex(0x39ff14), button: hex(0x1e3b1e),
		header: hex(0x1e3b1e), success: hex(0x39ff14), warning: hex(0xffff33), errorColor: hex(0xff2b2b),
	}},
	{UnicornBarf, "Unicorn Barf", palette{
		variant:    theme.VariantLight,
		background: hex(0xfff0fb), input: hex(0xfbe4ff), inputBorder: hex(0xb388ff),
		foreground: hex(0x4a148c), primary: hex(0xd500a8), button: hex(0xd0f5ff),
		header: hex(0xd4ffe4), success: hex(0x00a344), warning: hex(0x9a5b00), errorColor: hex(0xd50032),
	}},
	{HackerVoid, "Hacker Voidmaster 3000", palette{
		variant:    theme.VariantDark,
		background: hex(0x000000), input: hex(0x001a00), inputBorder: hex(0x00ff41), separator: hex(0x003300),
		foreground: hex(0x00cc35), primary: hex(0x00ff41), button: hex(0x002200),
		header: hex(0x002200), success: hex(0x00ff41), warning: hex(0xccff00), errorColor: hex(0xff0033),
	}},
	{LavaLampLounge, "Lava Lamp Lounge", palette{
		variant:    theme.VariantDark,
		background: hex(0x2a0a12), input: hex(0x3a0f1a), inputBorder: hex(0xff6b1a),
		foreground: hex(0xffe0c2), primary: hex(0xff6b1a), button: hex(0x4a1422),
		header: hex(0x4a1422), success: hex(0xc6e03a), warning: hex(0xffc400), errorColor: hex(0xff2e63),
	}},
	{CloggedToilet, "Clogged Toilet", palette{
		variant:    theme.VariantDark,
		background: hex(0x3b2a1a), input: hex(0x4a3520), inputBorder: hex(0x6b4f2a),
		foreground: hex(0xd9c7a3), primary: hex(0x8b6914), button: hex(0x5c4325),
		header: hex(0x5c4325), success: hex(0x7a7a2a), warning: hex(0xc2902b), errorColor: hex(0xb5452a),
	}},
}
