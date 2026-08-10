package game

import "github.com/shpaker/dddave/internal/domain/level"

// Monster — живность, гуляющая по уровню.
//
// Монстры в «Дэйве» не гоняются за игроком и вообще его не замечают: они идут
// по маршруту, записанному прямо в файле уровня — 128 пар смещений «сдвинься
// на столько-то по горизонтали и вертикали». Приём дешёвый до неприличия, а
// работает отлично: игрок запоминает узор и учится его обходить. Настоящий
// поиск пути появится в играх id Software только с Doom.
type Monster struct {
	// X, Y — положение в игровых пикселях.
	X, Y int
	// Tile — базовый тайл; кадры анимации идут за ним подряд.
	Tile int
	// Alive — жив ли монстр.
	Alive bool
	// DeadTimer тикает, пока играется анимация гибели.
	DeadTimer int

	// pathIndex — какой шаг маршрута отрабатываем.
	pathIndex int
	// nextDX, nextDY — сколько пикселей осталось пройти по текущему шагу.
	nextDX, nextDY int

	// Calmness — «спокойствие»: чем больше, тем реже монстр стреляет.
	Calmness int
	// fireTimer считает такты до следующего выстрела.
	fireTimer int
}

// monsterStepsPerTick — сколько пикселей монстр проходит за такт.
//
// В оригинале движение выполняется дважды за кадр — в комментариях lmdave это
// честно названо хаком, подогнанным под скорость исходной игры.
const monsterStepsPerTick = 2

// spawnMonsters расставляет монстров по данным уровня.
func (s *Session) spawnMonsters(tiles []int) {
	s.Monsters = s.Monsters[:0]
	for i, spawn := range s.Level.Monsters {
		if !spawn.Enabled {
			continue
		}
		tile := 0
		if i < len(tiles) {
			tile = tiles[i]
		} else if len(tiles) > 0 {
			tile = tiles[0]
		}
		s.Monsters = append(s.Monsters, Monster{
			X:         int(spawn.Pos.X),
			Y:         int(spawn.Pos.Y),
			Tile:      tile,
			Alive:     true,
			Calmness:  spawn.Calmness,
			pathIndex: spawn.PathOffset,
			fireTimer: spawn.Calmness,
		})
	}
}

// moveMonsters проводит всех монстров по их маршрутам.
func (s *Session) moveMonsters() {
	for i := range s.Monsters {
		m := &s.Monsters[i]
		if !m.Alive {
			if m.DeadTimer > 0 {
				m.DeadTimer--
			}
			continue
		}
		for step := 0; step < monsterStepsPerTick; step++ {
			m.advance(s.Level)
		}
	}
}

// advance делает один пиксель пути.
func (m *Monster) advance(lv *level.Level) {
	if m.nextDX == 0 && m.nextDY == 0 {
		if len(lv.Path) == 0 {
			return
		}
		if m.pathIndex >= len(lv.Path) {
			m.pathIndex = 0
		}
		step := lv.Path[m.pathIndex]
		m.pathIndex++

		// Маркер конца маршрута — возвращаемся к его началу и ходим по кругу.
		if step.IsEnd() {
			m.pathIndex = 0
			if len(lv.Path) == 0 {
				return
			}
			step = lv.Path[0]
			m.pathIndex = 1
		}
		m.nextDX, m.nextDY = int(step.DX), int(step.DY)
	}

	switch {
	case m.nextDX < 0:
		m.X--
		m.nextDX++
	case m.nextDX > 0:
		m.X++
		m.nextDX--
	}
	switch {
	case m.nextDY < 0:
		m.Y--
		m.nextDY++
	case m.nextDY > 0:
		m.Y++
		m.nextDY--
	}
}

// Rect возвращает область монстра для проверки столкновений.
func (m *Monster) Rect() (x0, y0, x1, y1 int) {
	const w, h = 20, 16
	return m.X, m.Y, m.X + w, m.Y + h
}

// Kill убивает монстра и запускает анимацию гибели.
func (m *Monster) Kill(ticks int) {
	m.Alive = false
	m.DeadTimer = ticks
}

// fireMonsters даёт монстрам выстрелить, если ответный снаряд свободен.
//
// Стреляет первый попавшийся видимый монстр — в оригинале ровно так, и потому
// плотная группа монстров опаснее не количеством пуль, а тем, что стрелять
// начинает тот, кого не ждёшь.
func (s *Session) fireMonsters() {
	if s.MonsterBullet.Active {
		return
	}
	view := s.ViewWidth
	if view <= 0 {
		view = 320
	}

	for i := range s.Monsters {
		m := &s.Monsters[i]
		if !m.Alive {
			continue
		}
		// Стреляют только те, кого видно на экране.
		if m.X < s.CameraX || m.X > s.CameraX+view {
			continue
		}
		if m.fireTimer > 0 {
			m.fireTimer--
			continue
		}
		m.fireTimer = m.Calmness

		dir := DirRight
		x := m.X + 18
		if s.Player.X < m.X {
			dir = DirLeft
			x = m.X - 8
		}
		s.MonsterBullet.Fire(x, m.Y+8, dir)
		return
	}
}

// checkMonsterHits разбирает столкновения: пуля Дэйва в монстра, монстр в
// Дэйва и вражеская пуля в Дэйва.
func (s *Session) checkMonsterHits(ev *Events) {
	h := s.Physics.Hitbox
	daveX0 := s.Player.X + h.LeftUpperX
	daveY0 := s.Player.Y + h.TopLeftY
	daveX1 := s.Player.X + h.RightUpperX
	daveY1 := s.Player.Y + h.BottomLeftY

	for i := range s.Monsters {
		m := &s.Monsters[i]
		if !m.Alive {
			continue
		}
		mx0, my0, mx1, my1 := m.Rect()

		// Пуля Дэйва попала в монстра.
		if s.Bullet.Active &&
			s.Bullet.X >= mx0 && s.Bullet.X <= mx1 &&
			s.Bullet.Y >= my0 && s.Bullet.Y <= my1 {
			m.Kill(s.Physics.DeathTicks)
			s.Bullet.Stop()
			ev.MonsterKilled = true
			continue
		}

		// Монстр задел Дэйва.
		if daveX0 < mx1 && mx0 < daveX1 && daveY0 < my1 && my0 < daveY1 {
			s.Player.Kill(s.Physics.DeathTicks)
			ev.TouchedDeadly = true
		}
	}

	// Вражеская пуля попала в Дэйва.
	if s.MonsterBullet.Active &&
		s.MonsterBullet.X >= daveX0 && s.MonsterBullet.X <= daveX1 &&
		s.MonsterBullet.Y >= daveY0 && s.MonsterBullet.Y <= daveY1 {
		s.MonsterBullet.Stop()
		s.Player.Kill(s.Physics.DeathTicks)
		ev.TouchedDeadly = true
	}
}
