package game

import (
	"testing"

	"github.com/shpaker/dddave/internal/domain/level"
)

// Главный тест этапа про коллизии.
//
// Спрайт Дэйва шире тайла: 20 пикселей в VGA, 23 в CGA и 24 в EGA против
// шестнадцати. Если бы физика считалась по картинке, он не пролез бы ни в один
// вертикальный проход шириной в одну клетку — а таких на уровнях полно.
// Хитбокс шириной девять пикселей решает задачу, и этот тест сторожит, чтобы
// его случайно не «поправили» до размеров спрайта.
func TestDaveFitsThroughOneTileGap(t *testing.T) {
	// Стены слева и справа, между ними ровно одна свободная колонка (5).
	lv := world(t, func(set func(x, y int, id level.TileID)) {
		for y := 0; y < 9; y++ {
			set(4, y, 17)
			set(6, y, 17)
		}
	})

	// Ставим Дэйва точно в проход и роняем.
	s := newSession(t, lv, 5*level.TileSize-3, 0)
	s.Player.OnGround = false

	for i := 0; i < 200; i++ {
		s.Step(Intent{})
	}

	if s.Player.Y != 128 {
		t.Fatalf("Дэйв не проехал сквозь проход: Y = %d, ожидали 128", s.Player.Y)
	}
}

// А вот в стену шириной в клетку он пройти не должен.
func TestDaveDoesNotFitThroughSolidColumn(t *testing.T) {
	lv := world(t, func(set func(x, y int, id level.TileID)) {
		for y := 0; y < 10; y++ {
			set(5, y, 17)
		}
	})
	s := newSession(t, lv, 32, 128)

	for i := 0; i < 200; i++ {
		s.Step(Intent{Right: true})
	}
	// Стена начинается на 80, правая точка хитбокса — x+11.
	if s.Player.X+11 > 80+2 {
		t.Errorf("Дэйв продавил сплошную стену: X = %d", s.Player.X)
	}
}

// Хитбокс должен быть уже спрайта — иначе Дэйв будет цепляться плечами.
func TestHitboxIsNarrowerThanSprite(t *testing.T) {
	h := DefaultPhysics().Hitbox
	width := h.RightUpperX - h.LeftUpperX + 1

	const narrowestSprite = 20 // самый узкий из трёх видеорежимов, VGA
	if width >= narrowestSprite {
		t.Errorf("хитбокс шириной %d не уже спрайта (%d) — Дэйв застрянет в проходах",
			width, narrowestSprite)
	}
	if width > level.TileSize {
		t.Errorf("хитбокс шириной %d шире тайла (%d) — вертикальные проходы станут непроходимы",
			width, level.TileSize)
	}
	if width < 4 {
		t.Errorf("хитбокс шириной %d слишком узкий — Дэйв будет проходить сквозь стены", width)
	}
}

// Физика обязана зависеть только от хитбокса, а не от того, какой
// видеорежим сейчас включён. Проверяем буквально: два прогона с одинаковым
// хитбоксом дают одинаковый результат независимо ни от чего внешнего.
func TestPhysicsIsDeterministic(t *testing.T) {
	run := func() (int, int) {
		s := newSession(t, world(t, nil), 32, 128)
		for i := 0; i < 50; i++ {
			s.Step(Intent{Right: true, Jump: i == 5})
		}
		return s.Player.X, s.Player.Y
	}
	x1, y1 := run()
	x2, y2 := run()
	if x1 != x2 || y1 != y2 {
		t.Errorf("два одинаковых прогона разошлись: (%d,%d) и (%d,%d)", x1, y1, x2, y2)
	}
}

// Изменение хитбокса обязано менять физику — иначе конфиг ни на что не влияет.
func TestHitboxFromConfigActuallyMatters(t *testing.T) {
	lv := world(t, func(set func(x, y int, id level.TileID)) {
		for y := 0; y < 10; y++ {
			set(4, y, 17)
		}
	})

	walkInto := func(ph Physics) int {
		lvCopy, _ := level.New(0, lv.Tiles())
		lvCopy.Start = lv.Start
		s := NewSession(lvCopy, defaultTiles(), ph)
		for i := 0; i < 60; i++ {
			s.Step(Intent{Right: true})
		}
		return s.Player.X
	}

	narrow := DefaultPhysics()
	wide := DefaultPhysics()
	wide.Hitbox.RightUpperX = 15
	wide.Hitbox.RightLowerX = 15

	if walkInto(wide) >= walkInto(narrow) {
		t.Error("широкий хитбокс должен останавливать Дэйва раньше узкого")
	}
}
