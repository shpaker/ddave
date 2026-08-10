package game

import (
	"testing"

	"github.com/shpaker/dddave/internal/domain/level"
	"github.com/shpaker/dddave/internal/domain/tiles"
)

// Лазание — механика, без которой половина уровней непроходима.
func TestClimbUpTree(t *testing.T) {
	// Колонка деревьев (тайл 33) от потолка до пола в клетке 2.
	lv := world(t, func(set func(x, y int, id level.TileID)) {
		for y := 2; y < 9; y++ {
			set(2, y, 33)
		}
	})
	s := newSession(t, lv, 32, 128)

	startY := s.Player.Y
	for i := 0; i < 30; i++ {
		s.Step(Intent{Jump: true})
	}

	if s.Player.Y >= startY {
		t.Fatalf("Дэйв не полез вверх: было Y=%d, стало %d", startY, s.Player.Y)
	}
	if !s.Player.Climbing {
		t.Error("Дэйв должен считаться лезущим")
	}
	// Лазание — не прыжок: таймер прыжка не запускается.
	if s.Player.Jumping {
		t.Error("возле дерева кнопка прыжка должна лезть, а не прыгать")
	}
}

func TestClimbDown(t *testing.T) {
	lv := world(t, func(set func(x, y int, id level.TileID)) {
		for y := 2; y < 9; y++ {
			set(2, y, 33)
		}
	})
	s := newSession(t, lv, 32, 48)

	startY := s.Player.Y
	for i := 0; i < 20; i++ {
		s.Step(Intent{Down: true})
	}
	if s.Player.Y <= startY {
		t.Errorf("Дэйв не слез вниз: было Y=%d, стало %d", startY, s.Player.Y)
	}
}

// Сойдя с дерева, Дэйв обязан падать: иначе он завис бы в воздухе.
func TestLeavingTreeDropsDave(t *testing.T) {
	lv := world(t, func(set func(x, y int, id level.TileID)) {
		for y := 2; y < 9; y++ {
			set(2, y, 33)
		}
	})
	s := newSession(t, lv, 32, 128)

	// Залезли повыше.
	for i := 0; i < 30; i++ {
		s.Step(Intent{Jump: true})
	}
	climbedY := s.Player.Y

	// Уходим вправо, прочь от дерева, и отпускаем всё.
	for i := 0; i < 40; i++ {
		s.Step(Intent{Right: true})
	}
	for i := 0; i < 60; i++ {
		s.Step(Intent{})
	}

	if s.Player.Climbing {
		t.Error("вне дерева Дэйв не должен считаться лезущим")
	}
	if s.Player.Y <= climbedY {
		t.Errorf("сойдя с дерева, Дэйв должен упасть: было Y=%d, стало %d",
			climbedY, s.Player.Y)
	}
}

func TestPickupDiamondScores(t *testing.T) {
	lv := world(t, func(set func(x, y int, id level.TileID)) {
		set(2, 8, 47) // синий алмаз, 100 очков
	})
	s := newSession(t, lv, 32, 128)

	ev := s.Step(Intent{})
	if ev.Picked == nil {
		t.Fatal("алмаз не подобрался")
	}
	if s.Score != 100 {
		t.Errorf("очков %d, ожидали 100", s.Score)
	}
	// Подобранное исчезает с карты.
	if got := s.Level.Tile(2, 8); got != 0 {
		t.Errorf("на месте алмаза остался тайл %d", got)
	}
	// И второй раз те же очки не начисляются.
	s.Step(Intent{})
	if s.Score != 100 {
		t.Errorf("после второго такта очков %d — алмаз посчитался дважды", s.Score)
	}
}

func TestPickupEquipment(t *testing.T) {
	tests := []struct {
		name  string
		tile  level.TileID
		check func(*Session) bool
	}{
		{"трофей", 10, func(s *Session) bool { return s.Player.HasTrophy }},
		{"пистолет", 20, func(s *Session) bool { return s.Player.HasGun }},
		{"джетпак", 4, func(s *Session) bool { return s.Player.JetpackFuel > 0 }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			lv := world(t, func(set func(x, y int, id level.TileID)) {
				set(2, 8, tc.tile)
			})
			s := newSession(t, lv, 32, 128)
			s.Step(Intent{})
			if !tc.check(s) {
				t.Errorf("%s не подобрался", tc.name)
			}
		})
	}
}

// Трофей даёт 1000 очков — сверено с таблицей внутри самого DAVE.EXE.
func TestTrophyScore(t *testing.T) {
	lv := world(t, func(set func(x, y int, id level.TileID)) {
		set(2, 8, 10)
	})
	s := newSession(t, lv, 32, 128)
	s.Step(Intent{})
	if s.Score != 1000 {
		t.Errorf("трофей дал %d очков, ожидали 1000", s.Score)
	}
}

// Снаряжение переживает гибель: Дэйв теряет жизнь, а не собранное.
func TestEquipmentSurvivesDeath(t *testing.T) {
	lv := world(t, func(set func(x, y int, id level.TileID)) {
		set(2, 8, 10) // трофей под ногами
	})
	s := newSession(t, lv, 32, 128)
	s.Step(Intent{})
	if !s.Player.HasTrophy {
		t.Fatal("трофей не подобрался")
	}

	s.Player.Kill(2)
	for i := 0; i < 5; i++ {
		s.Step(Intent{})
	}
	if !s.Player.HasTrophy {
		t.Error("после гибели трофей пропал, а не должен был")
	}
	if s.Score != 1000 {
		t.Errorf("после гибели очков %d, ожидали 1000", s.Score)
	}
}

// Декорации — тайлы, которых нет ни в одном списке, — проходимы насквозь.
func TestDecorationIsWalkThrough(t *testing.T) {
	tab := tiles.Default()
	const decor = 40 // не твёрдый, не смертельный, не лазательный, не предмет
	if tab.IsSolid(decor) || tab.IsDeadly(decor) || tab.IsClimbable(decor) {
		t.Skip("тайл 40 оказался не декорацией — тест надо поправить")
	}

	lv := world(t, func(set func(x, y int, id level.TileID)) {
		for y := 0; y < 9; y++ {
			set(5, y, decor)
		}
	})
	s := newSession(t, lv, 32, 128)

	for i := 0; i < 60; i++ {
		s.Step(Intent{Right: true})
	}
	if s.Player.X < 5*level.TileSize {
		t.Errorf("Дэйв застрял в декорации: X = %d", s.Player.X)
	}
}

// Стоя на краю платформы, Дэйв обязан считаться стоящим на земле — и прыгать.
//
// Раньше «на земле» требовало обеих нижних точек на твёрдом, а падение
// проверялось по одной. Из-за этой несогласованности на правом краю блока
// Дэйв повисал: не падал и не прыгал.
func TestJumpsFromPlatformEdge(t *testing.T) {
	// Платформа из одной клетки в колонке 5; вокруг пустота.
	lv := world(t, func(set func(x, y int, id level.TileID)) {
		set(5, 9, 17)
	})

	// Ставим Дэйва так, чтобы правая нога висела над пропастью.
	s := newSession(t, lv, 5*level.TileSize+6, 128)
	s.Step(Intent{})

	if !s.Player.OnGround {
		t.Fatalf("на краю платформы Дэйв не считается стоящим на земле (X=%d)", s.Player.X)
	}

	startY := s.Player.Y
	s.Step(Intent{Jump: true})
	if !s.Player.Jumping {
		t.Fatal("с края платформы Дэйв не смог прыгнуть")
	}
	for i := 0; i < 10; i++ {
		s.Step(Intent{})
	}
	if s.Player.Y >= startY {
		t.Errorf("прыжок с края не поднял Дэйва: было Y=%d, стало %d", startY, s.Player.Y)
	}
}

// И зеркальный случай: висит левая нога.
func TestStandsOnLeftEdge(t *testing.T) {
	lv := world(t, func(set func(x, y int, id level.TileID)) {
		set(5, 9, 17)
	})
	s := newSession(t, lv, 5*level.TileSize-6, 128)
	s.Step(Intent{})
	if !s.Player.OnGround {
		t.Errorf("на левом краю платформы Дэйв не стоит на земле (X=%d)", s.Player.X)
	}
}
