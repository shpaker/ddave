// Package port описывает границы приложения: интерфейсы, через которые
// игровая логика общается с внешним миром.
//
// Смысл в том, что логика умеет «нарисовать прямоугольник» и «спросить, зажата
// ли кнопка вправо», ничего не зная про Ebitengine. Движок появляется только в
// слое infra, и заменить его можно, не трогая ни строчки правил игры.
package port

// Color — цвет в формате RGBA без премультипликации.
//
// Свой тип, а не image/color, взят намеренно: так слои логики не тянут за
// собой ни одного пакета работы с изображениями.
type Color struct {
	R, G, B, A uint8
}

// RGB собирает непрозрачный цвет.
func RGB(r, g, b uint8) Color { return Color{R: r, G: g, B: b, A: 255} }

// Renderer — порт вывода картинки.
//
// Координаты — игровые пиксели логического экрана 320x200. Куда и с каким
// масштабом это ляжет на реальный монитор, решает infra.
type Renderer interface {
	// Fill заливает весь экран цветом.
	Fill(c Color)
	// FillRect рисует сплошной прямоугольник — основа блокаута и дебаг-оверлея.
	FillRect(x, y, w, h int, c Color)
	// StrokeRect рисует рамку толщиной в пиксель.
	StrokeRect(x, y, w, h int, c Color)
	// DrawTile рисует тайл tile из текущего тайлсета в точку (x, y).
	// flipX отражает тайл по горизонтали — так Дэйв разворачивается.
	DrawTile(tile int, x, y int, flipX bool)
	// DrawText печатает строку шрифтом игры.
	DrawText(x, y int, s string, c Color)
	// TileSize сообщает размеры тайла tile в пикселях.
	// Нужен, потому что тайлы в оригинале разного размера.
	TileSize(tile int) (w, h int)
	// SetClip ограничивает вывод прямоугольником. Пустой прямоугольник снимает
	// ограничение. Используется, чтобы уровень не залезал на статус-бар.
	SetClip(x, y, w, h int)
}

// Action — логическое игровое действие.
//
// Логика оперирует действиями, а не клавишами: перебиндить управление или
// добавить геймпад можно будет, не трогая правила игры.
type Action int

// Полный список действий игры.
const (
	ActionLeft Action = iota
	ActionRight
	ActionUp
	ActionDown
	ActionJump
	ActionFire
	ActionJetpack
	ActionConfirm
	ActionQuit
	ActionToggleVideoMode
	ActionToggleDebug
	ActionToggleCamera
)

// Input — порт ввода.
type Input interface {
	// Held сообщает, удерживается ли действие прямо сейчас.
	Held(a Action) bool
	// JustPressed сообщает, что действие нажали именно в этом такте.
	JustPressed(a Action) bool
}

// Sound — порт звука.
type Sound interface {
	// Play проигрывает звук по имени из assets/sounds.
	Play(name string)
}
