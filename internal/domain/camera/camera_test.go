package camera

import "testing"

func TestSmoothKeepsPlayerInDeadzone(t *testing.T) {
	c := New(DefaultConfig())
	c.Snap(800)

	// Игрок медленно идёт вправо; камера обязана его не потерять.
	for x := 800; x < 1200; x += 2 {
		c.Follow(x)
		rel := x - c.X()
		if rel < 0 || rel > 320 {
			t.Fatalf("игрок ушёл из кадра: X=%d, камера=%d, rel=%d", x, c.X(), rel)
		}
	}
}

func TestSmoothDoesNotMoveInsideDeadzone(t *testing.T) {
	cfg := DefaultConfig()
	c := New(cfg)
	c.Snap(800)
	before := c.X()

	// Дёргаемся внутри мёртвой зоны — камера должна стоять.
	for _, dx := range []int{2, -2, 4, -4, 10, -10} {
		c.Follow(800 + dx)
	}
	if c.X() != before {
		t.Errorf("камера дёрнулась внутри мёртвой зоны: было %d, стало %d", before, c.X())
	}
}

func TestSmoothClampsAtEdges(t *testing.T) {
	c := New(DefaultConfig())

	c.Snap(0)
	for i := 0; i < 100; i++ {
		c.Follow(0)
	}
	if c.X() != 0 {
		t.Errorf("на левом краю камера = %d, ожидали 0", c.X())
	}

	c.Snap(1599)
	for i := 0; i < 200; i++ {
		c.Follow(1599)
	}
	if c.X() != 1600-320 {
		t.Errorf("на правом краю камера = %d, ожидали %d", c.X(), 1600-320)
	}
}

// Оригинальный режим: прокрутка запускается на восемнадцатой колонке и
// уезжает ровно на 15 тайлов, по одному за такт.
func TestOriginalScrollsFifteenTiles(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Mode = Original
	c := New(cfg)
	c.Snap(32)

	if c.TileX() != 0 {
		t.Fatalf("старт: камера на тайле %d, ожидали 0", c.TileX())
	}

	// Ставим игрока на 18-ю колонку — прокрутка должна начаться.
	playerX := 18 * 16
	c.Follow(playerX)
	if !c.Scrolling() {
		t.Fatal("прокрутка не началась на восемнадцатой колонке")
	}

	// Один такт — ровно один тайл.
	if c.TileX() != 1 {
		t.Errorf("за такт камера уехала на %d тайлов, ожидали 1", c.TileX())
	}

	// Докручиваем остальное.
	for i := 0; i < 20 && c.Scrolling(); i++ {
		c.Follow(playerX)
	}
	if c.TileX() != 15 {
		t.Errorf("после прокрутки камера на тайле %d, ожидали 15", c.TileX())
	}
	if c.Scrolling() {
		t.Error("прокрутка должна была закончиться")
	}
}

func TestOriginalScrollsBack(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Mode = Original
	c := New(cfg)
	c.Snap(0)

	// Уезжаем вправо.
	for i := 0; i < 30; i++ {
		c.Follow(18 * 16)
	}
	start := c.TileX()
	if start == 0 {
		t.Fatal("камера так и не уехала вправо")
	}

	// Игрок возвращается к левому краю кадра — экран едет назад.
	playerX := (start + 1) * 16
	for i := 0; i < 30; i++ {
		c.Follow(playerX)
	}
	if c.TileX() >= start {
		t.Errorf("камера не поехала назад: было %d, стало %d", start, c.TileX())
	}
}

func TestOriginalStopsAtWorldEdge(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Mode = Original
	c := New(cfg)
	c.Snap(0)

	// Гоним игрока вправо до упора.
	for x := 0; x < 1600; x += 16 {
		for i := 0; i < 20; i++ {
			c.Follow(x)
		}
	}
	maxTile := (1600 - 320) / 16
	if c.TileX() > maxTile {
		t.Errorf("камера уехала за край мира: тайл %d, максимум %d", c.TileX(), maxTile)
	}
}

// В оригинальном режиме кадр всегда стоит на границе тайла: полупиксельных
// сдвигов в 1990-м не было и быть не могло.
func TestOriginalAlignsToTiles(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Mode = Original
	c := New(cfg)
	c.Snap(0)

	for i := 0; i < 50; i++ {
		c.Follow(18 * 16)
		if c.X()%16 != 0 {
			t.Fatalf("камера встала не по сетке: X = %d", c.X())
		}
	}
}

func TestSwitchModeKeepsPositionSane(t *testing.T) {
	c := New(DefaultConfig())
	c.Snap(800)
	before := c.X()

	c.SetMode(Original)
	if c.Mode() != Original {
		t.Error("режим не переключился")
	}
	if c.X()%16 != 0 {
		t.Errorf("после переключения камера не по сетке: %d", c.X())
	}
	if diff := before - c.X(); diff < 0 || diff >= 16 {
		t.Errorf("камера прыгнула при переключении: было %d, стало %d", before, c.X())
	}

	c.SetMode(Smooth)
	if c.Mode() != Smooth {
		t.Error("режим не вернулся")
	}
}
