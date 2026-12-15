# Roadmap

Deferred faces and the open-source references gathered so far. Each needs a
short design check against the references below before implementation.

## Electronic watch face

Status: deferred pending reference review and a design pick.

Wanted: a realistic electronic watch face with clean, aligned segments, like a
real Casio / G-Shock LCD rather than a plain text readout. No light/dark
variant needed once this is a skeuomorphic face.

References gathered:

- [keshikan/DSEG](https://github.com/keshikan/DSEG): free 7-segment and
  14-segment font family (SIL OFL 1.1). Embedding a DSEG face would give
  professionally aligned segment glyphs without hand-drawn polygons.
- [andygock/seven-segment-display](https://github.com/andygock/seven-segment-display):
  MIT SVG web component; segment shapes based on the first Casio G-Shock
  DW-5000C.
- [3Quarks Segment Display](http://www.3quarks.com/en/SegmentDisplay):
  segment geometry generator with symmetrical, flattened, pointed and rounded
  corner forms; useful for checking thickness, spacing and bevel settings.
- [bashennekam/casio-f91w](https://github.com/bashennekam/casio-f91w) and demo
  <https://casio-f91w.snoepfabriek.com/>: browser Casio F-91W replica with
  LCD glass, case, date and stopwatch styling.
- [ManzDev Pure CSS Casio F-91W](https://manzdev.github.io/twitch-casio):
  pure CSS watch body, LCD crystal shine and pixel-accurate proportions.
- [sntoshx/DigitalClock](https://github.com/sntoshx/DigitalClock): vanilla
  JS/SVG polygon seven-segment clock.

Open design choice: a clean modern LCD/LED seven-segment panel, or a fuller
Casio F-91W style watch face with bezel, crystal reflection, title and date.

## Nixie tube clock

Status: deferred pending reference review and a design pick.

Wanted: a photorealistic Nixie clock. Both unlit tubes/electrodes and lit
digits must be visible, and the glow/filaments must flicker on every digit
ignition and extinction. Fixed skeuomorphic look, no light/dark variant.

References gathered:

- [joeparadiso/nixie-tube-clock](https://github.com/joeparadiso/nixie-tube-clock):
  pure HTML/CSS/JS IN-12 simulation; glass reflections, dark unlit digit
  stack, layered orange glow, flicker keyframes and cathode cycling. Preview
  images live under `images/ProjectImage.png` and `images/nixieImgExample.png`.
- [qwerji/nixie-clock](https://github.com/qwerji/nixie-clock): JavaScript
  Nixie clock imitation (GPL-3.0), live demo at
  <http://test.bentswanson.com/nixie>.
- [CodePen: Nixie Tube Clock by RAFA3L](https://codepen.io/RAFA3L/pen/PoVYoPN)
  and [Nixie Clock by episodedesign](https://codepen.io/episodedesign/details/BaZeQx):
  pure CSS/JS glow and tube treatments.
- [zhusee2/Nixie-Clock](https://github.com/zhusee2/Nixie-Clock) and
  [utsavpatel562/CSS-JavaScript](https://github.com/utsavpatel562/CSS-JavaScript):
  additional browser Nixie implementations.
- [GitHub topic: nixie-clock](https://github.com/topics/nixie-clock): hardware
  and firmware projects with real-tube photos for proportion and color
  reference (IN-12, IN-14, IN-18).

Open design choice: six-tube HH:MM:SS layout with leading-hour blank tube and
blinking neon separators, or four-tube HH:MM; cathode wire shapes; glow bloom
and ignition/extinction flicker curve.
