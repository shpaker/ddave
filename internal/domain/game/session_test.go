package game

import (
	"testing"

	"github.com/shpaker/dddave/internal/domain/geom"
	"github.com/shpaker/dddave/internal/domain/level"
	"github.com/shpaker/dddave/internal/domain/tiles"
)

// world собирает уровень для теста: пол по нижней строке и ничего больше.
func world(t *testing.T, fill func(set func(x, y int, id level.TileID))) *level.Level {
	t.Helper()
	grid := make([]level.TileID, level.Width*level.Height)
	set := func(x, y int, id level.TileID) {
		if x >= 0 && x < level.Width && y >= 0 && y < level.Height {
			grid[y*level.Width+x] = id
		}
	}
	// Пол — кирпич (тайл 17) по всей нижней строке.
	for x := 0; x < level.Width; x++ {
		set(x, 9, 17)
	}
	if fill != nil {
		fill(set)
	}
	lv, err := level.New(0, grid)
	if err != nil {
		t.Fatal(err)
	}
	return lv
}

// defaultTiles — таблица свойств тайлов для тестов.
func defaultTiles() *tiles.Table { return tiles.Default() }

// newSession ставит Дэйва в точку (x, y) на подготовленном уровне.
func newSession(t *testing.T, lv *level.Level, x, y int) *Session {
	t.Helper()
	lv.Start = level.StartState{Pos: geom.Vec{X: float64(x), Y: float64(y)}}
	return NewSession(lv, tiles.Default(), DefaultPhysics())
}

func TestDaveFallsAndLands(t *testing.T) {
	lv := world(t, nil)
	// Ставим Дэйва в воздухе, высоко над полом.
	s := newSession(t, lv, 32, 32)
	s.Player.OnGround = false

	for i := 0; i < 100; i++ {
		s.Step(Intent{})
	}

	// Пол начинается на 144, значит стоящий на нём Дэйв держит верх на 128.
	if s.Player.Y != 128 {
		t.Errorf("после падения Y = %d, ожидали 128 (ровно на полу)", s.Player.Y)
	}
	if !s.Player.OnGround {
		t.Error("приземлившийся Дэйв должен считаться стоящим на земле")
	}
}

func TestDaveWalks(t *testing.T) {
	s := newSession(t, world(t, nil), 32, 128)

	startX := s.Player.X
	for i := 0; i < 10; i++ {
		s.Step(Intent{Right: true})
	}
	if s.Player.X != startX+20 {
		t.Errorf("за 10 тактов вправо прошёл %d пикселей, ожидали 20",
			s.Player.X-startX)
	}
	if s.Player.LastDir != DirRight {
		t.Error("после ходьбы вправо Дэйв должен смотреть вправо")
	}

	for i := 0; i < 10; i++ {
		s.Step(Intent{Left: true})
	}
	if s.Player.X != startX {
		t.Errorf("вернулся в X = %d, ожидали %d", s.Player.X, startX)
	}
	if s.Player.LastDir != DirLeft {
		t.Error("после ходьбы влево Дэйв должен смотреть влево")
	}
}

func TestWallStopsDave(t *testing.T) {
	// Стена из кирпича в колонке 4, во всю высоту.
	lv := world(t, func(set func(x, y int, id level.TileID)) {
		for y := 0; y < 10; y++ {
			set(4, y, 17)
		}
	})
	s := newSession(t, lv, 32, 128)

	for i := 0; i < 60; i++ {
		s.Step(Intent{Right: true})
	}

	// Стена начинается на 64, правая точка хитбокса — x+11.
	//
	// Дэйв останавливается, «въехав» в стену на один пиксель, и это не баг:
	// оригинал проверяет свободу пути ДО шага, а шаг равен двум пикселям.
	// Спрайт заметно шире хитбокса (20 пикселей против девяти), поэтому
	// глазу этот пиксель не виден. Важно другое — сквозь стену он не проходит.
	const maxX = 64 - 11 + 2
	if s.Player.X > maxX {
		t.Errorf("Дэйв прошёл сквозь стену: X = %d, максимум %d", s.Player.X, maxX)
	}
	if s.Player.X < 40 {
		t.Errorf("Дэйв застрял слишком рано: X = %d", s.Player.X)
	}

	// И ещё сотня тактов не должна сдвинуть его дальше.
	stuck := s.Player.X
	for i := 0; i < 100; i++ {
		s.Step(Intent{Right: true})
	}
	if s.Player.X != stuck {
		t.Errorf("Дэйв продавил стену: было X = %d, стало %d", stuck, s.Player.X)
	}
}

func TestJumpRisesAndFalls(t *testing.T) {
	s := newSession(t, world(t, nil), 32, 128)
	groundY := s.Player.Y

	// Нажимаем прыжок ровно один такт и отпускаем.
	//
	// Держать клавишу нельзя: с зажатым прыжком Дэйв, приземлившись, тут же
	// подпрыгивает снова — так же, как в оригинале, — и мы измеряли бы
	// середину второго прыжка вместо итога первого.
	s.Step(Intent{Jump: true})

	highest := groundY
	for i := 0; i < 60; i++ {
		s.Step(Intent{})
		if s.Player.Y < highest {
			highest = s.Player.Y
		}
	}

	if highest >= groundY {
		t.Fatalf("Дэйв не подпрыгнул: высшая точка %d, земля %d", highest, groundY)
	}
	// Оригинальный прыжок поднимает примерно на два тайла.
	rise := groundY - highest
	if rise < 24 || rise > 40 {
		t.Errorf("прыжок поднял на %d пикселей — ожидали примерно 32", rise)
	}
	if s.Player.Y != groundY {
		t.Errorf("после прыжка Дэйв на Y = %d, а должен вернуться на %d",
			s.Player.Y, groundY)
	}
}

func TestCeilingBlocksJump(t *testing.T) {
	// Низкий потолок прямо над головой.
	lv := world(t, func(set func(x, y int, id level.TileID)) {
		for x := 0; x < level.Width; x++ {
			set(x, 7, 17)
		}
	})
	s := newSession(t, lv, 32, 128)

	for i := 0; i < 40; i++ {
		s.Step(Intent{Jump: true})
	}
	// Потолок занимает 112..128, значит выше 128 Дэйв подняться не может.
	if s.Player.Y < 128 {
		t.Errorf("Дэйв пробил потолок: Y = %d", s.Player.Y)
	}
}

func TestFallThroughFloorWrapsToTop(t *testing.T) {
	// Уровень без пола: Дэйву некуда приземлиться.
	grid := make([]level.TileID, level.Width*level.Height)
	lv, err := level.New(0, grid)
	if err != nil {
		t.Fatal(err)
	}
	s := newSession(t, lv, 32, 100)
	s.Player.OnGround = false

	for i := 0; i < 200; i++ {
		s.Step(Intent{})
		if s.Player.Y < 0 {
			// Провалился вниз и вынырнул сверху — так и задумано.
			return
		}
	}
	t.Error("провалившийся сквозь пол Дэйв должен появляться сверху")
}

func TestDeadDaveIgnoresInput(t *testing.T) {
	s := newSession(t, world(t, nil), 32, 128)
	s.Player.Kill(30)
	startX := s.Player.X

	for i := 0; i < 10; i++ {
		s.Step(Intent{Right: true, Jump: true})
	}
	if s.Player.X != startX {
		t.Error("мёртвый Дэйв не должен слушаться клавиш")
	}
	if s.Player.DeadTimer != 20 {
		t.Errorf("таймер гибели = %d, ожидали 20", s.Player.DeadTimer)
	}
}

func TestSenseFindsDoorAndDeadly(t *testing.T) {
	lv := world(t, func(set func(x, y int, id level.TileID)) {
		set(2, 8, 2) // дверь ровно там, где стоит Дэйв
		set(3, 8, 6) // огонь рядом
	})
	s := newSession(t, lv, 32, 128)

	ev := s.Step(Intent{})
	if !ev.AtDoor {
		t.Error("Дэйв стоит в двери, но событие не сработало")
	}

	// Сдвинем Дэйва к огню.
	s.Player.X = 48
	ev = s.Step(Intent{})
	if !ev.TouchedDeadly {
		t.Error("Дэйв стоит в огне, но событие не сработало")
	}
}
