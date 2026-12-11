package tui

import (
	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/styles"

	"github.com/Decsr/decsr-tui/internal/ui"
)

// chromaStyle is the syntax-highlighting palette for the active theme: a light
// one on a light terminal so the code stays readable.
func chromaStyle() *chroma.Style {
	if ui.IsDark() {
		return styles.Get("github-dark")
	}
	return styles.Get("github")
}
