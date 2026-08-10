// Package game — сердце ремейка: состояние игрового мира и правила,
// по которым оно меняется каждый такт.
//
// Физика здесь намеренно целочисленная, как в оригинале: Дэйв двигается ровно
// на два пикселя за такт при тридцати тактах в секунду. Соблазн переписать всё
// на дробные скорости велик, но тогда пропадёт то самое ощущение — прыжок
// перестанет попадать в тайлы, а знакомые с детства перелёты через шипы
// начнут срываться.
package game

// Direction — куда смотрит Дэйв.
type Direction int

// Направления взгляда.
const (
	DirLeft  Direction = -1
	DirNone  Direction = 0
	DirRight Direction = 1
)

// Intent — намерения игрока за этот такт.
//
// Домен принципиально не знает ни про клавиатуру, ни про геймпад: ему
// сообщают, что игрок «хочет вправо», а откуда это взялось — не его дело.
type Intent struct {
	Left    bool
	Right   bool
	Up      bool
	Down    bool
	Jump    bool
	Fire    bool
	Jetpack bool
}

// Player — Дэйв собственной персоной.
type Player struct {
	// X, Y — положение спрайта в игровых пикселях.
	X, Y int

	// LastDir — куда он смотрел в последний раз; по этому рисуется спрайт
	// и в эту сторону летит пуля.
	LastDir Direction

	// OnGround — стоит ли на твёрдом.
	OnGround bool
	// Jumping — идёт ли прыжок, и сколько тактов ему осталось.
	Jumping   bool
	JumpTimer int

	// CanClimb — есть ли под руками дерево или звезда.
	CanClimb bool
	// Climbing — лезет ли прямо сейчас.
	Climbing bool

	// Jetpack — включён ли ранец, и сколько в нём топлива.
	Jetpack      bool
	JetpackFuel  int
	jetpackDelay int

	// HasGun, HasTrophy — что уже подобрано.
	HasGun    bool
	HasTrophy bool

	// DeadTimer тикает вниз, пока играется анимация гибели.
	DeadTimer int

	// AnimTick растёт при каждом шаге и крутит анимацию ходьбы.
	AnimTick int
}

// Alive сообщает, жив ли Дэйв прямо сейчас.
func (p *Player) Alive() bool { return p.DeadTimer == 0 }

// Kill запускает анимацию гибели, если она ещё не идёт.
func (p *Player) Kill(ticks int) {
	if p.DeadTimer == 0 {
		p.DeadTimer = ticks
		p.Jetpack = false
		p.Jumping = false
		p.JumpTimer = 0
	}
}
