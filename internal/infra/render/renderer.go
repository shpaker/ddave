// Package render реализует порт вывода поверх Ebitengine.
//
// Это единственное место в игре, которое знает, что такое ebiten.Image.
// Всё остальное разговаривает с ним через интерфейс port.Renderer и понятия
// не имеет, кто там на самом деле рисует.
package render

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/basicfont"

	"github.com/shpaker/dddave/internal/port"
)

// TileSource — источник тайлов. На ранних этапах его нет вовсе (мы играем
// цветными прямоугольниками), поэтому Renderer обязан переживать nil.
type TileSource interface {
	// Tile возвращает картинку тайла или nil, если такого тайла нет.
	Tile(index int) *ebiten.Image
}

// Renderer рисует на одном логическом экране 320x200.
type Renderer struct {
	dst *ebiten.Image
	// tiles — набор для мира: он меняется вместе с видеорежимом.
	tiles TileSource
	// uiTiles — набор для интерфейса, всегда один и тот же.
	//
	// Так надо, потому что наборы разных видеорежимов содержат разное число
	// картинок (158 в VGA, 239 в CGA, 401 в EGA), и после спрайтов нумерация
	// расходится: тайл «SCORE» в CGA — это уже что-то другое. Мир рисуем в
	// выбранной эпохе, а панель — всегда одну и ту же.
	uiTiles TileSource
	font    text.Face

	// clip ограничивает вывод; пустой прямоугольник означает «без ограничения».
	clip image.Rectangle

	// временные объекты, чтобы не мусорить аллокациями каждый кадр
	whitePixel *ebiten.Image
}

// New создаёт рендерер. dst задаётся каждый кадр через Begin.
func New() *Renderer {
	white := ebiten.NewImage(1, 1)
	white.Fill(color.White)
	return &Renderer{
		whitePixel: white,
		font:       text.NewGoXFace(basicfont.Face7x13),
	}
}

// SetTileSource подключает тайлсет мира. Можно передать nil — тогда DrawTile
// нарисует заглушку-прямоугольник, что как раз и нужно на стадии блокаута.
func (r *Renderer) SetTileSource(ts TileSource) { r.tiles = ts }

// SetUITileSource подключает набор, из которого берутся надписи интерфейса.
func (r *Renderer) SetUITileSource(ts TileSource) { r.uiTiles = ts }

// uiFrom — с какого номера тайлы считаются интерфейсными.
//
// Всё, что выше этой границы, — надписи, цифры и логотип; они всегда берутся
// из постоянного набора. Ниже неё лежат пули (127, 128) и кадры гибели
// (129..132) — это часть мира, и рисоваться они должны в выбранной эпохе.
const uiFrom = 133

// Begin привязывает рендерер к экрану текущего кадра.
func (r *Renderer) Begin(dst *ebiten.Image) {
	r.dst = dst
	r.clip = image.Rectangle{}
}

// target возвращает поверхность с учётом текущего ограничения вывода.
func (r *Renderer) target() *ebiten.Image {
	if r.dst == nil {
		return nil
	}
	if r.clip.Empty() {
		return r.dst
	}
	return r.dst.SubImage(r.clip).(*ebiten.Image)
}

func toRGBA(c port.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

// Fill заливает весь экран.
func (r *Renderer) Fill(c port.Color) {
	if dst := r.target(); dst != nil {
		dst.Fill(toRGBA(c))
	}
}

// FillRect рисует сплошной прямоугольник.
func (r *Renderer) FillRect(x, y, w, h int, c port.Color) {
	dst := r.target()
	if dst == nil || w <= 0 || h <= 0 {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(w), float64(h))
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(toRGBA(c))
	dst.DrawImage(r.whitePixel, op)
}

// StrokeRect рисует рамку толщиной в пиксель.
func (r *Renderer) StrokeRect(x, y, w, h int, c port.Color) {
	if w <= 0 || h <= 0 {
		return
	}
	r.FillRect(x, y, w, 1, c)
	r.FillRect(x, y+h-1, w, 1, c)
	r.FillRect(x, y, 1, h, c)
	r.FillRect(x+w-1, y, 1, h, c)
}

// DrawTile рисует тайл из тайлсета. Если тайлсета нет — рисует заглушку,
// чтобы на стадии блокаута всё равно было что-то видно.
func (r *Renderer) DrawTile(tile int, x, y int, flipX bool) {
	dst := r.target()
	if dst == nil {
		return
	}
	var img *ebiten.Image
	if tile >= uiFrom && r.uiTiles != nil {
		img = r.uiTiles.Tile(tile)
	} else if r.tiles != nil {
		img = r.tiles.Tile(tile)
	}
	if img == nil {
		// Заглушка: серый квадрат с номером «на глазок» через оттенок.
		r.FillRect(x, y, 16, 16, port.Color{R: 90, G: 90, B: 110, A: 255})
		return
	}

	op := &ebiten.DrawImageOptions{}
	w := img.Bounds().Dx()
	if flipX {
		// Отражаем относительно собственной ширины: Дэйв разворачивается.
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(float64(w), 0)
	}
	op.GeoM.Translate(float64(x), float64(y))
	dst.DrawImage(img, op)
}

// TileSize сообщает размеры тайла. Без тайлсета отвечает 16x16.
func (r *Renderer) TileSize(tile int) (int, int) {
	src := r.tiles
	if tile >= uiFrom && r.uiTiles != nil {
		src = r.uiTiles
	}
	if src == nil {
		return 16, 16
	}
	img := src.Tile(tile)
	if img == nil {
		return 16, 16
	}
	b := img.Bounds()
	return b.Dx(), b.Dy()
}

// DrawText печатает строку. Пока это служебный растровый шрифт;
// на этапе полировки его заменит настоящий шрифт из DAVE.EXE.
func (r *Renderer) DrawText(x, y int, s string, c port.Color) {
	dst := r.target()
	if dst == nil || r.font == nil {
		return
	}
	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(toRGBA(c))
	text.Draw(dst, s, r.font, op)
}

// SetClip ограничивает вывод прямоугольником. Нулевой размер снимает лимит.
func (r *Renderer) SetClip(x, y, w, h int) {
	if w <= 0 || h <= 0 {
		r.clip = image.Rectangle{}
		return
	}
	r.clip = image.Rect(x, y, x+w, y+h)
}

// Проверка на этапе компиляции, что порт реализован целиком.
var _ port.Renderer = (*Renderer)(nil)
