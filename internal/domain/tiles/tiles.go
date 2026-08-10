// Package tiles хранит таблицу свойств тайлов.
//
// Главная идея: в коде игры не должно быть ни одного номера тайла. Код
// спрашивает «сквозь это можно пройти?», а не «а не семнадцатый ли это тайл?».
// Благодаря этому уровни и правила можно перекраивать, не трогая ни строчки
// логики — и заодно становится видно, что игра целиком описывается парой
// десятков чисел в текстовом файле.
package tiles

// Kind — что делает подбираемый предмет.
type Kind string

// Виды подбираемых предметов.
const (
	KindScore   Kind = "score"
	KindTrophy  Kind = "trophy"
	KindJetpack Kind = "jetpack"
	KindGun     Kind = "gun"
)

// Pickup — описание подбираемого предмета.
type Pickup struct {
	Tile  int    `toml:"tile"`
	Kind  Kind   `toml:"kind"`
	Score int    `toml:"score"`
	Name  string `toml:"name"`
}

// Animation — анимированный тайл: с какого кадра начинается и сколько их.
type Animation struct {
	First  int    `toml:"first"`
	Frames int    `toml:"frames"`
	Name   string `toml:"name"`
}

// Table — свойства всех тайлов игры.
type Table struct {
	Solid     []int       `toml:"solid"`
	Deadly    []int       `toml:"deadly"`
	Climbable []int       `toml:"climbable"`
	Door      int         `toml:"door"`
	Pickup    []Pickup    `toml:"pickup"`
	Animation []Animation `toml:"animation"`

	// Заранее разложенные множества — чтобы физика не бегала по срезам
	// на каждой из восьми точек коллизии каждый такт.
	solid     map[int]bool
	deadly    map[int]bool
	climbable map[int]bool
	pickup    map[int]Pickup
	animFirst map[int]Animation
}

// Prepare разворачивает списки в множества. Вызывается после загрузки конфига.
func (t *Table) Prepare() {
	t.solid = toSet(t.Solid)
	t.deadly = toSet(t.Deadly)
	t.climbable = toSet(t.Climbable)

	t.pickup = make(map[int]Pickup, len(t.Pickup))
	for _, p := range t.Pickup {
		t.pickup[p.Tile] = p
	}

	t.animFirst = make(map[int]Animation, len(t.Animation))
	for _, a := range t.Animation {
		t.animFirst[a.First] = a
	}
}

func toSet(list []int) map[int]bool {
	m := make(map[int]bool, len(list))
	for _, v := range list {
		m[v] = true
	}
	return m
}

// IsSolid сообщает, что сквозь тайл нельзя пройти.
func (t *Table) IsSolid(id int) bool { return t.solid[id] }

// IsDeadly сообщает, что тайл убивает Дэйва.
func (t *Table) IsDeadly(id int) bool { return t.deadly[id] }

// IsClimbable сообщает, что по тайлу можно лазать.
func (t *Table) IsClimbable(id int) bool { return t.climbable[id] }

// IsDoor сообщает, что это дверь-выход.
func (t *Table) IsDoor(id int) bool { return id == t.Door }

// PickupAt возвращает описание предмета, если в этом тайле есть что подобрать.
func (t *Table) PickupAt(id int) (Pickup, bool) {
	p, ok := t.pickup[id]
	return p, ok
}

// AnimatedTile возвращает номер кадра анимации для тайла id в такт tick.
//
// Анимация задаётся началом и длиной серии: тайл 6 с четырьмя кадрами
// означает, что огонь перебирает тайлы 6, 7, 8, 9 и снова 6. Анимируется
// только сам первый кадр серии — если на карте лежит тайл 7, он так и
// останется семёркой.
//
// salt — номер колонки на экране. Он сдвигает фазу у соседних тайлов, и
// благодаря этому ряд огня не мигает одним куском, а будто волнуется.
// Приём копеечный, а оживляет картинку неожиданно сильно.
func (t *Table) AnimatedTile(id, tick, salt int) int {
	a, ok := t.animFirst[id]
	if !ok || a.Frames <= 1 {
		return id
	}
	return id + (salt+tick/animTicksPerFrame)%a.Frames
}

// animTicksPerFrame — сколько тактов держится один кадр анимации фона.
// В оригинале это пять тактов при тридцати тактах в секунду.
const animTicksPerFrame = 5

// Default возвращает таблицу с настройками оригинала.
//
// Нужна для тестов и на случай, если файл конфига не нашёлся: игра должна
// оставаться проходимой, а не превращаться в поле без стен.
func Default() *Table {
	t := &Table{
		Solid:     []int{1, 3, 5, 15, 16, 17, 18, 19, 21, 22, 23, 24, 29, 30},
		Deadly:    []int{6, 25, 36},
		Climbable: []int{33, 34, 35, 41},
		Door:      2,
		Pickup: []Pickup{
			{Tile: 4, Kind: KindJetpack, Name: "jetpack"},
			{Tile: 10, Kind: KindTrophy, Score: 1000, Name: "trophy"},
			{Tile: 20, Kind: KindGun, Name: "gun"},
			{Tile: 47, Kind: KindScore, Score: 100, Name: "blue diamond"},
			{Tile: 48, Kind: KindScore, Score: 50, Name: "purple ball"},
			{Tile: 49, Kind: KindScore, Score: 150, Name: "red diamond"},
			{Tile: 50, Kind: KindScore, Score: 300, Name: "crown"},
			{Tile: 51, Kind: KindScore, Score: 200, Name: "ring"},
			{Tile: 52, Kind: KindScore, Score: 500, Name: "wand"},
		},
		Animation: []Animation{
			{First: 6, Frames: 4, Name: "fire"},
			{First: 10, Frames: 5, Name: "trophy"},
			{First: 25, Frames: 4, Name: "water"},
			{First: 36, Frames: 5, Name: "weed"},
		},
	}
	t.Prepare()
	return t
}
