package ui

import (
	"webtyp.com/lang"
	"webtyp.com/model"
	pal "webtyp.com/palette"
	"webtyp.com/router"
	"webtyp.com/view"
)

// colorsView builds the Presenter for managing the database colour palette.
func colorsView(caller router.Caller, opts ...view.Option) view.Presenter {
	b := view.NewCallerLister(view.NewRecords().Caller(caller),
		view.Ops{Module: pal.ModelName, Page: view.Page{First: view.All}},
		func() model.TableSlice { return &pal.PaletteColorList{} })
	allOpts := append([]view.Option{view.WithTitle(lang.Translate("Colors").String())}, opts...)
	return view.New(b, &pal.PaletteColor{}, allOpts...)
}
