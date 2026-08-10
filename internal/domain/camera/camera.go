// Package camera решает, какой кусок уровня показывать игроку.
//
// Здесь мы сознательно отходим от оригинала — и стоит объяснить, от чего
// именно. В 1990-м плавный скроллинг на PC был технически мучителен: EGA не
// умела аппаратно сдвигать картинку так, как это делали игровые приставки, и
// перерисовывать весь экран каждый кадр было слишком дорого. Кармак решит эту
// задачу лишь через год, придумав для Commander Keen «adaptive tile refresh».
// А Ромеро в «Дэйве» поступил честно и дёшево: дошёл до края — экран уезжает
// на три четверти, по тайлу за кадр.
//
// Мы умеем и так, и так: плавная камера включена по умолчанию, оригинальное
// поведение живёт рядом и включается одной строчкой в конфиге.
package camera

// Mode — способ следить за игроком.
type Mode string

// Режимы камеры.
const (
	// Smooth — плавная камера нашего ремейка.
	Smooth Mode = "smooth"
	// Original — поведение 1990 года: рывок на 15 тайлов.
	Original Mode = "original"
)

// Config — настройки камеры.
type Config struct {
	Mode Mode
	// TileSize — сторона тайла в пикселях.
	TileSize int
	// ViewWidth — ширина видимой области в пикселях.
	ViewWidth int
	// WorldWidth — ширина уровня в пикселях.
	WorldWidth int

	// SmoothSpeed — на сколько пикселей за такт камера догоняет цель.
	SmoothSpeed int
	// DeadzoneHalfWidth — полуширина мёртвой зоны в пикселях: пока игрок
	// внутри неё, камера стоит на месте.
	DeadzoneHalfWidth int

	// JumpTiles — на сколько тайлов уезжает экран в оригинальном режиме.
	JumpTiles int
	// EdgeRight, EdgeLeft — на какой колонке экрана срабатывает прокрутка.
	EdgeRight int
	EdgeLeft  int
}

// DefaultConfig возвращает настройки по умолчанию для поля 320x160.
func DefaultConfig() Config {
	return Config{
		Mode:      Smooth,
		TileSize:  16,
		ViewWidth: 320, WorldWidth: 1600,
		SmoothSpeed: 4, DeadzoneHalfWidth: 48,
		JumpTiles: 15, EdgeRight: 18, EdgeLeft: 2,
	}
}

// Camera хранит положение видимой области.
type Camera struct {
	cfg Config
	// x — левый край кадра в пикселях.
	x int
	// pending — сколько тайлов осталось прокрутить в оригинальном режиме.
	// Знак задаёт направление.
	pending int
}

// New создаёт камеру.
func New(cfg Config) *Camera {
	if cfg.TileSize <= 0 {
		cfg.TileSize = 16
	}
	if cfg.JumpTiles <= 0 {
		cfg.JumpTiles = 15
	}
	if cfg.SmoothSpeed <= 0 {
		cfg.SmoothSpeed = 4
	}
	return &Camera{cfg: cfg}
}

// X возвращает левый край кадра в пикселях.
func (c *Camera) X() int { return c.x }

// TileX возвращает левый край кадра в тайлах.
func (c *Camera) TileX() int { return c.x / c.cfg.TileSize }

// SetMode переключает режим на лету, не сбивая положение.
func (c *Camera) SetMode(m Mode) {
	c.cfg.Mode = m
	c.pending = 0
	if m == Original {
		// В оригинальном режиме кадр всегда стоит на границе тайла.
		c.x = c.snapToTile(c.x)
	}
}

// Mode возвращает текущий режим.
func (c *Camera) Mode() Mode { return c.cfg.Mode }

// Follow подтягивает камеру к игроку. playerX — в пикселях.
func (c *Camera) Follow(playerX int) {
	if c.cfg.Mode == Original {
		c.followOriginal(playerX)
	} else {
		c.followSmooth(playerX)
	}
	c.clamp()
}

// Snap ставит камеру на игрока мгновенно — нужно при старте уровня.
func (c *Camera) Snap(playerX int) {
	if c.cfg.Mode == Original {
		c.x = 0
		c.pending = 0
		c.clamp()
		return
	}
	c.x = playerX - c.cfg.ViewWidth/2
	c.pending = 0
	c.clamp()
}

// followSmooth — камера ремейка: держит игрока в мёртвой зоне посередине.
func (c *Camera) followSmooth(playerX int) {
	rel := playerX - c.x
	center := c.cfg.ViewWidth / 2
	dead := c.cfg.DeadzoneHalfWidth

	target := c.x
	switch {
	case rel < center-dead:
		target = playerX - (center - dead)
	case rel > center+dead:
		target = playerX - (center + dead)
	}

	step := c.cfg.SmoothSpeed
	switch {
	case target > c.x:
		c.x += minInt(step, target-c.x)
	case target < c.x:
		c.x -= minInt(step, c.x-target)
	}
}

// followOriginal — поведение 1990 года.
//
// Дэйв доходит до восемнадцатой колонки экрана, и кадр уезжает на пятнадцать
// тайлов — по одному за такт. Получается не мгновенный скачок, а короткая
// быстрая прокрутка: полсекунды, и ты уже на новом «экране».
func (c *Camera) followOriginal(playerX int) {
	ts := c.cfg.TileSize
	playerTile := playerX / ts
	viewTile := c.x / ts

	if c.pending == 0 {
		switch {
		case playerTile-viewTile >= c.cfg.EdgeRight:
			c.pending = c.cfg.JumpTiles
		case playerTile-viewTile < c.cfg.EdgeLeft:
			c.pending = -c.cfg.JumpTiles
		}
	}

	maxTile := (c.cfg.WorldWidth - c.cfg.ViewWidth) / ts
	switch {
	case c.pending > 0:
		if viewTile >= maxTile {
			c.pending = 0
		} else {
			c.x += ts
			c.pending--
		}
	case c.pending < 0:
		if viewTile <= 0 {
			c.pending = 0
		} else {
			c.x -= ts
			c.pending++
		}
	}
}

// Scrolling сообщает, идёт ли сейчас прокрутка в оригинальном режиме.
func (c *Camera) Scrolling() bool { return c.pending != 0 }

func (c *Camera) clamp() {
	maxX := c.cfg.WorldWidth - c.cfg.ViewWidth
	if maxX < 0 {
		maxX = 0
	}
	if c.x < 0 {
		c.x = 0
	}
	if c.x > maxX {
		c.x = maxX
	}
}

func (c *Camera) snapToTile(x int) int {
	ts := c.cfg.TileSize
	return (x / ts) * ts
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
