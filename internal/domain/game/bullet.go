package game

import "github.com/shpaker/dddave/internal/domain/level"

// Bullet — летящий снаряд.
//
// В воздухе одновременно может быть ровно одна пуля Дэйва и одна пуля
// монстров. Это не геймдизайнерская находка, а наследие железа: держать массив
// снарядов и проверять каждый на 8086 было непозволительной роскошью. Зато
// ограничение отлично работает на напряжение — промахнулся, и стреляй заново.
type Bullet struct {
	X, Y   int
	Dir    Direction
	Active bool
}

// Fire запускает пулю из точки (x, y) в направлении dir.
func (b *Bullet) Fire(x, y int, dir Direction) {
	if dir == DirNone {
		dir = DirRight
	}
	b.X, b.Y, b.Dir, b.Active = x, y, dir, true
}

// Stop гасит пулю.
func (b *Bullet) Stop() { b.Active = false }

// Update двигает пулю и гасит её при встрече со стеной или краем кадра.
//
// cameraX нужен, чтобы гасить пули, улетевшие за пределы видимого: в оригинале
// снаряд живёт ровно столько, сколько виден на экране.
func (b *Bullet) Update(s *Session, speed, cameraX, viewWidth int) {
	if !b.Active {
		return
	}

	b.X += int(b.Dir) * speed

	// Врезалась в стену.
	if !probe(s.Level, s.Tiles, b.X, b.Y).Clear {
		b.Stop()
		return
	}
	// Улетела за край мира или за край кадра.
	if b.X < 0 || b.X >= level.PixelWidth() ||
		b.X < cameraX-level.TileSize || b.X > cameraX+viewWidth+level.TileSize {
		b.Stop()
	}
}
