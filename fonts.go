package main

import (
	"embed"
	"log"
	"strings"

	"github.com/egoist/mygo/ui"
)

//go:embed resources/fonts/caveat.ttf
var caveatFontData []byte

//go:embed resources/fonts/shadows.ttf
var shadowsFontData []byte

//go:embed resources/fonts/indie.ttf
var indieFontData []byte

//go:embed resources/fonts/sacramento.ttf
var sacramentoFontData []byte

//go:embed resources/fonts/dancing.ttf
var dancingFontData []byte

//go:embed resources/fonts/pacifico.ttf
var pacificoFontData []byte

//go:embed resources/fonts/bricolage.ttf
var bricolageFontData []byte

//go:embed resources/fonts/spacemono.ttf
var spaceMonoFontData []byte

//go:embed resources/fonts/spacemonobold.ttf
var spaceMonoBoldFontData []byte

//go:embed resources/fonts/unbounded.ttf
var unboundedFontData []byte

//go:embed resources/fonts/licenses
var handFontLicenses embed.FS

type handFontOption struct {
	ID     string
	Name   string
	Family string
	Data   []byte
}

var handFontOptions = []handFontOption{
	{ID: "", Name: "System script", Family: handFont},
	{ID: "caveat", Name: "Caveat", Family: "Caveat", Data: caveatFontData},
	{ID: "shadows", Name: "Shadows Into Light", Family: "Shadows Into Light", Data: shadowsFontData},
	{ID: "indie", Name: "Indie Flower", Family: "Indie Flower", Data: indieFontData},
	{ID: "sacramento", Name: "Sacramento", Family: "Sacramento", Data: sacramentoFontData},
	{ID: "dancing", Name: "Dancing Script", Family: "Dancing Script", Data: dancingFontData},
	{ID: "pacifico", Name: "Pacifico", Family: "Pacifico", Data: pacificoFontData},
}

var handFontRegisterErrors []error

func init() {
	if _, err := handFontLicenses.ReadDir("resources/fonts/licenses"); err != nil {
		log.Printf("global-clock: reading font licenses: %v", err)
	}
	for _, opt := range handFontOptions {
		if opt.Data == nil {
			continue
		}
		if err := ui.RegisterFont(opt.Data, opt.Family); err != nil {
			handFontRegisterErrors = append(handFontRegisterErrors, err)
			log.Printf("global-clock: registering %s font: %v", opt.Name, err)
		}
	}
}

func init() {
	for _, font := range []struct {
		family string
		data   []byte
	}{
		{risoBricolage, bricolageFontData},
		{risoSpaceMono, spaceMonoFontData},
		{risoSpaceMono, spaceMonoBoldFontData},
		{risoUnbounded, unboundedFontData},
	} {
		if font.data == nil {
			continue
		}
		if err := ui.RegisterFont(font.data, font.family); err != nil {
			log.Printf("global-clock: registering %s font: %v", font.family, err)
		}
	}
}

func normalizeHandFont(id string) string {
	low := strings.ToLower(strings.TrimSpace(id))
	if low == "" || low == "system" {
		return ""
	}
	for _, opt := range handFontOptions {
		if opt.ID != "" && opt.ID == low {
			return opt.ID
		}
	}
	return ""
}

func handFontOptionByID(id string) handFontOption {
	canon := normalizeHandFont(id)
	for _, opt := range handFontOptions {
		if opt.ID == canon {
			return opt
		}
	}
	return handFontOptions[0]
}

func handFontFamily(id string) string {
	return handFontOptionByID(id).Family
}
