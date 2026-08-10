package state

import (
	"fmt"

	"github.com/shpaker/dddave/internal/domain/camera"
	"github.com/shpaker/dddave/internal/domain/game"
	"github.com/shpaker/dddave/internal/domain/level"
	"github.com/shpaker/dddave/internal/domain/sprites"
	"github.com/shpaker/dddave/internal/domain/tiles"
	"github.com/shpaker/dddave/internal/port"
)

// Layout — где на экране что расположено.
type Layout struct {
	TopBarHeight int
	ViewX        int
	ViewY        int
	ViewWidth    int
	ViewHeight   int
	BottomBarY   int
}

// DefaultLayout повторяет раскладку оригинала: узкая полоса счёта сверху,
// игровое поле 320x160 посередине и панель с иконками снизу.
func DefaultLayout() Layout {
	return Layout{
		TopBarHeight: 16,
		ViewX:        0, ViewY: 16, ViewWidth: 320, ViewHeight: 160,
		BottomBarY: 176,
	}
}

// LevelSource выдаёт уровни по номеру. Игровому режиму всё равно, откуда они
// берутся — с диска, из тестовых данных или из головы.
type LevelSource interface {
	Count() int
	Level(index int) (*level.Level, error)
}

// PlayScreen — игровой режим.
type PlayScreen struct {
	levels   LevelSource
	tiles    *tiles.Table
	sprites  *sprites.Set
	bestiary *sprites.Bestiary
	physics  game.Physics
	layout   Layout

	session  *game.Session
	progress *Progress
	err      error
	// doorScore — сколько очков даёт пройденная дверь.
	doorScore int
	// deathPlayed не даёт звуку гибели повторяться каждый такт.
	deathPlayed bool

	// sound — куда отправлять звуки. Может быть nil: играть без звука можно.
	sound port.Sound
	// sounds — раскладка «событие -> имя файла».
	sounds SoundMap

	// view — как показывать мир: обычно, с отладкой или блокаутом.
	view ViewMode
	// cam следит за Дэйвом; умеет и плавно, и рывками как в 1990-м.
	cam *camera.Camera
}

// NewPlay создаёт игровой режим.
func NewPlay(progress *Progress, levels LevelSource, tab *tiles.Table,
	spr *sprites.Set, ph game.Physics, layout Layout,
	bestiary *sprites.Bestiary, camCfg camera.Config,
	doorScore int, debug bool) *PlayScreen {
	if spr == nil {
		spr = sprites.Default()
	}
	if bestiary == nil {
		bestiary = sprites.DefaultBestiary()
	}
	view := ViewNormal
	if debug {
		view = ViewDebug
	}
	camCfg.ViewWidth = layout.ViewWidth
	camCfg.WorldWidth = level.PixelWidth()
	camCfg.TileSize = level.TileSize

	return &PlayScreen{
		sounds:    DefaultSoundMap(),
		bestiary:  bestiary,
		progress:  progress,
		doorScore: doorScore,
		levels:    levels,
		tiles:     tab,
		sprites:   spr,
		physics:   ph,
		layout:    layout,
		view:      view,
		cam:       camera.New(camCfg),
	}
}

// SetSound подключает звук и раскладку событий.
func (p *PlayScreen) SetSound(s port.Sound, m SoundMap) {
	p.sound = s
	p.sounds = m
}

// play проигрывает звук, если он подключён.
func (p *PlayScreen) play(name string) {
	if p.sound != nil && name != "" {
		p.sound.Play(name)
	}
}

// ID возвращает имя состояния.
func (p *PlayScreen) ID() ID { return Playing }

// Enter начинает (или продолжает) уровень из прогресса партии.
func (p *PlayScreen) Enter(ID) {
	p.startLevel(p.progress.Level)
}

// SetLevel задаёт номер уровня, с которого начнётся игра.
func (p *PlayScreen) SetLevel(index int) { p.progress.Level = index }

func (p *PlayScreen) startLevel(index int) {
	lv, err := p.levels.Level(index)
	if err != nil {
		p.err = err
		p.session = nil
		return
	}
	p.err = nil
	p.progress.Level = index
	p.session = game.NewSession(lv, p.tiles, p.physics)
	p.session.SetMonsterTiles(
		p.bestiary.TilesForLevel(index+1, len(lv.Monsters)))

	// Попали сюда через секретную зону — Дэйв появляется в особом месте.
	if p.progress.Warped {
		p.session.Player.X = p.progress.WarpX
		p.session.Player.Y = p.progress.WarpY
		p.progress.Warped = false
	}
	p.cam.Snap(p.session.Player.X)

	// Сохраняемся в начале каждого уровня — это единственная точка, через
	// которую проходят все пути: и дверь, и секретка, и отладочный пропуск.
	p.progress.Persist()
}

// Update обсчитывает такт игры.
func (p *PlayScreen) Update(in port.Input) ID {
	if in != nil && in.JustPressed(port.ActionQuit) {
		return Title
	}
	if p.session == nil {
		return None
	}

	// Служебные клавиши: смена вида и режима камеры.
	if in != nil {
		if in.JustPressed(port.ActionToggleDebug) {
			p.view = p.view.Next()
		}
		if in.JustPressed(port.ActionToggleCamera) {
			// F2 переключает эпохи скроллинга прямо на ходу.
			if p.cam.Mode() == camera.Smooth {
				p.cam.SetMode(camera.Original)
			} else {
				p.cam.SetMode(camera.Smooth)
			}
		}
	}

	// Пулям надо знать, где сейчас кадр: за его краем они гаснут.
	p.session.CameraX = p.cam.X()
	p.session.ViewWidth = p.layout.ViewWidth

	ev := p.session.Step(intentFrom(in))
	p.cam.Follow(p.session.Player.X)

	// Очки за подобранное начисляем в прогресс партии: он переживает
	// смену экранов, а сессия уровня — нет.
	if ev.Picked != nil {
		p.progress.AddScore(ev.Picked.Score)
		switch {
		case ev.Picked.Kind == "trophy":
			p.play(p.sounds.Trophy)
		case ev.Picked.Kind == "jetpack":
			p.play(p.sounds.JetpackPickup)
		case ev.Picked.Score > 0:
			p.play(p.sounds.Treasure)
		default:
			p.play(p.sounds.Pickup)
		}
	}
	if ev.Jumped {
		p.play(p.sounds.Jump)
	}
	if ev.Fired {
		p.play(p.sounds.Shoot)
	}
	if ev.TouchedDeadly && !p.deathPlayed {
		p.play(p.sounds.Death)
		p.deathPlayed = true
	}
	if !ev.TouchedDeadly && p.session.Player.Alive() {
		p.deathPlayed = false
	}
	if ev.MonsterKilled {
		p.progress.AddScore(p.bestiary.KillScore)
		p.play(p.sounds.MonsterDie)
	}

	// Провалился в секретную зону — переносимся в спрятанную комнату.
	if ev.WarpTriggered {
		p.progress.Warped = true
		p.progress.WarpX = ev.WarpX
		p.progress.WarpY = ev.WarpY
		p.progress.WarpScrollX = ev.WarpScrollX
		p.progress.Level = ev.WarpTarget
		p.progress.Persist()
		return LevelDone
	}

	// Дэйв погиб и уже отыграл анимацию — снимаем жизнь.
	if ev.Respawned {
		if !p.progress.LoseLife() {
			// Жизни кончились — сейв стираем, как и обещали.
			p.progress.Forget()
			return GameOver
		}
		p.progress.Persist()
		// Уровень начинается заново, причём с нетронутой картой: собранные
		// перед гибелью алмазы возвращаются на место, как в оригинале.
		p.startLevel(p.progress.Level)
	}

	if ev.LevelComplete {
		p.progress.AddScore(p.doorScore)
		if !p.progress.NextLevel() {
			// Уровни кончились — игра пройдена, сейв больше не нужен.
			p.progress.Forget()
			return GameOver
		}
		p.progress.Persist()
		p.play(p.sounds.LevelDone)
		return LevelDone
	}

	return None
}

// intentFrom переводит нажатия в намерения игрока.
//
// Именно здесь проходит граница между «железом» и правилами: дальше в домен
// уезжает не клавиша Alt, а желание прыгнуть.
func intentFrom(in port.Input) game.Intent {
	if in == nil {
		return game.Intent{}
	}
	return game.Intent{
		Left:    in.Held(port.ActionLeft),
		Right:   in.Held(port.ActionRight),
		Up:      in.Held(port.ActionUp),
		Down:    in.Held(port.ActionDown),
		Jump:    in.Held(port.ActionJump),
		Fire:    in.JustPressed(port.ActionFire),
		Jetpack: in.JustPressed(port.ActionJetpack),
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Draw рисует кадр.
func (p *PlayScreen) Draw(r port.Renderer) {
	r.Fill(port.RGB(0, 0, 0))

	if p.err != nil {
		r.DrawText(8, 80, "LEVEL LOAD ERROR:", port.RGB(255, 85, 85))
		r.DrawText(8, 96, p.err.Error(), port.RGB(255, 170, 170))
		return
	}
	if p.session == nil {
		return
	}

	p.drawTopBar(r)
	p.drawWorld(r)
	p.drawBottomBar(r)
}

// drawTopBar рисует верхнюю панель настоящими надписями из оригинала.
//
// Ни одной буквы шрифтом: SCORE, LEVEL и DAVES — это готовые картинки,
// нарисованные в 1990-м, а цифры — отдельные тайлы 8x11.
func (p *PlayScreen) drawTopBar(r port.Renderer) {
	ui := p.sprites.UI

	r.DrawTile(ui.ScoreLabel, 2, 2, false)
	p.drawNumber(r, p.progress.Score, 5, 66, 2)

	r.DrawTile(ui.LevelLabel, 120, 2, false)
	p.drawNumber(r, p.progress.Level+1, 2, 184, 2)

	r.DrawTile(ui.DavesLabel, 218, 2, false)
	p.drawNumber(r, p.progress.Lives, 1, 282, 2)

	r.FillRect(0, 15, 320, 1, port.RGB(120, 120, 120))
}

// drawNumber печатает число цифрами-тайлами, дополняя нулями слева.
func (p *PlayScreen) drawNumber(r port.Renderer, value, digits, x, y int) {
	ui := p.sprites.UI
	w, _ := r.TileSize(ui.DigitFirst)
	if w <= 0 {
		w = 8
	}
	if value < 0 {
		value = 0
	}
	for i := digits - 1; i >= 0; i-- {
		d := value % 10
		value /= 10
		r.DrawTile(ui.Digit(d), x+i*w, y, false)
	}
}

// drawBottomBar показывает снаряжение: джетпак с остатком топлива,
// пистолет и трофей.
func (p *PlayScreen) drawBottomBar(r port.Renderer) {
	ui := p.sprites.UI
	y := p.layout.BottomBarY
	r.FillRect(0, y, 320, 1, port.RGB(120, 120, 120))

	pl := &p.session.Player
	x := 4

	if pl.JetpackFuel > 0 {
		r.DrawTile(ui.JetpackLabel, x, y+4, false)
		lw, _ := r.TileSize(ui.JetpackLabel)
		x += lw + 4
		// Полоска топлива: чем меньше осталось, тем короче и краснее.
		full := p.physics.JetpackFuel
		if full <= 0 {
			full = 1
		}
		frac := pl.JetpackFuel * 40 / full
		color := port.RGB(85, 255, 85)
		if frac < 12 {
			color = port.RGB(255, 85, 85)
		}
		r.StrokeRect(x, y+6, 42, 7, port.RGB(120, 120, 120))
		r.FillRect(x+1, y+7, frac, 5, color)
		x += 50
	}
	if pl.HasGun {
		r.DrawTile(ui.GunLabel, x, y+4, false)
	}
	if pl.HasTrophy {
		// Трофей в кармане — показываем его иконку в правом углу панели.
		tw, _ := r.TileSize(ui.TrophyIcon)
		r.DrawTile(ui.TrophyIcon, 320-tw-4, y+4, false)
	}

	if p.view != ViewNormal {
		r.DrawText(4, y+16, fmt.Sprintf("%s CAM:%s F1-VIEW F2-CAM",
			p.view, p.cam.Mode()), port.RGB(90, 90, 110))
	}
}

// Цвета блокаута. Смысл не в красоте, а в том, чтобы с одного взгляда
// понимать, что перед тобой: серое — стена, красное — убивает, зелёное —
// можно лезть.
var (
	colorWall    = port.RGB(120, 120, 140)
	colorDeadly  = port.RGB(200, 60, 60)
	colorClimb   = port.RGB(60, 180, 80)
	colorPickup  = port.RGB(90, 200, 220)
	colorDoor    = port.RGB(230, 200, 60)
	colorDecor   = port.RGB(45, 45, 60)
	colorPlayer  = port.RGB(255, 255, 255)
	colorPlayerD = port.RGB(255, 120, 120)
)

func (p *PlayScreen) drawWorld(r port.Renderer) {
	lay := p.layout
	r.SetClip(lay.ViewX, lay.ViewY, lay.ViewWidth, lay.ViewHeight)
	defer r.SetClip(0, 0, 0, 0)

	r.FillRect(lay.ViewX, lay.ViewY, lay.ViewWidth, lay.ViewHeight, port.RGB(0, 0, 20))

	// Рисуем только те колонки, что попали в кадр.
	first := p.cam.X() / level.TileSize
	last := (p.cam.X()+lay.ViewWidth)/level.TileSize + 1

	for ty := 0; ty < level.Height; ty++ {
		for tx := first; tx <= last && tx < level.Width; tx++ {
			id := int(p.session.Level.Tile(tx, ty))
			if id == 0 {
				continue
			}
			sx := tx*level.TileSize - p.cam.X() + lay.ViewX
			sy := ty*level.TileSize + lay.ViewY

			if p.view == ViewBlockout {
				p.drawBlockoutTile(r, id, sx, sy)
				continue
			}
			// salt — номер колонки на экране: он разводит по фазе соседние
			// анимированные тайлы, и ряд огня волнуется, а не мигает разом.
			salt := tx - first
			r.DrawTile(p.tiles.AnimatedTile(id, p.session.Tick, salt), sx, sy, false)
		}
	}

	p.drawMonsters(r)
	p.drawBullets(r)
	p.drawPlayer(r)

	// Подсказка «GO THRU THE DOOR!» — мигает поверх игрового поля, как только
	// трофей в кармане. В панель она не помещается: надпись шириной 176
	// пикселей, а там уже стоят джетпак с полоской топлива и пистолет.
	if p.session.Player.HasTrophy && (p.session.Tick/12)%2 == 0 {
		w, _ := r.TileSize(p.sprites.UI.DoorHint)
		r.DrawTile(p.sprites.UI.DoorHint, (p.layout.ViewWidth-w)/2,
			p.layout.ViewY+p.layout.ViewHeight-18, false)
	}

	if p.view == ViewDebug {
		p.drawDebugOverlay(r)
	}
}

func (p *PlayScreen) drawBlockoutTile(r port.Renderer, id, sx, sy int) {
	const t = level.TileSize
	switch {
	case p.tiles.IsSolid(id):
		r.FillRect(sx, sy, t, t, colorWall)
		r.StrokeRect(sx, sy, t, t, port.RGB(70, 70, 90))
	case p.tiles.IsDeadly(id):
		r.FillRect(sx+1, sy+1, t-2, t-2, colorDeadly)
	case p.tiles.IsClimbable(id):
		r.FillRect(sx+5, sy, 6, t, colorClimb)
	case p.tiles.IsDoor(id):
		r.FillRect(sx+2, sy+2, t-4, t-2, colorDoor)
	default:
		if _, ok := p.tiles.PickupAt(id); ok {
			r.FillRect(sx+4, sy+4, t-8, t-8, colorPickup)
			return
		}
		// Декорация: сквозь неё ходят, поэтому рисуем еле заметной.
		r.FillRect(sx+3, sy+3, t-6, t-6, colorDecor)
	}
}

// drawMonsters рисует живность уровня.
func (p *PlayScreen) drawMonsters(r port.Renderer) {
	for i := range p.session.Monsters {
		m := &p.session.Monsters[i]
		sx := m.X - p.cam.X() + p.layout.ViewX
		sy := m.Y + p.layout.ViewY

		if !m.Alive {
			if m.DeadTimer > 0 {
				// Взрыв — тот же, что и у Дэйва.
				frame := p.sprites.Dave.Dead[(m.DeadTimer/3)%len(p.sprites.Dave.Dead)]
				r.DrawTile(frame, sx, sy, false)
			}
			continue
		}

		if p.view == ViewBlockout {
			r.FillRect(sx, sy, 20, 16, port.RGB(220, 80, 220))
			continue
		}
		r.DrawTile(p.bestiary.Frame(m.Tile, p.session.Tick), sx, sy, false)
	}
}

// drawBullets рисует летящие снаряды.
func (p *PlayScreen) drawBullets(r port.Renderer) {
	draw := func(b *game.Bullet, monster bool) {
		if !b.Active {
			return
		}
		sx := b.X - p.cam.X() + p.layout.ViewX
		sy := b.Y + p.layout.ViewY
		if p.view == ViewBlockout {
			c := port.RGB(255, 255, 120)
			if monster {
				c = port.RGB(255, 120, 255)
			}
			r.FillRect(sx, sy, 8, 3, c)
			return
		}
		r.DrawTile(p.sprites.BulletFrame(b.Dir, monster), sx, sy, false)
	}
	draw(&p.session.Bullet, false)
	draw(&p.session.MonsterBullet, true)
}

func (p *PlayScreen) drawPlayer(r port.Renderer) {
	pl := &p.session.Player
	sx := pl.X - p.cam.X() + p.layout.ViewX
	sy := pl.Y + p.layout.ViewY

	color := colorPlayer
	if !pl.Alive() {
		color = colorPlayerD
	}

	if p.view == ViewBlockout {
		// В блокауте рисуем сам хитбокс, а не спрайт: видно ровно то,
		// чем Дэйв на самом деле цепляется за мир.
		h := p.physics.Hitbox
		x0, x1 := h.LeftUpperX, h.RightUpperX
		y0, y1 := h.TopLeftY, h.BottomLeftY
		r.FillRect(sx+x0, sy+y0, x1-x0+1, y1-y0+1, color)
		// Клюв в сторону взгляда — чтобы видеть, куда Дэйв повёрнут.
		if pl.LastDir == game.DirRight {
			r.FillRect(sx+x1+1, sy+6, 3, 3, colorDoor)
		} else if pl.LastDir == game.DirLeft {
			r.FillRect(sx+x0-4, sy+6, 3, 3, colorDoor)
		}
		return
	}

	// Спрайт выбирается по состоянию Дэйва: идёт, прыгает, лезет, гибнет.
	frame := p.sprites.DaveFrame(pl, p.session.Tick)
	r.DrawTile(frame, sx, sy, false)
}

var _ State = (*PlayScreen)(nil)
