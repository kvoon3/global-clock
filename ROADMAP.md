# Roadmap

Deferred faces, pending a short design check against the references below.

## More Apple Watch faces

The first batch of eight replicas shipped in 0.6.0. The next vector-friendly
candidates from the reference catalog ([docs/watch-faces-catalog.md](docs/watch-faces-catalog.md)):
Simple, Utility, Color, Meridian, Metropolitan, Count Up, X-Large, Palette,
Flux, the Unity and Pride families, and the Solar family (needs a sun-path
model). Data-dense and photo-licensed faces stay out until the app gains
those sources.

## Electronic watch face

A realistic LCD face with clean, aligned segments, like a Casio / G-Shock.
No light/dark variant once it is skeuomorphic.

References:

- [keshikan/DSEG](https://github.com/keshikan/DSEG): free 7- and 14-segment
  fonts (SIL OFL 1.1).
- [andygock/seven-segment-display](https://github.com/andygock/seven-segment-display):
  MIT SVG web component based on the DW-5000C.
- [3Quarks Segment Display](http://www.3quarks.com/en/SegmentDisplay):
  segment geometry generator.
- [bashennekam/casio-f91w](https://github.com/bashennekam/casio-f91w) and
  [demo](https://casio-f91w.snoepfabriek.com/): browser Casio F-91W replica.
- [ManzDev Pure CSS Casio F-91W](https://manzdev.github.io/twitch-casio):
  proportions and LCD effects.
- [sntoshx/DigitalClock](https://github.com/sntoshx/DigitalClock):
  SVG polygon seven-segment clock.

Open choice: a clean seven-segment panel, or a fuller F-91W style watch.

## Nixie tube clock

Photorealistic Nixie clock with unlit and lit tubes visible, flickering glow
on ignition and extinction. Fixed look, no light/dark variant.

References:

- [joeparadiso/nixie-tube-clock](https://github.com/joeparadiso/nixie-tube-clock):
  IN-12 simulation; preview under `images/ProjectImage.png` and
  `images/nixieImgExample.png`.
- [qwerji/nixie-clock](https://github.com/qwerji/nixie-clock): GPL-3.0
  imitation; [demo](http://test.bentswanson.com/nixie).
- [CodePen: Nixie Tube Clock by RAFA3L](https://codepen.io/RAFA3L/pen/PoVYoPN)
  and [episodedesign](https://codepen.io/episodedesign/details/BaZeQx).
- [zhusee2/Nixie-Clock](https://github.com/zhusee2/Nixie-Clock) and
  [utsavpatel562/CSS-JavaScript](https://github.com/utsavpatel562/CSS-JavaScript).
- [GitHub topic: nixie-clock](https://github.com/topics/nixie-clock):
  photos for proportion and color reference.

Open choice: six-tube HH:MM:SS with leading blank hour and blinking
separators, or four-tube HH:MM; cathode shapes; glow and flicker curve.
## Dynamic backgrounds

First wave shipped: procedural shader wallpapers (Aurora Flow, Night Drift,
Water Light), a time-synced Day Cycle scene, and timed rotation pools. Further
ideas: more procedural scenes (fog, contour maps), optional per-wallpaper
speed/palette controls, weather or real sunrise/sunset sync, and lightweight
photo-motion variants.
