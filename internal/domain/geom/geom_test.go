package geom

import "testing"

func TestRectOverlaps(t *testing.T) {
	tests := []struct {
		name string
		a, b Rect
		want bool
	}{
		{"полное пересечение", Rect{0, 0, 10, 10}, Rect{5, 5, 10, 10}, true},
		{"нет пересечения", Rect{0, 0, 10, 10}, Rect{20, 20, 5, 5}, false},
		{"касание границей не считается", Rect{0, 0, 10, 10}, Rect{10, 0, 10, 10}, false},
		{"стоит ровно на полу", Rect{0, 0, 16, 16}, Rect{0, 16, 16, 16}, false},
		{"утонул в полу на пиксель", Rect{0, 1, 16, 16}, Rect{0, 16, 16, 16}, true},
		{"вложенный", Rect{0, 0, 100, 100}, Rect{10, 10, 5, 5}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.a.Overlaps(tc.b); got != tc.want {
				t.Errorf("Overlaps() = %v, хотели %v", got, tc.want)
			}
			// Пересечение симметрично — проверим и обратный порядок.
			if got := tc.b.Overlaps(tc.a); got != tc.want {
				t.Errorf("обратный Overlaps() = %v, хотели %v", got, tc.want)
			}
		})
	}
}

func TestRectContains(t *testing.T) {
	r := Rect{10, 10, 10, 10}
	if !r.Contains(Vec{10, 10}) {
		t.Error("верхний левый угол должен принадлежать прямоугольнику")
	}
	if r.Contains(Vec{20, 15}) {
		t.Error("правая граница не должна принадлежать прямоугольнику")
	}
	if r.Contains(Vec{15, 20}) {
		t.Error("нижняя граница не должна принадлежать прямоугольнику")
	}
}

func TestRectInflate(t *testing.T) {
	// Из спрайта 20x16 делаем хитбокс поуже — классический приём,
	// чтобы персонаж не цеплялся плечами за края проходов.
	sprite := Rect{X: 100, Y: 50, W: 20, H: 16}
	hitbox := sprite.Inflate(-3, 0)
	want := Rect{X: 103, Y: 50, W: 14, H: 16}
	if hitbox != want {
		t.Errorf("Inflate() = %+v, хотели %+v", hitbox, want)
	}
}

func TestVecArithmetic(t *testing.T) {
	a, b := Vec{3, 4}, Vec{1, 2}
	if got := a.Add(b); got != (Vec{4, 6}) {
		t.Errorf("Add() = %+v", got)
	}
	if got := a.Sub(b); got != (Vec{2, 2}) {
		t.Errorf("Sub() = %+v", got)
	}
	if got := a.Scale(2); got != (Vec{6, 8}) {
		t.Errorf("Scale() = %+v", got)
	}
}

func TestClamp(t *testing.T) {
	if got := Clamp(5, 0, 3); got != 3 {
		t.Errorf("Clamp(5,0,3) = %v", got)
	}
	if got := Clamp(-5, 0, 3); got != 0 {
		t.Errorf("Clamp(-5,0,3) = %v", got)
	}
	if got := ClampInt(2, 0, 3); got != 2 {
		t.Errorf("ClampInt(2,0,3) = %v", got)
	}
}

func TestRectHelpers(t *testing.T) {
	r := Rect{X: 10, Y: 20, W: 30, H: 40}
	if r.Right() != 40 || r.Bottom() != 60 {
		t.Errorf("границы: right=%v bottom=%v", r.Right(), r.Bottom())
	}
	if r.Center() != (Vec{25, 40}) {
		t.Errorf("Center() = %+v", r.Center())
	}
	if got := r.Moved(Vec{1, -1}); got.X != 11 || got.Y != 19 {
		t.Errorf("Moved() = %+v", got)
	}
	if got := r.MovedTo(Vec{0, 0}); got.X != 0 || got.W != 30 {
		t.Errorf("MovedTo() = %+v", got)
	}
}
