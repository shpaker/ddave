package game

import (
	"testing"

	"github.com/shpaker/dddave/internal/domain/level"
)

func TestJetpackLifts(t *testing.T) {
	s := newSession(t, world(t, nil), 32, 128)
	s.Player.JetpackFuel = 100

	// Включаем ранец и летим вверх.
	s.Step(Intent{Jetpack: true})
	if !s.Player.Jetpack {
		t.Fatal("ранец не включился")
	}
	startY := s.Player.Y
	for i := 0; i < 20; i++ {
		s.Step(Intent{Jump: true})
	}
	if s.Player.Y >= startY {
		t.Errorf("на ранце не поднялись: было %d, стало %d", startY, s.Player.Y)
	}
}

func TestJetpackBurnsFuel(t *testing.T) {
	s := newSession(t, world(t, nil), 32, 128)
	s.Player.JetpackFuel = 10

	s.Step(Intent{Jetpack: true})
	for i := 0; i < 20; i++ {
		s.Step(Intent{})
	}
	if s.Player.JetpackFuel != 0 {
		t.Errorf("топлива осталось %d, ожидали 0", s.Player.JetpackFuel)
	}
	if s.Player.Jetpack {
		t.Error("на пустом баке ранец должен выключиться сам")
	}
}

// Топливо тратится только при включённом ранце — иначе бак пустел бы,
// пока Дэйв просто идёт пешком.
func TestJetpackKeepsFuelWhenOff(t *testing.T) {
	s := newSession(t, world(t, nil), 32, 128)
	s.Player.JetpackFuel = 50

	for i := 0; i < 30; i++ {
		s.Step(Intent{Right: true})
	}
	if s.Player.JetpackFuel != 50 {
		t.Errorf("выключенный ранец сжёг %d топлива", 50-s.Player.JetpackFuel)
	}
}

// Кнопка ранца не должна щёлкать по нескольку раз за одно нажатие.
func TestJetpackToggleHasDelay(t *testing.T) {
	s := newSession(t, world(t, nil), 32, 128)
	s.Player.JetpackFuel = 200

	s.Step(Intent{Jetpack: true})
	if !s.Player.Jetpack {
		t.Fatal("ранец не включился")
	}
	// Сразу же пытаемся выключить — не должно сработать из-за паузы.
	s.Step(Intent{Jetpack: true})
	if !s.Player.Jetpack {
		t.Error("ранец выключился мгновенно, пауза не работает")
	}
	// А после паузы — должно.
	for i := 0; i < 12; i++ {
		s.Step(Intent{})
	}
	s.Step(Intent{Jetpack: true})
	if s.Player.Jetpack {
		t.Error("после паузы ранец должен выключаться")
	}
}

func TestGunFiresOneBullet(t *testing.T) {
	s := newSession(t, world(t, nil), 32, 128)
	s.Player.HasGun = true
	s.Player.LastDir = DirRight

	s.Step(Intent{Fire: true})
	if !s.Bullet.Active {
		t.Fatal("пуля не вылетела")
	}
	if s.Bullet.Dir != DirRight {
		t.Errorf("пуля летит в сторону %d, а Дэйв смотрит вправо", s.Bullet.Dir)
	}

	// Пока пуля в воздухе, вторая не появляется — на экране всегда одна.
	x := s.Bullet.X
	s.Step(Intent{Fire: true})
	if s.Bullet.X == x {
		t.Error("пуля не полетела дальше")
	}
	if s.Bullet.X < x {
		t.Error("вторая пуля перебила первую, а должна быть одна")
	}
}

func TestNoGunNoBullet(t *testing.T) {
	s := newSession(t, world(t, nil), 32, 128)
	s.Player.HasGun = false

	s.Step(Intent{Fire: true})
	if s.Bullet.Active {
		t.Error("без пистолета стрелять нечем")
	}
}

func TestBulletStopsAtWall(t *testing.T) {
	lv := world(t, func(set func(x, y int, id level.TileID)) {
		for y := 0; y < 10; y++ {
			set(6, y, 17)
		}
	})
	s := newSession(t, lv, 32, 128)
	s.Player.HasGun = true
	s.Player.LastDir = DirRight
	s.ViewWidth = 320

	s.Step(Intent{Fire: true})
	for i := 0; i < 40 && s.Bullet.Active; i++ {
		s.Step(Intent{})
	}
	if s.Bullet.Active {
		t.Error("пуля не погасла, врезавшись в стену")
	}
}

func TestBulletDiesOffScreen(t *testing.T) {
	s := newSession(t, world(t, nil), 32, 128)
	s.Player.HasGun = true
	s.Player.LastDir = DirRight
	s.ViewWidth = 320
	s.CameraX = 0

	s.Step(Intent{Fire: true})
	for i := 0; i < 200 && s.Bullet.Active; i++ {
		s.Step(Intent{})
	}
	if s.Bullet.Active {
		t.Error("улетевшая за экран пуля должна гаснуть")
	}
}
