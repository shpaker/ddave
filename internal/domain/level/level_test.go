package level

import (
	"testing"

	"github.com/shpaker/dddave/internal/domain/geom"
)

func newTestLevel(t *testing.T) *Level {
	t.Helper()
	tiles := make([]TileID, Width*Height)
	l, err := New(0, tiles)
	if err != nil {
		t.Fatalf("New() ошибка: %v", err)
	}
	return l
}

func TestNewRejectsWrongSize(t *testing.T) {
	if _, err := New(0, make([]TileID, 10)); err == nil {
		t.Fatal("уровень неверного размера должен отвергаться")
	}
	if _, err := New(0, make([]TileID, Width*Height)); err != nil {
		t.Fatalf("корректный уровень отвергнут: %v", err)
	}
}

func TestTileOutOfBoundsIsEmpty(t *testing.T) {
	l := newTestLevel(t)
	l.SetTile(0, 0, 5)

	if got := l.Tile(0, 0); got != 5 {
		t.Errorf("Tile(0,0) = %d, хотели 5", got)
	}
	// За краем мира — всегда пустота, без паники.
	for _, c := range [][2]int{{-1, 0}, {0, -1}, {Width, 0}, {0, Height}} {
		if got := l.Tile(c[0], c[1]); got != 0 {
			t.Errorf("Tile(%d,%d) = %d, за границей хотели 0", c[0], c[1], got)
		}
	}
	// Запись за границу не должна ничего ломать.
	l.SetTile(-5, -5, 9)
	l.SetTile(Width+5, 0, 9)
}

func TestTilesReturnsCopy(t *testing.T) {
	l := newTestLevel(t)
	l.SetTile(3, 3, 7)

	snapshot := l.Tiles()
	snapshot[3*Width+3] = 99

	if l.Tile(3, 3) != 7 {
		t.Error("Tiles() должен возвращать копию, а не внутренний массив")
	}
}

func TestTileGeometry(t *testing.T) {
	if PixelWidth() != 1600 || PixelHeight() != 160 {
		t.Errorf("размер уровня в пикселях: %dx%d", PixelWidth(), PixelHeight())
	}
	r := TileRect(2, 3)
	want := geom.Rect{X: 32, Y: 48, W: 16, H: 16}
	if r != want {
		t.Errorf("TileRect(2,3) = %+v, хотели %+v", r, want)
	}
	tx, ty := TileAt(geom.Vec{X: 33, Y: 49})
	if tx != 2 || ty != 3 {
		t.Errorf("TileAt() = (%d,%d), хотели (2,3)", tx, ty)
	}
}

func TestPathLoops(t *testing.T) {
	l := newTestLevel(t)
	l.Path = []PathStep{{DX: 1}, {DX: 2}, {DX: 3}}

	if got := l.StepAt(4); got.DX != 2 {
		t.Errorf("StepAt(4).DX = %d, маршрут должен закольцовываться", got.DX)
	}

	empty := newTestLevel(t)
	if got := empty.StepAt(0); got != (PathStep{}) {
		t.Error("пустой маршрут должен давать нулевой шаг, а не панику")
	}
}

func TestPathEndMarker(t *testing.T) {
	if !(PathStep{DX: PathEnd, DY: 0}).IsEnd() {
		t.Error("шаг с маркером 0xEA должен считаться концом маршрута")
	}
	if (PathStep{DX: 1}).IsEnd() {
		t.Error("обычный шаг не должен считаться концом маршрута")
	}
}
