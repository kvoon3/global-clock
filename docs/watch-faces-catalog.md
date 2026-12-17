# Apple Watch face reference catalog

This catalog backs the replication of Apple Watch faces as Global Clock faces.
It lists every face in the current Apple lineup, the faces chosen for
replication, and the reasons the rest are deferred. All imagery referenced here
comes from Apple's own pages. Working copies of the images and the research
manifests live outside the repository and are not committed; the official
pages remain the canonical reference.

## Selection criteria

A face is a candidate when all four hold.

1. Apple documents it in the current [watchOS 27 face gallery](https://support.apple.com/guide/watch/faces-and-features-apde9218b440/27/watchos/27).
2. The look is fully drawable with vector shapes and text. Faces whose art is
   a user photo, a 3D character, or a photoreal render are out.
3. The default look needs no live data the app does not have. Complication
   stacks that show weather, UV, heart rate, or workouts would render made-up
   numbers, so data-dense faces wait until those sources exist.
4. The face adds a look the five existing faces do not cover.

Replicas follow the `ios` face precedent. They draw one canonical look at
Apple's proportions, keep a 12-hour dial, and ignore the dark and hour12
settings, unless the face has an official light and dark pair.

## Batch 1 picks

References: the gallery page above for the canonical shot of each face, plus
the Apple Newsroom releases listed under Sources. Colors are sampled from
Apple's imagery and are approximate.

| Face | Apple zh-Hans name | Introduced | Kind |
| --- | --- | --- | --- |
| California | 加州 | watchOS 6 (2019) | analog |
| Numerals Duo | 双行数字 | watchOS 6 (2019) | digital |
| Numerals Mono | 单行数字 | watchOS 6 (2019) | analog hybrid |
| Typograph | 字体排印 | watchOS 7 (2020) | digital |
| GMT | GMT | watchOS 7 (2020) | analog |
| Stripes | 条纹 | watchOS 7 (2020) | digital |
| Contour | 轮廓 | watchOS 8 (2021) | analog |
| Exactograph | 精准时图 | watchOS 26 (2025) | analog |

### California

Eggshell dial `#f2ecdd`, full screen. The top half carries fat rounded Roman
numerals (X, XI, XII, I, II), the bottom half bold Arabic numerals (4 through
8), in blue-charcoal `#3b4254`. Pill markers replace 3 and 9. A fine dot ring
runs at the edge, and a triangle sits at 12. Hands are white outlined batons
with a red second hand. An official dark variant swaps the dial to black with
light numerals; the replica ships both.

### Numerals Duo

Black ground. The time renders as four giant periwinkle `#8b93f8`
rounded-slab digits in a 2×2 grid ("10" over "09") that fills the face. No
hands, dial, or ticks.

### Numerals Mono

Black ground. One giant magenta `#c5389e` slab numeral for the current hour
fills the face. Pale pink lozenge hour and minute hands overlay it, with a
thin orange second hand and an orange center dot.

### Typograph

Blush pink-cream ground `#f6dfdd`. Giant high-contrast serif numerals 12, 9,
6, 3 fill the four quadrants in charcoal navy `#2b3242`, Didot fashion-magazine
style. White outlined baton hands with a thin red second hand. The replica
bundles an OFL-licensed serif in place of Apple's proprietary typeface.

### GMT

Black dial with white Arabic numerals 1 to 12 and white sword hands. An outer
24-hour bezel splits steel blue (day) from red (night) with tick indices and a
triangle at 12, tracking a second time zone. Red second hand.

### Stripes

Full-screen horizontal bands in sky blue `#4db8e8`, deep navy `#153a6b`, and
violet `#7a52d6`. White baton hands and a thin white second hand over the
bands. Apple ships count, color, and angle options; the replica draws the
canonical three-band horizontal look.

### Contour

Black ground. Cream `#f5ecd7` numerals wrap the rounded edge of the square
display, bending around the corner radius. The current hour numeral is
expanded, its neighbors smaller. Slim white baton hands, thin red second hand,
no tick ring.

### Exactograph

White ground. Three separated, color-coded regulator tracks: an inner
coral-red `#f55b4e` hours dial with numerals 12, 3, 6, 9, a middle pink
`#f5a0c0` minutes arc with numerals, and an outer light-gray `#d4d4d4` seconds
arc. Black numerals with fine tick rings, and slim black hands for each track.

## Current lineup

All 65 faces the watchOS 27 gallery documents, with Apple's zh-Hans name,
introducing release, and disposition. Versions for the seasonal faces come
from Apple release notes; a handful are approximate and the catalog research
flags them as such.

| Face | zh-Hans | Introduced | Disposition |
| --- | --- | --- | --- |
| California | 加州 | watchOS 6 (2019) | batch 1 |
| Numerals Duo | 双行数字 | watchOS 6 (2019) | batch 1 |
| Numerals Mono | 单行数字 | watchOS 6 (2019) | batch 1 |
| Typograph | 字体排印 | watchOS 7 (2020) | batch 1 |
| GMT | GMT | watchOS 7 (2020) | batch 1 |
| Stripes | 条纹 | watchOS 7 (2020) | batch 1 |
| Contour | 轮廓 | watchOS 8 (2021) | batch 1 |
| Exactograph | 精准时图 | watchOS 26 (2025) | batch 1 |
| Simple | 简约 | watchOS 1 (2015) | vector, later batch |
| Utility | 实用 | watchOS 1 (2015) | vector, later batch |
| Color | 彩色 | watchOS 1 (2015) | vector, later batch |
| X-Large | 大文字 | watchOS 1 (2015) | vector, later batch |
| Meridian | 子午线 | watchOS 6 (2019) | vector, later batch |
| Metropolitan | 大都会 | watchOS 9 (2022) | vector, later batch |
| Count Up | 正计时 | watchOS 7 (2020) | vector, later batch |
| Palette | 调色盘 | watchOS 10 (2023) | vector, later batch |
| Flux | 流转 | watchOS 11 (2024) | vector, later batch |
| Unity | 团结 | watchOS 7.3 (2021) | vector, later batch |
| Unity Bloom | 团结之花 | 2024/2025 season | vector, later batch |
| Unity Lights | 团结之光 | watchOS 8.3 (2022) | vector, later batch |
| Unity Mosaic | 团结马赛克 | watchOS 9 (2023) | vector, later batch |
| Unity Rhythm | 团结之韵 | 2025 season | vector, later batch |
| Pride Analog | 彩虹指针 | watchOS 5 (2018) | vector, later batch |
| Pride Celebration | 彩虹庆典 | 2023 season | vector, later batch |
| Pride Digital | 彩虹数字 | watchOS 4 (2018) | vector, later batch |
| Pride Harmony | 彩虹和谐 | watchOS 11.5 (2025) | vector, later batch |
| Pride Luminance | 彩虹流光 | watchOS 26.5 (2026) | vector, later batch |
| Pride Radiance | 彩虹光辉 | watchOS 10.5 (2024) | vector, later batch |
| Pride Threads | 彩虹线条 | watchOS 8.1 (2022) | vector, later batch |
| Pride Woven | 彩虹编织 | watchOS 7.5 (2021) | vector, later batch |
| Solar Analog | 太阳指针 | watchOS 10 (2023) | later, needs a sun-path model |
| Solar Dial | 太阳刻度盘 | watchOS 6 (2019) | later, needs a sun-path model |
| Solar Graph | 太阳轨迹图 | watchOS 10 (2023) | later, needs a sun-path model |
| Lunar | 月相 | watchOS 9 (2022) | later, moon phase is computable |
| World Time | 世界时间 | watchOS 8 (2021) | later, needs a simplified map |
| Breathe | 呼吸 | watchOS 5 (2018) | later, animated bloom |
| Chronograph Pro | 计时码表专业 | watchOS 7 (2020) | later, dense subdials |
| Infograph | 图文 | watchOS 5 (2018) | needs live data |
| Modular | 模块 | watchOS 1 (2015) | needs live data |
| Modular Compact | 紧凑模块 | watchOS 6 (2019) | needs live data |
| Modular Duo | 双模块 | watchOS 8 (2021) | needs live data |
| Modular Ultra | Ultra 模块 | watchOS 9 (2022) | needs live data |
| Siri Modular | Siri 模块 | watchOS 27 (2026) | needs live data |
| Activity Analog | 健身记录指针 | watchOS 3 (2016) | needs activity data |
| Activity Digital | 健身记录数字 | watchOS 3 (2016) | needs activity data |
| Artist | 艺术家 | watchOS 7 (2020) | generative art content |
| Astronomy | 天文 | watchOS 1 (2015) | photoreal render |
| Reflections | 反射 | watchOS 11 (2024) | photoreal render |
| Flow | 流动 | watchOS 26 (2025) | liquid glass art |
| Photos | 照片 | watchOS 2 (2015) | user photo content |
| Kaleidoscope | 万花筒 | watchOS 4 (2017) | user photo content |
| Memoji | 拟我表情 | watchOS 7 (2020) | user content |
| Timelapse | 延时摄影 | watchOS 2 (2015) | video content |
| Motion | 动态 | watchOS 1 (2015) | animated photo content |
| Playtime | 欢乐时光 | watchOS 9 (2022) | 3D character content |
| Mickey Mouse and Minnie Mouse | 米奇和米妮 | watchOS 1 (2015) | licensed characters |
| Snoopy | 史努比 | watchOS 10 (2023) | licensed characters |
| Nike Analog | Nike 指针 | 2019 era | licensed brand |
| Nike Bounce | Nike 回弹 | watchOS 8 (2021) | licensed brand |
| Nike Compact | Nike 紧凑模块 | watchOS 7 (2020) | licensed brand |
| Nike Digital | Nike 数字 | 2019 era | licensed brand |
| Nike Globe | Nike 地球 | watchOS 10 (2023) | licensed brand |
| Nike Hybrid | Nike 混合 | 2019 era | licensed brand |
| Wayfinder | 寻路者 | watchOS 9 (2022) | Ultra instrument cluster |
| Waypoint | 航点 | watchOS 26 (2025) | Ultra instrument cluster |

Hermès faces ship outside the gallery on Hermès channels and stay out of scope
as licensed designs. Fourteen faces Apple retired (among them the original
Numerals, Portrait, Fire and Water, Gradient, and Toy Story) are out of scope
while the gallery defines the target lineup.

## Sources

- [Apple Watch faces and their features](https://support.apple.com/guide/watch/faces-and-features-apde9218b440/27/watchos/27),
  the watchOS 27 user guide gallery. Canonical shot and feature list per face.
- [Apple Newsroom](https://www.apple.com/newsroom/), releases from watchOS 7
  through watchOS 27. High-resolution press imagery and per-release face
  introductions.
- The watchOS entries on Wikipedia supplied the version backbone; every face
  entry was confirmed against the Apple pages above.

The research working copies (65 guide shots, 46 press images, per-face visual
specs, and the 90-entry catalog including retired faces) live in an
uncommitted `.refs/` directory. Their manifests list the exact image URLs, so
any image can be fetched again from the official source.
