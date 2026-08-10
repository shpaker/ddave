package game

import (
	"testing"

	"github.com/shpaker/dddave/internal/domain/geom"
	"github.com/shpaker/dddave/internal/domain/level"
)

// monsterWorld собирает уровень с одним монстром и заданным маршрутом.
func monsterWorld(t *testing.T, path []level.PathStep, mx, my int) *Session {
	t.Helper()
	lv := world(t, nil)
	lv.Path = path
	lv.Monsters = []level.MonsterSpawn{{
		Enabled:  true,
		Pos:      geom.Vec{X: float64(mx), Y: float64(my)},
		Calmness: 1000, // чтобы не стрелял и не мешал измерениям
	}}
	lv.Start = level.StartState{Pos: geom.Vec{X: 32, Y: 128}}

	s := NewSession(lv, defaultTiles(), DefaultPhysics())
	s.SetMonsterTiles([]int{89})
	s.ViewWidth = 320
	return s
}

func TestMonsterFollowsPath(t *testing.T) {
	// Маршрут: десять пикселей вправо.
	s := monsterWorld(t, []level.PathStep{{DX: 10, DY: 0}}, 200, 64)
	m := &s.Monsters[0]
	startX := m.X

	// За такт монстр проходит два пикселя.
	s.Step(Intent{})
	if got := m.X - startX; got != 2 {
		t.Errorf("за такт монстр прошёл %d пикселей, ожидали 2", got)
	}

	for i := 0; i < 4; i++ {
		s.Step(Intent{})
	}
	if got := m.X - startX; got != 10 {
		t.Errorf("за пять тактов прошёл %d, ожидали 10", got)
	}
}

// Маршрут закольцовывается: дойдя до маркера конца, монстр начинает сначала.
func TestMonsterPathLoops(t *testing.T) {
	path := []level.PathStep{
		{DX: 4, DY: 0},
		{DX: -4, DY: 0},
		{DX: level.PathEnd, DY: level.PathEnd},
	}
	s := monsterWorld(t, path, 200, 64)
	m := &s.Monsters[0]
	startX := m.X

	// Полный круг: вперёд четыре и назад четыре — восемь пикселей движения,
	// то есть четыре такта.
	for i := 0; i < 4; i++ {
		s.Step(Intent{})
	}
	if m.X != startX {
		t.Errorf("после круга монстр на %d, ожидали вернуться в %d", m.X, startX)
	}

	// И следующий круг должен пройти так же, а не упереться в конец пути.
	for i := 0; i < 4; i++ {
		s.Step(Intent{})
	}
	if m.X != startX {
		t.Errorf("на втором круге монстр на %d, ожидали %d", m.X, startX)
	}
}

func TestMonsterKillsDave(t *testing.T) {
	// Монстр стоит ровно на Дэйве.
	s := monsterWorld(t, nil, 32, 128)
	s.Step(Intent{})
	if s.Player.Alive() {
		t.Error("монстр вплотную, а Дэйв жив")
	}
}

func TestBulletKillsMonster(t *testing.T) {
	s := monsterWorld(t, nil, 100, 128)
	s.Player.HasGun = true
	s.Player.LastDir = DirRight

	s.Step(Intent{Fire: true})
	var killed bool
	for i := 0; i < 40; i++ {
		ev := s.Step(Intent{})
		if ev.MonsterKilled {
			killed = true
			break
		}
	}
	if !killed {
		t.Fatal("пуля не убила монстра")
	}
	if s.Monsters[0].Alive {
		t.Error("монстр числится живым после попадания")
	}
	if s.Bullet.Active {
		t.Error("попавшая пуля должна гаснуть")
	}
}

// Монстры стреляют только когда видны на экране: за кадром они молчат.
func TestOffscreenMonsterHoldsFire(t *testing.T) {
	s := monsterWorld(t, nil, 1200, 64)
	// Сбрасываем и «спокойствие», и уже взведённый таймер: monsterWorld
	// создаёт монстра нарочно молчаливым.
	s.Monsters[0].Calmness = 0
	s.Monsters[0].fireTimer = 0
	s.CameraX = 0
	s.ViewWidth = 320

	for i := 0; i < 20; i++ {
		s.Step(Intent{})
	}
	if s.MonsterBullet.Active {
		t.Error("монстр за пределами кадра не должен стрелять")
	}

	// А в кадре — стреляет.
	s.CameraX = 1100
	for i := 0; i < 10; i++ {
		s.Step(Intent{})
		if s.MonsterBullet.Active {
			return
		}
	}
	t.Error("видимый монстр так и не выстрелил")
}

// «Спокойствие» задаёт паузу между выстрелами: чем больше, тем реже пальба.
func TestCalmnessDelaysFire(t *testing.T) {
	s := monsterWorld(t, nil, 200, 64)
	s.Monsters[0].Calmness = 15
	s.Monsters[0].fireTimer = 15
	s.CameraX = 0

	for i := 0; i < 10; i++ {
		s.Step(Intent{})
	}
	if s.MonsterBullet.Active {
		t.Error("спокойный монстр выстрелил слишком рано")
	}
	for i := 0; i < 20; i++ {
		s.Step(Intent{})
		if s.MonsterBullet.Active {
			return
		}
	}
	t.Error("монстр так и не выстрелил после паузы")
}

func TestDisabledMonstersDoNotSpawn(t *testing.T) {
	lv := world(t, nil)
	lv.Monsters = []level.MonsterSpawn{
		{Enabled: false, Pos: geom.Vec{X: 100, Y: 100}},
		{Enabled: true, Pos: geom.Vec{X: 200, Y: 100}},
	}
	lv.Start = level.StartState{Pos: geom.Vec{X: 32, Y: 128}}
	s := NewSession(lv, defaultTiles(), DefaultPhysics())
	s.SetMonsterTiles([]int{89, 89})

	if len(s.Monsters) != 1 {
		t.Errorf("монстров %d, ожидали 1 (второй выключен)", len(s.Monsters))
	}
}
