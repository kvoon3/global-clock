package main

import (
	"global-clock/clock"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestTranslationsComplete(t *testing.T) {
	en, zh := translations[langEN], translations[langZH]
	for k := range en {
		if zh[k] == "" {
			t.Errorf("translation key %q missing in zh-Hans", k)
		}
	}
	for k := range zh {
		if en[k] == "" {
			t.Errorf("translation key %q missing in en", k)
		}
	}
}

func TestPlaceTranslationsCoverAllPlaces(t *testing.T) {
	for _, lang := range []Lang{langEN, langZH} {
		for _, p := range clock.Places {
			pt := lang.placeText(p.ID)
			if pt.Country == "" || pt.City == "" || pt.Country == p.ID || pt.City == p.ID {
				t.Errorf("%s place %q missing translation: %+v", lang, p.ID, pt)
			}
		}
	}
	if clock.Places[1].ID != "shanghai" {
		t.Fatalf("Shanghai is not at index 1")
	}
	if got := langEN.placeLabel("shanghai"); got != "China · Shanghai" {
		t.Errorf("English Shanghai label = %q", got)
	}
	if got := langZH.placeLabel("belgrade"); got != "塞尔维亚 · 贝尔格莱德" {
		t.Errorf("Chinese Belgrade label = %q", got)
	}
}

func TestResolveLang(t *testing.T) {
	cases := map[string]Lang{
		"":           langEN,
		"en":         langEN,
		"en-US":      langEN,
		"zh":         langZH,
		"zh-CN":      langZH,
		"zh-Hans":    langZH,
		"zh_Hans_CN": langZH,
		"zh-Hant":    langZH,
		"zh-TW":      langZH,
		"fr":         langEN,
	}
	for tag, want := range cases {
		if got := resolveLang(tag); got != want {
			t.Errorf("resolveLang(%q) = %q, want %q", tag, got, want)
		}
	}
}

func TestChineseToolbarAndPlaceMenu(t *testing.T) {
	var saved []prefs
	w := &widget{lang: langZH, pinned: defaultPinned, pinnedPlaces: defaultPinnedPlaces(), saveLook: func(p prefs) { saved = append(saved, p) }}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	tt.Move(160, 190)
	tt.Frame()
	for _, label := range []string{"选择时区", "选择表盘", "设置", "取消置顶", "关闭"} {
		if _, ok := tt.Find(label); !ok {
			t.Errorf("Chinese toolbar label %q not found", label)
		}
	}
	placePanel := openDropdownPanel(t, tt, w, "选择时区", dropdownPlace)
	for _, label := range []string{"置顶", "全部地区", "中国 · 上海", "塞尔维亚 · 贝尔格莱德", "日本 · 东京"} {
		if _, ok := placePanel.Find(label); !ok {
			t.Errorf("Chinese place menu label %q not found", label)
		}
	}
	if err := placePanel.Click("中国 · 上海"); err != nil {
		t.Fatalf("choosing 中国 · 上海: %v", err)
	}
	placePanel.Frame()
	tt.Frame()
	if w.zone != 1 {
		t.Fatalf("zone = %d, want 1 (Shanghai)", w.zone)
	}
	if len(saved) != 1 || saved[0].Zone != "shanghai" {
		t.Fatalf("saved = %+v, want zone shanghai", saved)
	}
	facePanel := openDropdownPanel(t, tt, w, "选择表盘", dropdownFace)
	for _, label := range []string{"经典表盘", "手写表盘", "翻页时钟", "手写文字"} {
		if _, ok := facePanel.Find(label); !ok {
			t.Errorf("Chinese face menu label %q not found", label)
		}
	}
}

func TestPlaceDropdownPinnedOrder(t *testing.T) {
	w := &widget{pinned: defaultPinned, pinnedPlaces: defaultPinnedPlaces()}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	tt.Move(160, 190)
	tt.Frame()
	panel := openDropdownPanel(t, tt, w, "Choose time zone", dropdownPlace)
	pinned, _ := panel.Find("Pinned")
	china, okC := panel.Find("China · Shanghai")
	serbia, okS := panel.Find("Serbia · Belgrade")
	all, _ := panel.Find("All places")
	arg, okA := panel.Find("Argentina · Buenos Aires")
	if !okC || !okS || !okA {
		t.Fatalf("place menu labels missing: china=%v serbia=%v argentina=%v", okC, okS, okA)
	}
	if !(pinned.Y < china.Y && china.Y < serbia.Y && serbia.Y < all.Y && all.Y < arg.Y) {
		t.Errorf("place menu order wrong: pinned=%.1f china=%.1f serbia=%.1f all=%.1f argentina=%.1f", pinned.Y, china.Y, serbia.Y, all.Y, arg.Y)
	}
	if err := panel.Click("China · Shanghai"); err != nil {
		t.Fatal(err)
	}
	panel.Frame()
	tt.Frame()
	if w.zone != 1 {
		t.Errorf("zone = %d, want 1 after choosing China · Shanghai", w.zone)
	}
}

func TestUserCanPinAndUnpinPlaces(t *testing.T) {
	var saved []prefs
	w := &widget{pinned: defaultPinned, pinnedPlaces: defaultPinnedPlaces(), saveLook: func(p prefs) { saved = append(saved, p) }}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	tt.Move(160, 190)
	tt.Frame()
	if !w.isPinned("shanghai") || !w.isPinned("belgrade") || w.isPinned("buenos-aires") {
		t.Fatalf("default pins = %v, want China and Serbia only", w.pinnedPlaces)
	}
	panel := openDropdownPanel(t, tt, w, "Choose time zone", dropdownPlace)
	if err := panel.Click("Pin Argentina · Buenos Aires"); err != nil {
		t.Fatalf("pin Buenos Aires: %v", err)
	}
	panel.Frame()
	if w.zone != 0 {
		t.Errorf("pin button click changed selected place to %d, want Belgrade (0)", w.zone)
	}
	if !w.isPinned("buenos-aires") || !w.isPinned("shanghai") || !w.isPinned("belgrade") {
		t.Errorf("pins after pinning Buenos Aires = %v, want defaults plus buenos-aires", w.pinnedPlaces)
	}
	if len(saved) == 0 || !reflect.DeepEqual(saved[len(saved)-1].Pinned, []string{"shanghai", "belgrade", "buenos-aires"}) {
		t.Errorf("saved pins = %+v, want defaults + buenos-aires", saved)
	}
	panel.Advance(200 * time.Millisecond)
	panel.Frame()
	buenos, okT := panel.Find("Argentina · Buenos Aires")
	all, okA := panel.Find("All places")
	if !okT || !okA || buenos.Y >= all.Y {
		t.Errorf("pinned Buenos Aires not above All places (okT=%v okA=%v buenosY=%.1f allY=%.1f)", okT, okA, buenos.Y, all.Y)
	}
	if err := panel.Click("Unpin China · Shanghai"); err != nil {
		t.Fatalf("unpin Shanghai: %v", err)
	}
	panel.Frame()
	if w.isPinned("shanghai") || !w.isPinned("belgrade") || !w.isPinned("buenos-aires") {
		t.Errorf("pins after unpinning Shanghai = %v, want belgrade+buenos-aires", w.pinnedPlaces)
	}
	panel.Advance(200 * time.Millisecond)
	panel.Frame()
	serbia, okS := panel.Find("Serbia · Belgrade")
	buenos, okT = panel.Find("Argentina · Buenos Aires")
	if !okS || !okT || serbia.Y >= buenos.Y {
		t.Errorf("pinned order should keep Serbia before newly pinned Buenos Aires (serbiaY=%.1f buenosY=%.1f)", serbia.Y, buenos.Y)
	}
	if err := panel.Click("Unpin Serbia · Belgrade"); err != nil {
		t.Fatalf("unpin Serbia: %v", err)
	}
	panel.Frame()
	panel.Advance(200 * time.Millisecond)
	panel.Frame()
	if err := panel.Click("Unpin Argentina · Buenos Aires"); err != nil {
		t.Fatalf("unpin Argentina · Buenos Aires: %v", err)
	}
	panel.Frame()
	if len(w.pinnedPlaces) != 0 {
		t.Errorf("pins after unpinning all = %v, want empty", w.pinnedPlaces)
	}
	if _, ok := panel.Find("Pinned"); ok {
		t.Error("Pinned section header still shown with no pinned places")
	}
	if _, ok := panel.Find("All places"); !ok {
		t.Error("All places section missing with no pinned places")
	}
	last := saved[len(saved)-1]
	if last.Pinned == nil || len(last.Pinned) != 0 {
		t.Errorf("saved empty pins = %#v, want non-nil empty list", last.Pinned)
	}
	if err := panel.Click("Pin Argentina · Buenos Aires"); err != nil {
		t.Fatalf("re-pin Buenos Aires: %v", err)
	}
	panel.Frame()
	if err := panel.Click("Argentina · Buenos Aires"); err != nil {
		t.Fatalf("select Buenos Aires: %v", err)
	}
	panel.Frame()
	tt.Frame()
	if w.zone != 2 {
		if idx, ok := clock.FindPlace("buenos-aires"); !ok || w.zone != idx {
			t.Errorf("selected zone = %d, want Buenos Aires index", w.zone)
		}
	}
}

func TestPlaceByNameAliases(t *testing.T) {
	cases := map[string]string{
		"":                 "belgrade",
		"Belgrade":         "belgrade",
		"Serbia":           "belgrade",
		"Shanghai":         "shanghai",
		"Shenzhen":         "shenzhen",
		"Huizhou":          "huizhou",
		"深圳":               "shenzhen",
		"惠州":               "huizhou",
		"China":            "shanghai",
		"Tokyo":            "tokyo",
		"东京":               "tokyo",
		"日本 东京":            "tokyo",
		"America/New_York": "new-york",
		"new-york":         "new-york",
	}
	for query, want := range cases {
		p, err := placeByName(query)
		if err != nil {
			t.Errorf("placeByName(%q): %v", query, err)
			continue
		}
		if p.ID != want {
			t.Errorf("placeByName(%q) = %q, want %q", query, p.ID, want)
		}
	}
	if _, err := placeByName("atlantis"); err == nil {
		t.Error("placeByName(atlantis) succeeded")
	}
}

func TestFlipBadgeLocalized(t *testing.T) {
	at := time.Date(2026, 6, 15, 16, 42, 0, 0, clock.Belgrade)
	if got, want := flipBadgeTextLang(at, false, langZH), "周一 15"; got != want {
		t.Errorf("Chinese 24h badge = %q, want %q", got, want)
	}
	if got, want := flipBadgeTextLang(at, true, langZH), "周一 15 · 下午"; got != want {
		t.Errorf("Chinese 12h PM badge = %q, want %q", got, want)
	}
	morning := time.Date(2026, 6, 15, 9, 5, 0, 0, clock.Belgrade)
	if got, want := flipBadgeTextLang(morning, true, langZH), "周一 15 · 上午"; got != want {
		t.Errorf("Chinese 12h AM badge = %q, want %q", got, want)
	}
	if got, want := flipBadgeTextLang(at, true, langEN), "MON 15 · PM"; got != want {
		t.Errorf("English 12h badge = %q, want %q", got, want)
	}
}
