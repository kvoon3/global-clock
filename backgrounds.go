package main

import (
	_ "embed"
	"strings"

	"github.com/egoist/mygo/ui"
)

const builtinBackgroundPrefix = "builtin:"

type builtinBackground struct {
	ID      string
	NameKey string
	Data    []byte
	Bitmap  *ui.Bitmap
}

//go:embed resources/backgrounds/mountain-lake.jpg
var mountainLakeJPEG []byte

//go:embed resources/backgrounds/beach.jpg
var beachJPEG []byte

//go:embed resources/backgrounds/forest.jpg
var forestJPEG []byte

//go:embed resources/backgrounds/misty-mountain.jpg
var mistyMountainJPEG []byte

//go:embed resources/backgrounds/night-peak.jpg
var nightPeakJPEG []byte

//go:embed resources/backgrounds/alpine-lake.jpg
var alpineLakeJPEG []byte

//go:embed resources/backgrounds/brutalist-geometry.jpg
var brutalistGeometryJPEG []byte

//go:embed resources/backgrounds/concrete-stairs.jpg
var concreteStairsJPEG []byte

//go:embed resources/backgrounds/dune-ripples.jpg
var duneRipplesJPEG []byte

//go:embed resources/backgrounds/fog-forest.jpg
var fogForestJPEG []byte

//go:embed resources/backgrounds/dusk-cliff.jpg
var duskCliffJPEG []byte

//go:embed resources/backgrounds/lone-streetlight.jpg
var loneStreetlightJPEG []byte

var builtinBackgrounds = []builtinBackground{
	{ID: "mountain-lake", NameKey: "bg_preset_mountain_lake", Data: mountainLakeJPEG},
	{ID: "beach", NameKey: "bg_preset_beach", Data: beachJPEG},
	{ID: "forest", NameKey: "bg_preset_forest", Data: forestJPEG},
	{ID: "misty-mountain", NameKey: "bg_preset_misty_mountain", Data: mistyMountainJPEG},
	{ID: "night-peak", NameKey: "bg_preset_night_peak", Data: nightPeakJPEG},
	{ID: "alpine-lake", NameKey: "bg_preset_alpine_lake", Data: alpineLakeJPEG},
	{ID: "brutalist-geometry", NameKey: "bg_preset_brutalist_geometry", Data: brutalistGeometryJPEG},
	{ID: "concrete-stairs", NameKey: "bg_preset_concrete_stairs", Data: concreteStairsJPEG},
	{ID: "dune-ripples", NameKey: "bg_preset_dune_ripples", Data: duneRipplesJPEG},
	{ID: "fog-forest", NameKey: "bg_preset_fog_forest", Data: fogForestJPEG},
	{ID: "dusk-cliff", NameKey: "bg_preset_dusk_cliff", Data: duskCliffJPEG},
	{ID: "lone-streetlight", NameKey: "bg_preset_lone_streetlight", Data: loneStreetlightJPEG},
}

func init() {
	for i := range builtinBackgrounds {
		bitmap, err := ui.DecodeBitmapScaled(builtinBackgrounds[i].Data, 1600)
		if err != nil {
			panic(err)
		}
		builtinBackgrounds[i].Bitmap = bitmap
	}
}

func lookupBuiltinBackground(id string) (*builtinBackground, bool) {
	for i := range builtinBackgrounds {
		if builtinBackgrounds[i].ID == id {
			return &builtinBackgrounds[i], true
		}
	}
	return nil, false
}

func builtinBackgroundFromSpec(spec string) (*builtinBackground, bool) {
	id, ok := strings.CutPrefix(spec, builtinBackgroundPrefix)
	if !ok {
		return nil, false
	}
	return lookupBuiltinBackground(id)
}
