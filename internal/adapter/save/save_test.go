package save

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save.txt")
	want := State{Level: 4, Score: 12345, Lives: 2}

	if err := Save(path, want); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, found, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !found {
		t.Fatal("сейв не найден сразу после записи")
	}
	if got != want {
		t.Errorf("прочитали %+v, писали %+v", got, want)
	}
}

// Сейв должен читаться человеком — это его половина смысла.
func TestSaveIsHumanReadable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save.txt")
	if err := Save(path, State{Level: 2, Score: 500, Lives: 3}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	body := string(data)
	for _, want := range []string{"level = 2", "score = 500", "lives = 3"} {
		if !strings.Contains(body, want) {
			t.Errorf("в сейве нет строки %q:\n%s", want, body)
		}
	}
}

func TestLoadMissingFileIsNotAnError(t *testing.T) {
	_, found, err := Load(filepath.Join(t.TempDir(), "нет-такого.txt"))
	if err != nil {
		t.Errorf("отсутствие сейва не должно быть ошибкой: %v", err)
	}
	if found {
		t.Error("несуществующий сейв не может быть найден")
	}
}

// Сейв правится руками, поэтому в нём может оказаться что угодно.
func TestLoadSurvivesGarbage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save.txt")
	body := "# коммент\nполная чушь\nlevel = не число\nscore = 700\n\nlives=1\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	got, found, err := Load(path)
	if err != nil || !found {
		t.Fatalf("Load: found=%v err=%v", found, err)
	}
	if got.Score != 700 || got.Lives != 1 {
		t.Errorf("из мусора вытащили %+v, ожидали score=700 lives=1", got)
	}
}

func TestValidRejectsNonsense(t *testing.T) {
	tests := []struct {
		name  string
		state State
		want  bool
	}{
		{"нормальный", State{Level: 3, Score: 100, Lives: 2}, true},
		{"уровень за пределами", State{Level: 99, Score: 0, Lives: 1}, false},
		{"отрицательный уровень", State{Level: -1, Lives: 1}, false},
		{"нет жизней", State{Level: 0, Lives: 0}, false},
		{"отрицательный счёт", State{Level: 0, Score: -5, Lives: 1}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.state.Valid(10); got != tc.want {
				t.Errorf("Valid() = %v, хотели %v", got, tc.want)
			}
		})
	}
}

func TestClear(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save.txt")
	if err := Save(path, State{Level: 1, Lives: 1}); err != nil {
		t.Fatal(err)
	}
	if err := Clear(path); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	if _, found, _ := Load(path); found {
		t.Error("после Clear сейв всё ещё на месте")
	}
	// Повторное удаление не должно быть ошибкой.
	if err := Clear(path); err != nil {
		t.Errorf("повторный Clear: %v", err)
	}
}
