package palette

import "webtyp.com/model"

// Item renders a palette colour row with its own live hex swatch on the badge.
func (m *PaletteColor) Item() model.Item {
	return model.Item{
		ID:          m.Id,
		Label:       m.Name,
		Description: m.Hex,
		Tone:        m.Hex,
	}
}
