package game

import (
	"github.com/shpaker/dddave/internal/domain/level"
	"github.com/shpaker/dddave/internal/domain/tiles"
)

// Session — одна партия: текущий уровень, Дэйв и всё, что с ними происходит.
type Session struct {
	Level   *level.Level
	Player  Player
	Tiles   *tiles.Table
	Physics Physics

	// Tick — сколько тактов прошло с начала уровня. Крутит анимации.
	Tick int
	// Score — набранные очки.
	Score int

	// Contact — что Дэйв нащупал в этом такте. Пригодится дебаг-оверлею.
	Contact Contact

	// Bullet — пуля Дэйва. На экране она всегда одна.
	Bullet Bullet
	// MonsterBullet — ответный снаряд монстров, тоже единственный.
	MonsterBullet Bullet

	// CameraX и ViewWidth нужны пулям: за краем кадра они гаснут.
	CameraX   int
	ViewWidth int

	// Monsters — живность этого уровня.
	Monsters []Monster
	// MonsterTiles — какими тайлами рисуются монстры этого уровня.
	MonsterTiles []int
}

// NewSession начинает партию на заданном уровне.
func NewSession(lv *level.Level, tab *tiles.Table, ph Physics) *Session {
	s := &Session{Level: lv, Tiles: tab, Physics: ph}
	s.SpawnPlayer()
	s.spawnMonsters(nil)
	return s
}

// SetMonsterTiles задаёт, какими тайлами рисовать монстров этого уровня,
// и расставляет их заново.
func (s *Session) SetMonsterTiles(tiles []int) {
	s.MonsterTiles = tiles
	s.spawnMonsters(tiles)
}

// SpawnPlayer ставит Дэйва в стартовую точку уровня.
func (s *Session) SpawnPlayer() {
	start := s.Level.Start
	// Снаряжение и трофей при гибели сохраняются: в оригинале Дэйв теряет
	// только жизнь, а не собранное.
	keep := s.Player
	s.Player = Player{
		X:           int(start.Pos.X),
		Y:           int(start.Pos.Y),
		LastDir:     DirRight,
		OnGround:    !start.Falling,
		HasGun:      keep.HasGun,
		HasTrophy:   keep.HasTrophy,
		JetpackFuel: keep.JetpackFuel,
	}
}

// Events — что случилось за такт. Нужны верхним слоям: показать очки,
// проиграть звук, сменить уровень.
type Events struct {
	// Moved — Дэйв сдвинулся с места.
	Moved bool
	// Jumped — начался прыжок.
	Jumped bool
	// AtDoor — Дэйв стоит в двери.
	AtDoor bool
	// TouchedDeadly — коснулся смертельного тайла.
	TouchedDeadly bool
	// Respawned — Дэйв только что вернулся на старт уровня.
	Respawned bool
	// Picked — что подобрал в этом такте, если подобрал.
	Picked *tiles.Pickup
	// LevelComplete — Дэйв вошёл в дверь с трофеем: уровень пройден.
	LevelComplete bool
	// Fired — Дэйв выстрелил в этом такте.
	Fired bool
	// MonsterKilled — Дэйв подстрелил монстра.
	MonsterKilled bool

	// WarpTriggered — Дэйв провалился в секретную зону.
	WarpTriggered bool
	// WarpTarget — в какой уровень она ведёт (0-based).
	WarpTarget int
	// WarpX, WarpY — где Дэйв там появится.
	WarpX, WarpY int
	// WarpScrollX — с какой колонки показывать целевой уровень.
	WarpScrollX int
}

// takePickup применяет эффект подобранного предмета.
func (s *Session) takePickup(p tiles.Pickup) {
	switch p.Kind {
	case tiles.KindTrophy:
		// Трофей — ключ от двери: без него выход не откроется.
		s.Player.HasTrophy = true
	case tiles.KindGun:
		s.Player.HasGun = true
	case tiles.KindJetpack:
		s.Player.JetpackFuel = s.Physics.JetpackFuel
	}
	s.Score += p.Score
}

// Step обсчитывает один такт мира.
//
// Порядок действий повторяет оригинал: сначала ощупываем мир, затем решаем,
// какие из намерений игрока вообще выполнимы, потом двигаем Дэйва и только в
// самом конце роняем его вниз. Порядок тут не косметика: если применить
// гравитацию до движения, Дэйв начнёт проваливаться сквозь пол на краях
// платформ.
func (s *Session) Step(in Intent) Events {
	var ev Events
	s.Tick++

	h := s.Physics.Hitbox

	// Провалился сквозь пол.
	//
	// Если у уровня есть секретная зона, дыра в полу — это вход в неё:
	// Дэйв попадает не на тот свет, а в спрятанную комнату с жирными
	// сокровищами. Если секретки нет, срабатывает обычная механика
	// оригинала — он появляется сверху экрана.
	if s.Player.Y > level.PixelHeight() {
		if s.Level.Warp.Target >= 0 {
			ev.WarpTriggered = true
			ev.WarpTarget = s.Level.Warp.Target
			ev.WarpX = int(s.Level.Warp.Pos.X)
			ev.WarpY = int(s.Level.Warp.Pos.Y)
			ev.WarpScrollX = s.Level.Warp.ScrollX
			return ev
		}
		s.Player.Y = -level.TileSize
	}

	contact, found := Sense(&s.Player, s.Level, s.Tiles, h)
	s.Contact = contact

	// Есть ли под руками дерево или звезда. Если Дэйв сошёл с них — лазание
	// прекращается само, и он падает.
	s.Player.CanClimb = CanClimbHere(&s.Player, s.Level, s.Tiles, h)
	if !s.Player.CanClimb {
		s.Player.Climbing = false
	}

	// Стоит ли Дэйв на твёрдом.
	//
	// Опорой считается любая из двух нижних точек, а не обе сразу. Это важно:
	// падение проверяется по одной точке, и если «на земле» требовать обе,
	// на самом краю платформы Дэйв повисает — не падает, потому что левая
	// точка ещё на блоке, но и не прыгает, потому что правая уже в воздухе.
	// Ровно на этом он и залипал.
	s.Player.OnGround = (!contact.BottomRight || !contact.BottomLeft) || s.Player.Climbing

	ev.AtDoor = found.Door
	ev.TouchedDeadly = found.Deadly

	// Дверь открывается только с трофеем. Без него Дэйв может стоять в ней
	// сколько угодно — в оригинале внизу экрана просто мигает подсказка.
	if found.Door && s.Player.HasTrophy && s.Player.Alive() {
		ev.LevelComplete = true
	}

	// Подбор сокровищ и снаряжения.
	if found.HasPickup && s.Player.Alive() {
		if p, ok := s.Tiles.PickupAt(int(s.Level.Tile(found.PickupX, found.PickupY))); ok {
			s.takePickup(p)
			// Подобранное исчезает с карты — поэтому уровни и хранятся
			// копиями: переигранный уровень должен быть снова полным.
			s.Level.SetTile(found.PickupX, found.PickupY, 0)
			ev.Picked = &p
		}
	}

	// Огонь, вода и прочая живописная дрянь убивают при касании.
	if found.Deadly {
		s.Player.Kill(s.Physics.DeathTicks)
	}

	// Пока играется анимация гибели, управление отключено.
	if !s.Player.Alive() {
		s.Player.DeadTimer--
		if s.Player.DeadTimer == 0 {
			// Полноценные жизни и экран «game over» появятся отдельным
			// этапом; пока просто ставим Дэйва обратно на старт уровня.
			s.SpawnPlayer()
			ev.Respawned = true
		}
		return ev
	}

	moved := s.applyIntent(in, contact)
	ev.Moved = moved.moved
	ev.Jumped = moved.jumped
	ev.Fired = moved.fired

	s.applyGravity()
	s.moveMonsters()
	s.fireMonsters()
	s.updateBullets()
	s.checkMonsterHits(&ev)
	s.tickTimers()

	return ev
}

// updateBullets двигает снаряды.
func (s *Session) updateBullets() {
	view := s.ViewWidth
	if view <= 0 {
		view = 320
	}
	s.Bullet.Update(s, s.Physics.BulletSpeed, s.CameraX, view)
	s.MonsterBullet.Update(s, s.Physics.MonsterBulletSpeed, s.CameraX, view)
}

// intentResult — что из намерений удалось исполнить.
type intentResult struct {
	moved  bool
	jumped bool
	fired  bool
}

// applyIntent проверяет намерения игрока на выполнимость и двигает Дэйва.
func (s *Session) applyIntent(in Intent, c Contact) intentResult {
	var res intentResult
	p := &s.Player
	ph := s.Physics

	// Ходьба вправо и влево.
	//
	// Свобода пути проверяется по КОНЕЧНОЙ точке шага, а не по текущей. Если
	// проверять до шага (как делал оригинал), Дэйв каждый раз въезжает в стену
	// на пару пикселей: шаг равен двум, а проверка разрешает его целиком.
	// Спрайт шире хитбокса, и этот въезд видно — Дэйв будто утоплен в кладку.
	if in.Right && s.freeSideways(p.X+ph.WalkSpeed, p.Y, DirRight) {
		p.X += ph.WalkSpeed
		p.LastDir = DirRight
		p.AnimTick++
		res.moved = true
	}
	if in.Left && s.freeSideways(p.X-ph.WalkSpeed, p.Y, DirLeft) {
		p.X -= ph.WalkSpeed
		p.LastDir = DirLeft
		p.AnimTick++
		res.moved = true
	}

	// Лазание по деревьям и звёздам.
	//
	// Механика устроена хитро и просто одновременно: Дэйв не «цепляется» за
	// дерево, а перестаёт подчиняться гравитации, пока стоит в клетке с
	// лазательным тайлом. Поэтому кнопка прыжка возле дерева работает как
	// «лезть вверх», а не как прыжок.
	if p.CanClimb {
		if in.Jump || in.Up {
			if c.CanGoUp() {
				p.Y -= ph.ClimbSpeed
				p.AnimTick++
			}
			p.Climbing = true
			res.moved = true
		}
		if in.Down && c.CanGoDown() {
			p.Y += ph.ClimbSpeed
			p.AnimTick++
			p.Climbing = true
			res.moved = true
		}
	}

	// Джетпак: включается и выключается одной кнопкой, с паузой — иначе за
	// одно нажатие он успевал бы щёлкнуть несколько раз.
	if in.Jetpack && p.JetpackFuel > 0 && p.jetpackDelay == 0 {
		p.Jetpack = !p.Jetpack
		p.jetpackDelay = ph.JetpackDelay
		if p.Jetpack {
			// Ранец отменяет начатый прыжок.
			p.Jumping = false
			p.JumpTimer = 0
		}
	}

	// Полёт на ранце: вверх по кнопке прыжка, вниз по стрелке.
	if p.Jetpack {
		if (in.Jump || in.Up) && c.CanGoUp() {
			p.Y -= ph.JetpackSpeed
			res.moved = true
		}
		if in.Down && c.CanGoDown() {
			p.Y += ph.JetpackSpeed
			res.moved = true
		}
	}

	// Выстрел: пуля вылетает из-под руки и летит туда, куда Дэйв смотрит.
	if in.Fire && p.HasGun && !s.Bullet.Active {
		dir := p.LastDir
		if dir == DirNone {
			dir = DirRight
		}
		x := p.X + 18
		if dir == DirLeft {
			x = p.X - 8
		}
		s.Bullet.Fire(x, p.Y+8, dir)
		res.fired = true
	}

	// Начало прыжка: только с земли, не на дереве, не на ранце и только если
	// над головой свободно.
	if in.Jump && p.OnGround && !p.Jumping && !p.Jetpack && !p.CanClimb && c.CanGoUp() {
		p.Jumping = true
		p.JumpTimer = ph.JumpTicks
		// Взгляд «в прыжке» — отдельный кадр, поэтому направление сбрасываем.
		p.LastDir = DirNone
		res.jumped = true
	}

	// Продолжение прыжка.
	if p.Jumping {
		if c.CanGoUp() {
			switch {
			case p.JumpTimer > ph.JumpFastAbove:
				p.Y -= ph.WalkSpeed
			case p.JumpTimer >= ph.JumpSlowFrom && p.JumpTimer <= ph.JumpSlowTo:
				// Замедление у верхней точки: то самое ощущение зависания.
				p.Y--
			}
		}
		p.JumpTimer--
		if p.JumpTimer <= 0 {
			p.Jumping = false
			p.JumpTimer = 0
		}
	}

	return res
}

// freeSideways сообщает, свободно ли для Дэйва в точке (x, y) с той стороны,
// куда он собрался шагнуть.
func (s *Session) freeSideways(x, y int, dir Direction) bool {
	h := s.Physics.Hitbox
	ux, uy := h.RightUpperX, h.RightUpperY
	lx, ly := h.RightLowerX, h.RightLowerY
	if dir == DirLeft {
		ux, uy = h.LeftUpperX, h.LeftUpperY
		lx, ly = h.LeftLowerX, h.LeftLowerY
	}
	return probe(s.Level, s.Tiles, x+ux, y+uy).Clear &&
		probe(s.Level, s.Tiles, x+lx, y+ly).Clear
}

// applyGravity роняет Дэйва вниз, если его ничто не держит.
func (s *Session) applyGravity() {
	p := &s.Player
	ph := s.Physics

	if p.Jumping || p.OnGround || p.Jetpack || p.Climbing {
		return
	}

	if !HasFooting(p, s.Level, s.Tiles, ph.Hitbox) {
		p.Y += ph.FallSpeed
		return
	}

	// Приземлился: подравниваем по сетке тайлов, чтобы Дэйв не застревал
	// в полу на пиксель-другой. В оригинале ровно тот же приём.
	if off := p.Y % level.TileSize; off != 0 {
		if off < level.TileSize/2 {
			p.Y -= off
		} else {
			p.Y += level.TileSize - off
		}
	}
}

// tickTimers крутит внутренние счётчики.
func (s *Session) tickTimers() {
	p := &s.Player
	if p.jetpackDelay > 0 {
		p.jetpackDelay--
	}
	// Топливо тратится, только пока ранец включён.
	if p.Jetpack {
		p.JetpackFuel--
		if p.JetpackFuel <= 0 {
			p.JetpackFuel = 0
			p.Jetpack = false
		}
	}
}

// PlayerTile возвращает клетку, в которой сейчас находится Дэйв.
func (s *Session) PlayerTile() (int, int) {
	h := s.Physics.Hitbox
	return (s.Player.X + h.CenterX) / level.TileSize,
		(s.Player.Y + h.CenterY) / level.TileSize
}
