// Package level описывает игровой уровень: сетку тайлов, стартовые позиции,
// монстров и маршруты, по которым они ходят.
//
// Формат один в один повторяет то, что лежит в оригинальном DAVE.EXE:
// поле 100x10 тайлов по 16x16 пикселей, то есть 1600x160 игровых пикселей —
// ровно пять экранов в ширину при видимой области 320x160.
package level

import (
	"fmt"

	"github.com/shpaker/dddave/internal/domain/geom"
)

// Геометрия уровня, зашитая в оригинал.
const (
	// TileSize — сторона тайла в игровых пикселях.
	TileSize = 16
	// Width — ширина уровня в тайлах.
	Width = 100
	// Height — высота уровня в тайлах.
	Height = 10
	// PathCapacity — сколько шагов маршрута хранится на уровень
	// (256 байт = 128 пар «сдвиг по X, сдвиг по Y»).
	PathCapacity = 128
	// MonsterSlots — сколько монстров может быть на уровне.
	MonsterSlots = 4
)

// TileID — номер тайла в тайлсете. Именно номер, а не «тип»: что означает
// конкретный номер, знает не домен, а таблица свойств из configs/tiles.toml.
type TileID uint8

// PathStep — один шаг маршрута монстра: смещение в пикселях за такт.
//
// В оригинале это пара знаковых байт. Значение 0xEA (то есть -22) служит
// маркером конца маршрута — монстр возвращается к его началу и ходит по кругу.
type PathStep struct {
	DX, DY int8
}

// PathEnd — маркер конца маршрута в оригинальных данных.
const PathEnd int8 = -22

// IsEnd сообщает, что этот шаг — маркер конца маршрута.
func (p PathStep) IsEnd() bool { return p.DX == PathEnd }

// MonsterSpawn — описание монстра, заданное в оригинале для конкретного уровня.
type MonsterSpawn struct {
	Enabled bool
	// Pos — стартовая позиция в игровых пикселях.
	Pos geom.Vec
	// PathOffset — с какого шага маршрута монстр начинает.
	PathOffset int
	// Calmness — «спокойствие»: чем больше, тем реже монстр стреляет.
	Calmness int
	// TileID — базовый тайл монстра (у каждого уровня свой вид монстра).
	TileID TileID
}

// StartState — начальное состояние Дэйва на уровне.
type StartState struct {
	// Pos — точка появления в игровых пикселях.
	Pos geom.Vec
	// Falling — появляется ли Дэйв в падении (в оригинале флаг 0x28)
	// или стоя на твёрдом (0x24).
	Falling bool
}

// WarpZone — параметры секретной зоны уровня.
//
// Секретки в Dangerous Dave — отдельный аттракцион: Дэйв проваливается сквозь
// пол в потайную область, где лежат самые жирные сокровища.
type WarpZone struct {
	// Target — номер уровня (0-based), в который ведёт зона. -1, если её нет.
	Target int
	// Pos — точка появления в целевом уровне.
	Pos geom.Vec
	// ScrollX — с какой колонки тайлов показывать уровень после переноса.
	ScrollX int
	// Falling — появляется ли Дэйв там в падении.
	Falling bool
}

// Level — один игровой уровень целиком.
type Level struct {
	// Index — номер уровня, 0-based.
	Index int
	// tiles — сетка Width x Height, хранится построчно.
	tiles []TileID
	// Path — маршрут для монстров этого уровня.
	Path []PathStep
	// Monsters — до MonsterSlots монстров.
	Monsters []MonsterSpawn
	// Start — где и как появляется Дэйв.
	Start StartState
	// Warp — секретная зона уровня.
	Warp WarpZone
}

// New создаёт уровень из плоского массива тайлов длиной Width*Height.
func New(index int, tiles []TileID) (*Level, error) {
	if len(tiles) != Width*Height {
		return nil, fmt.Errorf("уровень %d: ожидали %d тайлов, получили %d",
			index, Width*Height, len(tiles))
	}
	l := &Level{
		Index: index,
		tiles: make([]TileID, len(tiles)),
		Warp:  WarpZone{Target: -1},
	}
	copy(l.tiles, tiles)
	return l, nil
}

// Tile возвращает тайл в клетке (tx, ty).
//
// За границами уровня возвращается тайл 0 (пустота) — так проще писать
// физику: не надо на каждом шаге проверять выход за край.
func (l *Level) Tile(tx, ty int) TileID {
	if tx < 0 || tx >= Width || ty < 0 || ty >= Height {
		return 0
	}
	return l.tiles[ty*Width+tx]
}

// SetTile меняет тайл в клетке. Нужен, когда Дэйв подбирает сокровище:
// тайл алмаза превращается в пустоту.
func (l *Level) SetTile(tx, ty int, id TileID) {
	if tx < 0 || tx >= Width || ty < 0 || ty >= Height {
		return
	}
	l.tiles[ty*Width+tx] = id
}

// Tiles возвращает копию сетки тайлов.
func (l *Level) Tiles() []TileID {
	out := make([]TileID, len(l.tiles))
	copy(out, l.tiles)
	return out
}

// PixelWidth — ширина уровня в игровых пикселях.
func PixelWidth() int { return Width * TileSize }

// PixelHeight — высота уровня в игровых пикселях.
func PixelHeight() int { return Height * TileSize }

// TileRect возвращает прямоугольник клетки в игровых пикселях.
func TileRect(tx, ty int) geom.Rect {
	return geom.Rect{
		X: float64(tx * TileSize),
		Y: float64(ty * TileSize),
		W: TileSize,
		H: TileSize,
	}
}

// TileAt переводит игровые пиксели в координаты клетки.
func TileAt(p geom.Vec) (tx, ty int) {
	return int(p.X) / TileSize, int(p.Y) / TileSize
}

// StepAt возвращает шаг маршрута по индексу, закольцовывая маршрут.
// Если маршрут пуст, возвращается нулевой шаг — монстр просто стоит.
func (l *Level) StepAt(i int) PathStep {
	if len(l.Path) == 0 {
		return PathStep{}
	}
	return l.Path[i%len(l.Path)]
}
