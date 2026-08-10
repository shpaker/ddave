package tileset

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"sort"
)

// Placement — где тайл лежит в атласе.
type Placement struct {
	Index int `json:"index"`
	X     int `json:"x"`
	Y     int `json:"y"`
	W     int `json:"w"`
	H     int `json:"h"`
}

// Atlas — все тайлы одного режима, уложенные в одну картинку.
//
// Одна текстура вместо четырёх сотен мелких — это не наша прихоть, а
// требование любого современного GPU: каждая смена текстуры стоит отдельного
// вызова отрисовки. В 1990-м всё было ровно наоборот: видеопамять была
// дефицитом, и спрайты хранили как можно мельче.
type Atlas struct {
	Img    *image.RGBA
	Places []Placement
}

// BuildAtlas раскладывает тайлы по строкам в картинку шириной maxWidth.
//
// transparentFrom — с какого индекса тайлы считаются спрайтами и получают
// прозрачный нулевой цвет. Фоновые тайлы остаются непрозрачными: у них
// чёрный — это честный чёрный, а не дырка.
func BuildAtlas(set *Set, maxWidth, transparentFrom int) *Atlas {
	const pad = 1

	places := make([]Placement, len(set.Tiles))
	x, y, rowH := pad, pad, 0
	for i, t := range set.Tiles {
		if x+t.W+pad > maxWidth {
			x = pad
			y += rowH + pad
			rowH = 0
		}
		places[i] = Placement{Index: i, X: x, Y: y, W: t.W, H: t.H}
		x += t.W + pad
		if t.H > rowH {
			rowH = t.H
		}
	}
	height := y + rowH + pad

	img := image.NewRGBA(image.Rect(0, 0, maxWidth, height))
	// Фон атласа — прозрачный, чтобы пустоты не мешали.
	for i, t := range set.Tiles {
		p := places[i]
		sub := t.Image(set.Palette, i >= transparentFrom)
		draw.Draw(img,
			image.Rect(p.X, p.Y, p.X+p.W, p.Y+p.H),
			sub, image.Point{}, draw.Src)
	}
	return &Atlas{Img: img, Places: places}
}

// SavePNG пишет атлас на диск.
func (a *Atlas) SavePNG(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("создание %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()
	if err := png.Encode(f, a.Img); err != nil {
		return fmt.Errorf("запись %s: %w", path, err)
	}
	return nil
}

// SaveSheet рисует обзорный лист: тайлы по сетке, с рамками и подсветкой
// каждого десятого. Нужен человеку — посмотреть глазами, что извлеклось.
func SaveSheet(set *Set, path string, cols, cell int, from, to int) error {
	if to > len(set.Tiles) {
		to = len(set.Tiles)
	}
	n := to - from
	if n <= 0 {
		return fmt.Errorf("нечего рисовать: диапазон %d..%d", from, to)
	}
	rows := (n + cols - 1) / cols

	img := image.NewRGBA(image.Rect(0, 0, cols*cell, rows*cell))
	// Тёмно-синий фон в духе отладочных экранов эпохи.
	draw.Draw(img, img.Bounds(), &image.Uniform{color.RGBA{16, 16, 40, 255}},
		image.Point{}, draw.Src)

	for i := from; i < to; i++ {
		k := i - from
		cx, cy := (k%cols)*cell, (k/cols)*cell

		// Шахматная подложка, чтобы прозрачность была видна.
		for yy := 0; yy < cell; yy++ {
			for xx := 0; xx < cell; xx++ {
				if (xx/4+yy/4)%2 == 0 {
					img.Set(cx+xx, cy+yy, color.RGBA{40, 40, 60, 255})
				}
			}
		}

		t := set.Tiles[i]
		sub := t.Image(set.Palette, i >= FixedTileCount)
		draw.Draw(img,
			image.Rect(cx+1, cy+1, cx+1+min(t.W, cell-2), cy+1+min(t.H, cell-2)),
			sub, image.Point{}, draw.Over)

		// Каждый десятый тайл помечаем красной точкой — ориентир при счёте.
		if i%10 == 0 {
			img.Set(cx+cell-2, cy+1, color.RGBA{255, 60, 60, 255})
			img.Set(cx+cell-3, cy+1, color.RGBA{255, 60, 60, 255})
			img.Set(cx+cell-2, cy+2, color.RGBA{255, 60, 60, 255})
		}
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	return png.Encode(f, img)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// SizeHistogram возвращает размеры тайлов и их количество — для отчёта.
func (s *Set) SizeHistogram() []string {
	type key struct{ w, h int }
	counts := map[key]int{}
	for _, t := range s.Tiles {
		counts[key{t.W, t.H}]++
	}
	out := make([]string, 0, len(counts))
	type row struct {
		k key
		n int
	}
	rows := make([]row, 0, len(counts))
	for k, n := range counts {
		rows = append(rows, row{k, n})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].n > rows[j].n })
	for _, r := range rows {
		out = append(out, fmt.Sprintf("%dx%d: %d", r.k.w, r.k.h, r.n))
	}
	return out
}
