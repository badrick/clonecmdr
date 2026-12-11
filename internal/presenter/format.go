package presenter

import (
	"regexp"
	"strings"
)

const (
	logTimeLayout = "2006-01-02 15:04:05"
	nextRunLayout = "Mon 2006-01-02 15:04"
)

// ansiEscape matches CSI sequences such as rclone's color codes "\x1b[32m".
var ansiEscape = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

var lineEndings = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\t", "    ")

// cleanText makes rclone output displayable: ANSI escapes removed, CRLF/CR -> LF, tabs -> 4 spaces.
func cleanText(s string) string {
	return lineEndings.Replace(ansiEscape.ReplaceAllString(s, ""))
}
