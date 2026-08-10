package state

import (
	"fmt"

	"github.com/shpaker/dddave/internal/domain/game"
	"github.com/shpaker/dddave/internal/domain/sprites"
	"github.com/shpaker/dddave/internal/port"
)

// LevelDoneScreen — экран между уровнями.
//
// В оригинале после двери Дэйв бодро шагает по чёрному полю, а сверху горит
// «GOING FOR LEVEL n». Приём чисто психологический: полторы секунды паузы
// отмечают достижение и дают выдохнуть перед следующей комнатой. Стоит эта
// сцена копейки — один спрайт и таймер, — а без неё уровни слипаются в кашу.
type LevelDoneScreen struct {
	progress *Progress
	sprites  *sprites.Set

	ticks int
	// walkX — где сейчас идущий Дэйв.
	walkX int
	// player — фальшивый игрок: нужен, чтобы переиспользовать выбор кадра
	// анимации ходьбы, а не заводить второй такой же код.
	player game.Player
	// duration — сколько тактов держать экран.
	duration int
}

// NewLevelDone создаёт экран перехода.
func NewLevelDone(progress *Progress, spr *sprites.Set, duration int) *LevelDoneScreen {
	if spr == nil {
		spr = sprites.Default()
	}
	if duration <= 0 {
		duration = 60
	}
	return &LevelDoneScreen{progress: progress, sprites: spr, duration: duration}
}

// ID возвращает имя состояния.
func (l *LevelDoneScreen) ID() ID { return LevelDone }

// Enter сбрасывает анимацию.
func (l *LevelDoneScreen) Enter(ID) {
	l.ticks = 0
	l.walkX = -24
	l.player = game.Player{OnGround: true, LastDir: game.DirRight}
}

// Update крутит анимацию и по окончании возвращает в игру.
func (l *LevelDoneScreen) Update(in port.Input) ID {
	l.ticks++
	l.walkX += 3
	l.player.AnimTick++

	if in != nil && in.JustPressed(port.ActionQuit) {
		return Title
	}
	// Нетерпеливым разрешаем пропустить.
	if l.ticks >= l.duration ||
		(in != nil && l.ticks > 6 && in.JustPressed(port.ActionConfirm)) {
		return Playing
	}
	return None
}

// Draw рисует надпись и шагающего Дэйва.
func (l *LevelDoneScreen) Draw(r port.Renderer) {
	r.Fill(port.RGB(0, 0, 0))

	text := fmt.Sprintf("GOING FOR LEVEL %d", l.progress.Level+1)
	if l.progress.Warped {
		text = "WARP ZONE!"
	}
	// Центрируем на глаз: у служебного шрифта ширина знака семь пикселей.
	x := (320 - len(text)*7) / 2
	r.DrawText(x, 60, text, port.RGB(255, 255, 85))

	// Дэйв идёт слева направо, зациклено.
	frame := l.sprites.DaveFrame(&l.player, l.ticks)
	w, _ := r.TileSize(frame)
	if w <= 0 {
		w = 20
	}
	x = l.walkX % (320 + w*2)
	r.DrawTile(frame, x-w, 100, false)

	// Земля под ногами — просто линия, как в оригинале.
	r.FillRect(0, 116, 320, 2, port.RGB(120, 120, 120))

	score := fmt.Sprintf("SCORE %05d    DAVES %d", l.progress.Score, l.progress.Lives)
	r.DrawText((320-len(score)*7)/2, 150, score, port.RGB(170, 170, 170))
}

var _ State = (*LevelDoneScreen)(nil)
