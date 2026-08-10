package sprites

import (
	"testing"

	"github.com/shpaker/dddave/internal/domain/game"
)

func TestDaveFrameByState(t *testing.T) {
	s := Default()

	tests := []struct {
		name   string
		player game.Player
		want   int
	}{
		{"стоит", game.Player{OnGround: true, LastDir: game.DirNone}, 56},
		{"идёт вправо", game.Player{OnGround: true, LastDir: game.DirRight}, 53},
		{"идёт влево", game.Player{OnGround: true, LastDir: game.DirLeft}, 57},
		{"прыгает вправо", game.Player{Jumping: true, LastDir: game.DirRight}, 67},
		{"прыгает влево", game.Player{Jumping: true, LastDir: game.DirLeft}, 68},
		{"падает", game.Player{OnGround: false, LastDir: game.DirRight}, 67},
		{"на джетпаке вправо", game.Player{Jetpack: true, LastDir: game.DirRight}, 77},
		{"на джетпаке влево", game.Player{Jetpack: true, LastDir: game.DirLeft}, 80},
		{"лезет", game.Player{Climbing: true, OnGround: true}, 71},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := tc.player
			if got := s.DaveFrame(&p, 0); got != tc.want {
				t.Errorf("кадр = %d, ожидали %d", got, tc.want)
			}
		})
	}
}

// Порядок проверок важен: гибель перекрывает всё остальное.
func TestDeathOverridesEverything(t *testing.T) {
	s := Default()
	p := game.Player{OnGround: true, LastDir: game.DirRight, Jetpack: true}
	p.Kill(30)

	got := s.DaveFrame(&p, 0)
	if got != 129 {
		t.Errorf("гибнущий Дэйв нарисован кадром %d, ожидали 129", got)
	}
}

func TestWalkCyclesThroughFrames(t *testing.T) {
	s := Default()
	seen := map[int]bool{}
	for tick := 0; tick < 45; tick++ {
		p := game.Player{OnGround: true, LastDir: game.DirRight, AnimTick: tick}
		seen[s.DaveFrame(&p, 0)] = true
	}
	for _, want := range []int{53, 54, 55} {
		if !seen[want] {
			t.Errorf("кадр ходьбы %d так и не показался", want)
		}
	}
	if len(seen) != 3 {
		t.Errorf("кадров ходьбы %d, ожидали ровно 3: %v", len(seen), seen)
	}
}

func TestBulletFrames(t *testing.T) {
	s := Default()
	if got := s.BulletFrame(game.DirRight, false); got != 127 {
		t.Errorf("пуля вправо = %d, ожидали 127", got)
	}
	if got := s.BulletFrame(game.DirLeft, false); got != 128 {
		t.Errorf("пуля влево = %d, ожидали 128", got)
	}
	if got := s.BulletFrame(game.DirLeft, true); got != 124 {
		t.Errorf("пуля монстра влево = %d, ожидали 124", got)
	}
}

// Пустая серия кадров не должна ронять игру — только рисовать нулевой тайл.
func TestEmptyFramesAreSafe(t *testing.T) {
	s := &Set{}
	p := game.Player{OnGround: true, LastDir: game.DirRight}
	if got := s.DaveFrame(&p, 0); got != 0 {
		t.Errorf("на пустой таблице ожидали 0, получили %d", got)
	}
}
