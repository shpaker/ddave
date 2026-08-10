// Package geom содержит примитивы геометрии, на которых стоит вся физика игры.
//
// Здесь намеренно нет ничего про отрисовку: домен оперирует «игровыми
// пикселями» оригинала (320x200 логического экрана), а во что они превратятся
// на настоящем мониторе — забота слоя infra.
package geom

// Vec — точка или вектор в игровых пикселях.
//
// Координаты дробные: физика Дэйва считает субпиксельные скорости, а вот
// рисовать мы будем всё равно по целым (пиксель-перфект).
type Vec struct {
	X, Y float64
}

// Add возвращает сумму векторов.
func (v Vec) Add(o Vec) Vec { return Vec{v.X + o.X, v.Y + o.Y} }

// Sub возвращает разность векторов.
func (v Vec) Sub(o Vec) Vec { return Vec{v.X - o.X, v.Y - o.Y} }

// Scale умножает вектор на скаляр.
func (v Vec) Scale(k float64) Vec { return Vec{v.X * k, v.Y * k} }

// Rect — прямоугольник с верхним левым углом в (X, Y).
//
// Именно Rect, а не размер спрайта, определяет столкновения: у Дэйва
// хитбокс уже картинки, иначе он цеплялся бы плечами за проходы.
type Rect struct {
	X, Y, W, H float64
}

// NewRect собирает прямоугольник из позиции и размера.
func NewRect(pos Vec, w, h float64) Rect {
	return Rect{X: pos.X, Y: pos.Y, W: w, H: h}
}

// Right возвращает координату правой границы (не включительно).
func (r Rect) Right() float64 { return r.X + r.W }

// Bottom возвращает координату нижней границы (не включительно).
func (r Rect) Bottom() float64 { return r.Y + r.H }

// Pos возвращает верхний левый угол.
func (r Rect) Pos() Vec { return Vec{r.X, r.Y} }

// Center возвращает центр прямоугольника.
func (r Rect) Center() Vec { return Vec{r.X + r.W/2, r.Y + r.H/2} }

// Moved возвращает копию, сдвинутую на вектор d.
func (r Rect) Moved(d Vec) Rect {
	r.X += d.X
	r.Y += d.Y
	return r
}

// MovedTo возвращает копию с новым верхним левым углом.
func (r Rect) MovedTo(p Vec) Rect {
	r.X, r.Y = p.X, p.Y
	return r
}

// Overlaps сообщает, пересекаются ли прямоугольники.
//
// Касание границами пересечением не считается: иначе Дэйв, аккуратно стоящий
// на полу, считался бы утонувшим в нём.
func (r Rect) Overlaps(o Rect) bool {
	return r.X < o.Right() && o.X < r.Right() &&
		r.Y < o.Bottom() && o.Y < r.Bottom()
}

// Contains сообщает, лежит ли точка внутри прямоугольника.
func (r Rect) Contains(p Vec) bool {
	return p.X >= r.X && p.X < r.Right() && p.Y >= r.Y && p.Y < r.Bottom()
}

// Inflate раздувает прямоугольник на dx/dy в каждую сторону.
// Отрицательные значения сужают — так из спрайта получают хитбокс.
func (r Rect) Inflate(dx, dy float64) Rect {
	return Rect{X: r.X - dx, Y: r.Y - dy, W: r.W + 2*dx, H: r.H + 2*dy}
}

// Clamp зажимает значение v в отрезок [lo, hi].
func Clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// ClampInt зажимает целое значение v в отрезок [lo, hi].
func ClampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
