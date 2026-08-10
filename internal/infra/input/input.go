// Package input реализует порт ввода поверх клавиатуры Ebitengine.
//
// Раскладка взята из оригинала: стрелки — ходьба и лазание, Alt — прыжок,
// Ctrl — выстрел, Shift — джетпак. В 1990-м это было единственное разумное
// сочетание: игровых контроллеров у большинства не водилось, а модификаторы
// нажимались мизинцем, не мешая стрелкам.
package input

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/shpaker/dddave/internal/port"
)

// bindings — какие клавиши отвечают за какое действие.
var bindings = map[port.Action][]ebiten.Key{
	port.ActionLeft:  {ebiten.KeyArrowLeft, ebiten.KeyA},
	port.ActionRight: {ebiten.KeyArrowRight, ebiten.KeyD},
	port.ActionUp:    {ebiten.KeyArrowUp, ebiten.KeyW},
	port.ActionDown:  {ebiten.KeyArrowDown, ebiten.KeyS},
	port.ActionJump: {
		ebiten.KeyAltLeft, ebiten.KeyAltRight, ebiten.KeySpace, ebiten.KeyZ,
	},
	port.ActionFire: {
		ebiten.KeyControlLeft, ebiten.KeyControlRight, ebiten.KeyX,
	},
	port.ActionJetpack: {
		ebiten.KeyShiftLeft, ebiten.KeyShiftRight, ebiten.KeyC,
	},
	port.ActionConfirm:         {ebiten.KeyEnter, ebiten.KeySpace, ebiten.KeyNumpadEnter},
	port.ActionQuit:            {ebiten.KeyEscape},
	port.ActionToggleVideoMode: {ebiten.KeyV},
	port.ActionToggleDebug:     {ebiten.KeyF1},
	port.ActionToggleCamera:    {ebiten.KeyF2},
}

// Keyboard — реализация порта ввода.
type Keyboard struct{}

// New создаёт источник ввода.
func New() *Keyboard { return &Keyboard{} }

// Held сообщает, удерживается ли действие.
func (k *Keyboard) Held(a port.Action) bool {
	for _, key := range bindings[a] {
		if ebiten.IsKeyPressed(key) {
			return true
		}
	}
	return false
}

// JustPressed сообщает, что действие нажали именно в этом такте.
func (k *Keyboard) JustPressed(a port.Action) bool {
	for _, key := range bindings[a] {
		if inpututil.IsKeyJustPressed(key) {
			return true
		}
	}
	return false
}

var _ port.Input = (*Keyboard)(nil)
