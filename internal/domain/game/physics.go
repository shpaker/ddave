package game

import (
	"github.com/shpaker/dddave/internal/domain/level"
	"github.com/shpaker/dddave/internal/domain/tiles"
)

// Physics — числа, из которых складывается ощущение от управления.
//
// Все значения — в пикселях за такт при тридцати тактах в секунду. Именно так
// считал оригинал, и именно поэтому здесь целые числа, а не дробные скорости.
type Physics struct {
	// WalkSpeed — на сколько пикселей Дэйв смещается за такт ходьбы.
	WalkSpeed int
	// ClimbSpeed — скорость лазания по деревьям.
	ClimbSpeed int
	// FallSpeed — скорость падения.
	FallSpeed int
	// JetpackSpeed — скорость полёта на ранце.
	JetpackSpeed int

	// JumpTicks — сколько тактов длится прыжок целиком.
	JumpTicks int
	// JumpFastAbove — пока таймер прыжка больше этого значения,
	// Дэйв поднимается на полную скорость.
	JumpFastAbove int
	// JumpSlowFrom, JumpSlowTo — на этом отрезке таймера подъём замедляется
	// вдвое, отчего в верхней точке Дэйв будто на мгновение зависает.
	JumpSlowFrom int
	JumpSlowTo   int

	// JetpackDelay — пауза между переключениями ранца, чтобы он не
	// щёлкал по десять раз за нажатие.
	JetpackDelay int
	// JetpackFuel — сколько тактов работы даёт подобранный ранец.
	JetpackFuel int
	// DeathTicks — сколько тактов длится анимация гибели.
	DeathTicks int

	// BulletSpeed, MonsterBulletSpeed — скорости снарядов.
	BulletSpeed        int
	MonsterBulletSpeed int

	// Hitbox — точки, которыми Дэйв щупает мир. Смещения от левого верхнего
	// угла спрайта. Их восемь, ровно как в оригинале.
	Hitbox Hitbox
}

// Hitbox — восемь точек, которыми персонаж проверяет столкновения.
//
// Почему точки, а не прямоугольник: на 8086 проверить восемь клеток было
// заметно дешевле, чем честно пересекать прямоугольники, а результат для
// тайловой игры получается неотличимый. Заодно это позволяет сделать хитбокс
// уже спрайта, чтобы Дэйв не цеплялся плечами за проходы.
type Hitbox struct {
	// TopLeft, TopRight — щупают потолок.
	TopLeftX, TopLeftY   int
	TopRightX, TopRightY int
	// RightUpper, RightLower — щупают стену справа.
	RightUpperX, RightUpperY int
	RightLowerX, RightLowerY int
	// BottomRight, BottomLeft — щупают пол.
	BottomRightX, BottomRightY int
	BottomLeftX, BottomLeftY   int
	// LeftLower, LeftUpper — щупают стену слева.
	LeftLowerX, LeftLowerY int
	LeftUpperX, LeftUpperY int

	// CenterX, CenterY — точка, по которой определяется «где Дэйв стоит»
	// для лазания и прочих проверок клетки.
	CenterX, CenterY int
	// FootX, FootY — точка чуть ниже ног: по ней проверяется опора.
	FootX, FootY int
}

// DefaultPhysics возвращает настройки оригинала.
func DefaultPhysics() Physics {
	return Physics{
		WalkSpeed:          2,
		ClimbSpeed:         2,
		FallSpeed:          2,
		JetpackSpeed:       2,
		JumpTicks:          30,
		JumpFastAbove:      16,
		JumpSlowFrom:       12,
		JumpSlowTo:         15,
		JetpackDelay:       10,
		JetpackFuel:        255,
		DeathTicks:         30,
		BulletSpeed:        4,
		MonsterBulletSpeed: 4,
		Hitbox: Hitbox{
			TopLeftX: 4, TopLeftY: -1,
			TopRightX: 10, TopRightY: -1,
			RightUpperX: 11, RightUpperY: 4,
			RightLowerX: 11, RightLowerY: 12,
			BottomRightX: 10, BottomRightY: 16,
			BottomLeftX: 4, BottomLeftY: 16,
			LeftLowerX: 3, LeftLowerY: 12,
			LeftUpperX: 3, LeftUpperY: 4,
			CenterX: 6, CenterY: 8,
			FootX: 4, FootY: 17,
		},
	}
}

// Contact — что Дэйв нащупал вокруг себя в этот такт.
type Contact struct {
	// Свободна ли каждая из восьми точек.
	TopLeft, TopRight       bool
	RightUpper, RightLower  bool
	BottomRight, BottomLeft bool
	LeftLower, LeftUpper    bool
}

// CanGoUp сообщает, свободно ли над головой.
func (c Contact) CanGoUp() bool { return c.TopLeft && c.TopRight }

// CanGoRight сообщает, свободно ли справа.
func (c Contact) CanGoRight() bool { return c.RightUpper && c.RightLower }

// CanGoLeft сообщает, свободно ли слева.
func (c Contact) CanGoLeft() bool { return c.LeftLower && c.LeftUpper }

// CanGoDown сообщает, свободно ли под ногами.
func (c Contact) CanGoDown() bool { return c.BottomRight && c.BottomLeft }

// Probe — результат ощупывания одной точки.
type Probe struct {
	// Clear — можно ли туда пройти.
	Clear bool
	// Deadly — убивает ли эта клетка.
	Deadly bool
	// Door — не дверь ли это.
	Door bool
	// PickupX, PickupY — координаты клетки с предметом, если он там есть.
	PickupX, PickupY int
	// HasPickup — есть ли там что подобрать.
	HasPickup bool
}

// probe ощупывает одну точку мира в игровых пикселях.
func probe(lv *level.Level, tab *tiles.Table, px, py int) Probe {
	tx, ty := px/level.TileSize, py/level.TileSize
	// За краем мира — пусто и безопасно. Это упрощает физику: не надо
	// на каждом шаге проверять выход за границу.
	if tx < 0 || tx >= level.Width || ty < 0 || ty >= level.Height {
		return Probe{Clear: true}
	}
	id := int(lv.Tile(tx, ty))

	p := Probe{Clear: !tab.IsSolid(id)}
	if tab.IsDeadly(id) {
		p.Deadly = true
	}
	if tab.IsDoor(id) {
		p.Door = true
	}
	if _, ok := tab.PickupAt(id); ok {
		p.HasPickup = true
		p.PickupX, p.PickupY = tx, ty
	}
	return p
}

// Sense ощупывает мир вокруг Дэйва и заодно сообщает, что он задел.
//
// Возвращает контакты, а также найденные дверь, смертельную клетку и предмет.
func Sense(p *Player, lv *level.Level, tab *tiles.Table, h Hitbox) (Contact, Probe) {
	points := [8][2]int{
		{h.TopLeftX, h.TopLeftY},
		{h.TopRightX, h.TopRightY},
		{h.RightUpperX, h.RightUpperY},
		{h.RightLowerX, h.RightLowerY},
		{h.BottomRightX, h.BottomRightY},
		{h.BottomLeftX, h.BottomLeftY},
		{h.LeftLowerX, h.LeftLowerY},
		{h.LeftUpperX, h.LeftUpperY},
	}

	var clear [8]bool
	var found Probe
	for i, off := range points {
		pr := probe(lv, tab, p.X+off[0], p.Y+off[1])
		clear[i] = pr.Clear
		if pr.Deadly {
			found.Deadly = true
		}
		if pr.Door {
			found.Door = true
		}
		if pr.HasPickup {
			found.HasPickup = true
			found.PickupX, found.PickupY = pr.PickupX, pr.PickupY
		}
	}

	return Contact{
		TopLeft: clear[0], TopRight: clear[1],
		RightUpper: clear[2], RightLower: clear[3],
		BottomRight: clear[4], BottomLeft: clear[5],
		LeftLower: clear[6], LeftUpper: clear[7],
	}, found
}

// CanClimbHere сообщает, есть ли в клетке под центром Дэйва дерево или звезда.
func CanClimbHere(p *Player, lv *level.Level, tab *tiles.Table, h Hitbox) bool {
	tx := (p.X + h.CenterX) / level.TileSize
	ty := (p.Y + h.CenterY) / level.TileSize
	if tx < 0 || tx >= level.Width || ty < 0 || ty >= level.Height {
		return false
	}
	return tab.IsClimbable(int(lv.Tile(tx, ty)))
}

// HasFooting сообщает, есть ли твёрдое прямо под ногами.
//
// Щупаем обе ноги, а не одну: опора под любой из них удерживает Дэйва.
// Так проверка совпадает с той, по которой считается OnGround, и он больше
// не залипает на краю платформы — состояния «не падаю» и «стою на земле»
// теперь означают одно и то же.
func HasFooting(p *Player, lv *level.Level, tab *tiles.Table, h Hitbox) bool {
	left := !probe(lv, tab, p.X+h.FootX, p.Y+h.FootY).Clear
	rightX := p.X + h.BottomRightX
	right := !probe(lv, tab, rightX, p.Y+h.FootY).Clear
	return left || right
}
