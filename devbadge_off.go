//go:build !devbadge

package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (*widget) devBadge(*ui.Context) {}

func (*widget) devFaceBand() float32 { return 0 }

func devTraySuffix() string { return "" }

func devMenuTitle() []*mygo.MenuItem { return nil }
