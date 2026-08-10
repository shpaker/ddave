// Package app склеивает Ebitengine с игровой логикой.
//
// Здесь нет ни одного игрового правила: только цикл, который каждый такт
// зовёт машину состояний и подсовывает ей порты ввода и вывода.
package app

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/shpaker/dddave/internal/adapter/config"
	"github.com/shpaker/dddave/internal/infra/assets"
	"github.com/shpaker/dddave/internal/infra/input"
	"github.com/shpaker/dddave/internal/infra/render"
	"github.com/shpaker/dddave/internal/port"
	"github.com/shpaker/dddave/internal/usecase/state"
)

// Game — реализация ebiten.Game.
type Game struct {
	cfg      config.Config
	machine  *state.Machine
	renderer *render.Renderer
	keyboard *input.Keyboard

	// tilesets — все загруженные наборы графики, для музея видеорежимов.
	tilesets map[string]*assets.TileSet
	// modeOrder задаёт порядок перебора режимов клавишей V.
	modeOrder []string
	// modeIndex — какой режим показан сейчас.
	modeIndex int

	// err хранит ошибку, из-за которой игра просит завершиться.
	err error
	// quit взводится, когда логика попросила выйти.
	quit bool
}

// errQuit — служебная ошибка «выходим штатно». Ebitengine завершает RunGame,
// когда Update возвращает ошибку; ebiten.Termination — как раз для этого.
var errQuit = ebiten.Termination

// New собирает игру.
func New(cfg config.Config, machine *state.Machine) *Game {
	return &Game{
		cfg:      cfg,
		machine:  machine,
		renderer: render.New(),
		keyboard: input.New(),
	}
}

// Renderer открывает доступ к рендереру, чтобы подключить тайлсет.
func (g *Game) Renderer() *render.Renderer { return g.renderer }

// SetTileSets передаёт игре все наборы графики и включает начальный.
//
// Именно здесь живёт «музей видеорежимов»: в 1990-м игра выбирала режим один
// раз при старте, исходя из того, какую видеокарту нашла в машине, и увидеть
// все три подряд владелец одного компьютера не мог в принципе. У нас они
// переключаются клавишей V прямо на ходу.
func (g *Game) SetTileSets(sets map[string]*assets.TileSet, current string) {
	g.tilesets = sets
	// Порядок перебора фиксированный — от самой бедной палитры к самой богатой.
	for _, m := range []string{"cga", "ega", "vga"} {
		if _, ok := sets[m]; ok {
			g.modeOrder = append(g.modeOrder, m)
		}
	}
	for i, m := range g.modeOrder {
		if m == current {
			g.modeIndex = i
		}
	}
	// Интерфейс всегда рисуем набором VGA: нумерация надписей в других
	// режимах не совпадает.
	if vga, ok := sets["vga"]; ok {
		g.renderer.SetUITileSource(vga)
	}
	g.applyVideoMode()
}

// VideoMode возвращает имя текущего набора графики.
func (g *Game) VideoMode() string {
	if len(g.modeOrder) == 0 {
		return ""
	}
	return g.modeOrder[g.modeIndex]
}

func (g *Game) applyVideoMode() {
	if len(g.modeOrder) == 0 {
		return
	}
	if set, ok := g.tilesets[g.modeOrder[g.modeIndex]]; ok {
		g.renderer.SetTileSource(set)
	}
}

// nextVideoMode переключает набор графики по кругу.
func (g *Game) nextVideoMode() {
	if len(g.modeOrder) < 2 {
		return
	}
	g.modeIndex = (g.modeIndex + 1) % len(g.modeOrder)
	g.applyVideoMode()
}

// Update — один такт игровой логики.
func (g *Game) Update() error {
	if g.quit {
		return errQuit
	}
	// Клавиша V листает эпохи видеокарт. Обрабатываем здесь, а не в игровой
	// логике: какой набор картинок показывать — дело инфраструктуры.
	if g.keyboard.JustPressed(port.ActionToggleVideoMode) {
		g.nextVideoMode()
	}
	quit, err := g.machine.Update(g.keyboard)
	if err != nil {
		g.err = err
		return fmt.Errorf("такт игры: %w", err)
	}
	if quit {
		g.quit = true
		return errQuit
	}
	return nil
}

// Draw рисует кадр.
func (g *Game) Draw(screen *ebiten.Image) {
	g.renderer.Begin(screen)
	g.machine.Draw(g.renderer)
}

// Layout задаёт логический размер экрана.
//
// Он всегда 320x200 — ровно как у оригинала в режиме EGA/VGA. Ebitengine сам
// растянет это на окно; фильтрация по умолчанию ближайшим соседом, так что
// пиксели остаются пикселями.
func (g *Game) Layout(_, _ int) (int, int) {
	return g.cfg.Display.ScreenWidth, g.cfg.Display.ScreenHeight
}

// Run запускает игровой цикл.
func Run(cfg config.Config, machine *state.Machine, setup func(*Game) error) error {
	g := New(cfg, machine)
	if setup != nil {
		if err := setup(g); err != nil {
			return fmt.Errorf("подготовка игры: %w", err)
		}
	}

	// У оригинала было 30 тактов в секунду, и вся физика посчитана под них.
	if cfg.Display.TPS > 0 {
		ebiten.SetTPS(cfg.Display.TPS)
	}

	ebiten.SetWindowSize(
		cfg.Display.ScreenWidth*cfg.Display.Scale,
		cfg.Display.ScreenHeight*cfg.Display.Scale,
	)
	ebiten.SetWindowTitle(cfg.Display.WindowTitle)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	if err := ebiten.RunGame(g); err != nil {
		return err
	}
	return g.err
}
