package state

import (
	"testing"

	"github.com/shpaker/dddave/internal/domain/camera"
	"github.com/shpaker/dddave/internal/domain/game"
	"github.com/shpaker/dddave/internal/domain/level"
	"github.com/shpaker/dddave/internal/domain/sprites"
	"github.com/shpaker/dddave/internal/domain/tiles"
	"github.com/shpaker/dddave/internal/port"
)

// stubLevels — источник уровней для тестов: одна ровная площадка с полом.
type stubLevels struct{ n int }

func (s stubLevels) Count() int { return s.n }

func (s stubLevels) Level(index int) (*level.Level, error) {
	grid := make([]level.TileID, level.Width*level.Height)
	// Пол по нижней строке — тайл 17, кирпич.
	for x := 0; x < level.Width; x++ {
		grid[9*level.Width+x] = 17
	}
	lv, err := level.New(index, grid)
	if err != nil {
		return nil, err
	}
	lv.Start.Pos.X, lv.Start.Pos.Y = 32, 128
	return lv, nil
}

// newTestPlay собирает игровой режим на заглушках.
func newTestPlay() *PlayScreen {
	return NewPlay(NewProgress(3, 3, 20000), stubLevels{n: 3}, tiles.Default(),
		sprites.Default(), game.DefaultPhysics(), DefaultLayout(),
		sprites.DefaultBestiary(), camera.DefaultConfig(), 2000, true)
}

// fakeInput — ввод, у которого нажато ровно одно действие.
type fakeInput struct {
	pressed map[port.Action]bool
	held    map[port.Action]bool
}

func press(actions ...port.Action) *fakeInput {
	f := &fakeInput{pressed: map[port.Action]bool{}, held: map[port.Action]bool{}}
	for _, a := range actions {
		f.pressed[a] = true
		f.held[a] = true
	}
	return f
}

func (f *fakeInput) Held(a port.Action) bool        { return f.held[a] }
func (f *fakeInput) JustPressed(a port.Action) bool { return f.pressed[a] }

func TestTitleStartsGame(t *testing.T) {
	title := NewTitle(true)
	if got := title.Update(press(port.ActionConfirm)); got != Playing {
		t.Errorf("по Enter ожидали переход в %q, получили %q", Playing, got)
	}
	// Прыжок тоже начинает игру — в оригинале кнопка была одна.
	if got := NewTitle(true).Update(press(port.ActionJump)); got != Playing {
		t.Errorf("по прыжку ожидали переход в %q, получили %q", Playing, got)
	}
	if got := NewTitle(true).Update(press(port.ActionQuit)); got != Quit {
		t.Errorf("по ESC ожидали %q, получили %q", Quit, got)
	}
	if got := NewTitle(true).Update(press()); got != None {
		t.Errorf("без нажатий ожидали остаться, получили %q", got)
	}
}

func TestPlayReturnsToTitle(t *testing.T) {
	p := newTestPlay()
	p.Enter(Title)
	if got := p.Update(press(port.ActionQuit)); got != Title {
		t.Errorf("по ESC ожидали %q, получили %q", Title, got)
	}
}

// Полный круг: титул -> игра -> титул, через настоящую машину состояний.
func TestFullRoundTrip(t *testing.T) {
	m, err := NewMachine(Title, NewTitle(true), newTestPlay())
	if err != nil {
		t.Fatalf("NewMachine: %v", err)
	}
	if m.Current() != Title {
		t.Fatalf("стартовали в %q", m.Current())
	}

	if _, err := m.Update(press(port.ActionConfirm)); err != nil {
		t.Fatal(err)
	}
	if m.Current() != Playing {
		t.Fatalf("после Enter в %q, ожидали %q", m.Current(), Playing)
	}

	if _, err := m.Update(press(port.ActionQuit)); err != nil {
		t.Fatal(err)
	}
	if m.Current() != Title {
		t.Fatalf("после ESC в %q, ожидали %q", m.Current(), Title)
	}
}

// Экраны не должны падать при отрисовке в «пустой» рендерер.
func TestScreensDrawWithoutRenderer(t *testing.T) {
	r := &nullRenderer{}
	NewTitle(true).Draw(r)
	NewTitle(false).Draw(r)
	p := newTestPlay()
	p.Enter(Title)
	p.Draw(r)
	NewBoot([]string{"line"}, true).Draw(r)
}

// nullRenderer принимает вызовы и ничего не делает.
type nullRenderer struct{}

func (nullRenderer) Fill(port.Color)                           {}
func (nullRenderer) FillRect(_, _, _, _ int, _ port.Color)     {}
func (nullRenderer) StrokeRect(_, _, _, _ int, _ port.Color)   {}
func (nullRenderer) DrawTile(_, _, _ int, _ bool)              {}
func (nullRenderer) DrawText(_, _ int, _ string, _ port.Color) {}
func (nullRenderer) TileSize(int) (int, int)                   { return 16, 16 }
func (nullRenderer) SetClip(_, _, _, _ int)                    {}
