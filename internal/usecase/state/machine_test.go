package state

import (
	"testing"

	"github.com/shpaker/dddave/internal/port"
)

// fakeState — состояние-пустышка для проверки переходов.
type fakeState struct {
	id      ID
	next    ID
	entered []ID // откуда в него входили
	updates int
	drawn   int
}

func (f *fakeState) ID() ID               { return f.id }
func (f *fakeState) Enter(prev ID)        { f.entered = append(f.entered, prev) }
func (f *fakeState) Update(port.Input) ID { f.updates++; return f.next }
func (f *fakeState) Draw(port.Renderer)   { f.drawn++ }

func TestMachineEntersInitialState(t *testing.T) {
	a := &fakeState{id: Title}
	m, err := NewMachine(Title, a)
	if err != nil {
		t.Fatalf("NewMachine: %v", err)
	}
	if m.Current() != Title {
		t.Errorf("Current() = %q, хотели %q", m.Current(), Title)
	}
	if len(a.entered) != 1 || a.entered[0] != None {
		t.Errorf("Enter при старте вызван неверно: %v", a.entered)
	}
}

func TestMachineTransition(t *testing.T) {
	title := &fakeState{id: Title, next: Playing}
	play := &fakeState{id: Playing}

	m, err := NewMachine(Title, title, play)
	if err != nil {
		t.Fatalf("NewMachine: %v", err)
	}

	quit, err := m.Update(nil)
	if err != nil || quit {
		t.Fatalf("Update: quit=%v err=%v", quit, err)
	}
	if m.Current() != Playing {
		t.Errorf("после перехода Current() = %q", m.Current())
	}
	if len(play.entered) != 1 || play.entered[0] != Title {
		t.Errorf("Enter(prev) получил %v, хотели [title]", play.entered)
	}
}

func TestMachineStaysPut(t *testing.T) {
	for _, next := range []ID{None, Title} {
		title := &fakeState{id: Title, next: next}
		m, _ := NewMachine(Title, title)
		if _, err := m.Update(nil); err != nil {
			t.Fatalf("Update: %v", err)
		}
		if m.Current() != Title {
			t.Errorf("next=%q: состояние не должно было меняться", next)
		}
		if len(title.entered) != 1 {
			t.Errorf("next=%q: Enter не должен вызываться повторно", next)
		}
	}
}

func TestMachineQuit(t *testing.T) {
	title := &fakeState{id: Title, next: Quit}
	m, _ := NewMachine(Title, title)

	quit, err := m.Update(nil)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if !quit {
		t.Error("переход в Quit должен просить завершения игры")
	}
}

func TestMachineErrors(t *testing.T) {
	t.Run("неизвестное начальное состояние", func(t *testing.T) {
		if _, err := NewMachine(Playing, &fakeState{id: Title}); err == nil {
			t.Error("ожидали ошибку")
		}
	})
	t.Run("дубликат состояния", func(t *testing.T) {
		if _, err := NewMachine(Title, &fakeState{id: Title}, &fakeState{id: Title}); err == nil {
			t.Error("ожидали ошибку про дубликат")
		}
	})
	t.Run("переход в незарегистрированное состояние", func(t *testing.T) {
		m, _ := NewMachine(Title, &fakeState{id: Title, next: GameOver})
		if _, err := m.Update(nil); err == nil {
			t.Error("ожидали ошибку про незарегистрированное состояние")
		}
	})
}

func TestMachineDrawsCurrent(t *testing.T) {
	title := &fakeState{id: Title}
	m, _ := NewMachine(Title, title)
	m.Draw(nil)
	if title.drawn != 1 {
		t.Errorf("Draw вызван %d раз, хотели 1", title.drawn)
	}
}
