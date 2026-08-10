// Package state — система игровых состояний.
//
// Идея древняя как сам жанр: игра в каждый момент находится ровно в одном
// состоянии (титульный экран, игра, экран перехода между уровнями, смерть),
// и каждое из них само решает, когда и куда передать управление. В играх id
// Software конца 80-х это был просто switch по глобальной переменной; мы
// сделаем то же самое, но с интерфейсом, чтобы состояния можно было
// тестировать поштучно.
package state

import (
	"fmt"

	"github.com/shpaker/dddave/internal/port"
)

// ID — имя состояния.
type ID string

// Состояния игры.
const (
	// None — псевдосостояние «никуда не переходим».
	None ID = ""
	// Title — титульный экран.
	Title ID = "title"
	// Playing — собственно игра.
	Playing ID = "playing"
	// LevelDone — экран перехода между уровнями («Going for level N»).
	LevelDone ID = "level_done"
	// Dying — анимация гибели Дэйва.
	Dying ID = "dying"
	// GameOver — экран окончания игры.
	GameOver ID = "game_over"
	// Quit — выход из игры.
	Quit ID = "quit"
)

// State — одно игровое состояние.
type State interface {
	// ID возвращает имя состояния.
	ID() ID
	// Enter вызывается при входе в состояние; prev — откуда пришли.
	Enter(prev ID)
	// Update обсчитывает один такт и возвращает состояние, в которое надо
	// перейти. Вернуть None или собственный ID означает «остаёмся здесь».
	Update(in port.Input) ID
	// Draw рисует состояние.
	Draw(r port.Renderer)
}

// Machine — переключатель состояний.
type Machine struct {
	states  map[ID]State
	current State
}

// NewMachine собирает машину из состояний и входит в начальное.
func NewMachine(initial ID, states ...State) (*Machine, error) {
	m := &Machine{states: make(map[ID]State, len(states))}
	for _, s := range states {
		if _, dup := m.states[s.ID()]; dup {
			return nil, fmt.Errorf("состояние %q зарегистрировано дважды", s.ID())
		}
		m.states[s.ID()] = s
	}
	start, ok := m.states[initial]
	if !ok {
		return nil, fmt.Errorf("начальное состояние %q не зарегистрировано", initial)
	}
	m.current = start
	m.current.Enter(None)
	return m, nil
}

// Current возвращает имя текущего состояния.
func (m *Machine) Current() ID {
	if m.current == nil {
		return None
	}
	return m.current.ID()
}

// Update обсчитывает такт и при необходимости выполняет переход.
// Возвращает true, если игра просит завершиться.
func (m *Machine) Update(in port.Input) (bool, error) {
	if m.current == nil {
		return false, fmt.Errorf("машина состояний не инициализирована")
	}
	next := m.current.Update(in)
	if next == None || next == m.current.ID() {
		return false, nil
	}
	if next == Quit {
		return true, nil
	}
	target, ok := m.states[next]
	if !ok {
		return false, fmt.Errorf("переход в незарегистрированное состояние %q", next)
	}
	prev := m.current.ID()
	m.current = target
	m.current.Enter(prev)
	return false, nil
}

// Draw рисует текущее состояние.
func (m *Machine) Draw(r port.Renderer) {
	if m.current != nil {
		m.current.Draw(r)
	}
}
