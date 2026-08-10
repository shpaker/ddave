package state

import (
	"fmt"

	"github.com/shpaker/dddave/internal/domain/game"
	"github.com/shpaker/dddave/internal/domain/level"
	"github.com/shpaker/dddave/internal/port"
)

// ViewMode — как показывать мир.
type ViewMode int

// Режимы просмотра, переключаются клавишей F1 по кругу.
const (
	// ViewNormal — обычная игра.
	ViewNormal ViewMode = iota
	// ViewDebug — настоящая графика плюс хитбоксы и сетка поверх.
	ViewDebug
	// ViewBlockout — цветные прямоугольники вместо графики.
	ViewBlockout
)

// Next возвращает следующий режим по кругу.
func (v ViewMode) Next() ViewMode {
	if v >= ViewBlockout {
		return ViewNormal
	}
	return v + 1
}

// String возвращает имя режима для нижней панели.
func (v ViewMode) String() string {
	switch v {
	case ViewDebug:
		return "DEBUG"
	case ViewBlockout:
		return "BLOCKOUT"
	default:
		return "GRAPHICS"
	}
}

// Цвета отладочного слоя.
var (
	colorGrid       = port.RGB(40, 40, 70)
	colorHitbox     = port.RGB(255, 255, 0)
	colorProbeFree  = port.RGB(60, 255, 60)
	colorProbeBlock = port.RGB(255, 60, 60)
	colorTileMark   = port.RGB(255, 0, 255)
)

// drawDebugOverlay рисует поверх мира то, чем игра на самом деле считает
// столкновения.
//
// Смысл затеи простой: физика невидима, и «он тут почему-то застревает» —
// самый выматывающий сорт багов. Стоит показать восемь точек, которыми Дэйв
// щупает мир, и причина находится за секунды.
func (p *PlayScreen) drawDebugOverlay(r port.Renderer) {
	if p.session == nil {
		return
	}
	lay := p.layout
	cam := p.cam.X()

	// Сетка тайлов — чтобы видеть, по каким клеткам идёт расчёт.
	first := cam / level.TileSize
	last := (cam+lay.ViewWidth)/level.TileSize + 1
	for tx := first; tx <= last && tx <= level.Width; tx++ {
		sx := tx*level.TileSize - cam + lay.ViewX
		r.FillRect(sx, lay.ViewY, 1, lay.ViewHeight, colorGrid)
	}
	for ty := 0; ty <= level.Height; ty++ {
		sy := ty*level.TileSize + lay.ViewY
		r.FillRect(lay.ViewX, sy, lay.ViewWidth, 1, colorGrid)
	}

	pl := &p.session.Player
	sx := pl.X - cam + lay.ViewX
	sy := pl.Y + lay.ViewY
	h := p.physics.Hitbox

	// Рамка хитбокса. Именно она, а не спрайт, определяет столкновения:
	// в CGA, EGA и VGA Дэйв разной ширины, а физика обязана быть одинаковой.
	x0, x1 := h.LeftUpperX, h.RightUpperX
	y0, y1 := h.TopLeftY, h.BottomLeftY
	r.StrokeRect(sx+x0, sy+y0, x1-x0+1, y1-y0+1, colorHitbox)

	// Восемь щупающих точек: зелёная — свободно, красная — упёрлись.
	c := p.session.Contact
	probes := []struct {
		x, y  int
		clear bool
	}{
		{h.TopLeftX, h.TopLeftY, c.TopLeft},
		{h.TopRightX, h.TopRightY, c.TopRight},
		{h.RightUpperX, h.RightUpperY, c.RightUpper},
		{h.RightLowerX, h.RightLowerY, c.RightLower},
		{h.BottomRightX, h.BottomRightY, c.BottomRight},
		{h.BottomLeftX, h.BottomLeftY, c.BottomLeft},
		{h.LeftLowerX, h.LeftLowerY, c.LeftLower},
		{h.LeftUpperX, h.LeftUpperY, c.LeftUpper},
	}
	for _, pr := range probes {
		color := colorProbeFree
		if !pr.clear {
			color = colorProbeBlock
		}
		r.FillRect(sx+pr.x-1, sy+pr.y-1, 3, 3, color)
	}

	// Клетка, в которой Дэйв считается находящимся.
	tx, ty := p.session.PlayerTile()
	r.StrokeRect(tx*level.TileSize-cam+lay.ViewX, ty*level.TileSize+lay.ViewY,
		level.TileSize, level.TileSize, colorTileMark)

	p.drawDebugText(r, tx, ty)
}

func (p *PlayScreen) drawDebugText(r port.Renderer, tx, ty int) {
	pl := &p.session.Player

	flags := ""
	add := func(cond bool, s string) {
		if cond {
			flags += s
		}
	}
	add(pl.OnGround, "G")
	add(pl.Jumping, "J")
	add(pl.Climbing, "C")
	add(pl.Jetpack, "P")
	add(!pl.Alive(), "X")
	if flags == "" {
		flags = "-"
	}

	r.DrawText(4, p.layout.ViewY+2,
		fmt.Sprintf("XY %d,%d  T %d,%d  %s", pl.X, pl.Y, tx, ty, flags),
		port.RGB(255, 255, 120))
	r.DrawText(4, p.layout.ViewY+14,
		fmt.Sprintf("CAM %d  TICK %d  DIR %+d", p.cam.X(), p.session.Tick, pl.LastDir),
		port.RGB(200, 200, 100))
}

// hitboxSize возвращает размеры хитбокса — пригодится в тестах и в UI.
func hitboxSize(h game.Hitbox) (w, hgt int) {
	return h.RightUpperX - h.LeftUpperX + 1, h.BottomLeftY - h.TopLeftY + 1
}
