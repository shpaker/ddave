package state

import (
	"fmt"

	"github.com/shpaker/dddave/internal/port"
)

// GameOverScreen — экран окончания игры.
//
// Он же показывает победу: в оригинале, пройдя десятый уровень, игрок видел
// поздравление и свой счёт. Никаких титров и роликов — в 1990-м игра
// заканчивалась ровно там, где кончались уровни.
type GameOverScreen struct {
	progress *Progress
	ticks    int
	// won сообщает, чем всё кончилось: победой или потерей всех жизней.
	won bool
	// startLives — сколько жизней выдавать при новой партии.
	startLives int
}

// NewGameOver создаёт экран окончания игры.
func NewGameOver(progress *Progress, startLives int) *GameOverScreen {
	return &GameOverScreen{progress: progress, startLives: startLives}
}

// SetWon отмечает, что игра пройдена, а не проиграна.
func (g *GameOverScreen) SetWon(won bool) { g.won = won }

// ID возвращает имя состояния.
func (g *GameOverScreen) ID() ID { return GameOver }

// Enter определяет исход по остатку жизней.
func (g *GameOverScreen) Enter(ID) {
	g.ticks = 0
	// Жизни ещё есть — значит, сюда пришли, пройдя последний уровень.
	g.won = g.progress.Lives > 0
}

// Update ждёт нажатия и начинает партию заново.
func (g *GameOverScreen) Update(in port.Input) ID {
	g.ticks++
	if in == nil {
		return None
	}
	if in.JustPressed(port.ActionQuit) {
		return Quit
	}
	if g.ticks > 30 && (in.JustPressed(port.ActionConfirm) || in.JustPressed(port.ActionJump)) {
		g.progress.Reset(g.startLives)
		return Title
	}
	return None
}

// Draw рисует итог партии.
func (g *GameOverScreen) Draw(r port.Renderer) {
	r.Fill(port.RGB(0, 0, 0))

	title, color := "GAME OVER", port.RGB(255, 85, 85)
	if g.won {
		title, color = "YOU WON!", port.RGB(85, 255, 85)
	}
	r.DrawText((320-len(title)*7)/2, 60, title, color)

	score := fmt.Sprintf("FINAL SCORE %05d", g.progress.Score)
	r.DrawText((320-len(score)*7)/2, 96, score, port.RGB(255, 255, 255))

	if g.won {
		r.DrawText(60, 116, "ALL TEN LEVELS COMPLETED", port.RGB(170, 170, 170))
	}

	if (g.ticks/20)%2 == 0 {
		const hint = "PRESS ENTER FOR TITLE"
		r.DrawText((320-len(hint)*7)/2, 150, hint, port.RGB(255, 255, 85))
	}
}

var _ State = (*GameOverScreen)(nil)
