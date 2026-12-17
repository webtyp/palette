package ui

import (
	"webtyp.com/dom"
	"webtyp.com/model"
)

// applyPaletteCSS writes --palette-<id> CSS custom properties on document.documentElement through
// the CSSOM, so it works under strict CSP (style-src 'self') without an inline <style> element.
// On the server it does nothing.
func applyPaletteCSS(items []model.Item) {
	for _, it := range items {
		if it.ID != "" && it.Description != "" {
			dom.SetDocumentStyleProp("--palette-"+it.ID, it.Description)
		}
	}
}
