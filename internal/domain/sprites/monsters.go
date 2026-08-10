package sprites

// MonsterKind — описание одного вида живности.
type MonsterKind struct {
	// Level — на каком уровне он водится (1-based).
	Level int `toml:"level"`
	// Tile — базовый тайл; кадры анимации идут за ним подряд.
	Tile int `toml:"tile"`
	// Frames — сколько кадров в анимации.
	Frames int `toml:"frames"`
	// Name — человеческое имя, только для читателя конфига.
	Name string `toml:"name"`
}

// Bestiary — вся живность игры.
type Bestiary struct {
	Monster []MonsterKind `toml:"monster"`
	// FrameTicks — сколько тактов держится один кадр.
	FrameTicks int `toml:"frame_ticks"`
	// KillScore — очки за подстреленного монстра.
	KillScore int `toml:"kill_score"`
}

// TilesForLevel возвращает тайлы монстров для уровня (1-based).
//
// Все монстры одного уровня в оригинале одинаковые, поэтому список получается
// из одного повторяющегося значения — но интерфейс оставлен списком, чтобы
// когда-нибудь можно было поселить на уровне разную живность.
func (b *Bestiary) TilesForLevel(level, count int) []int {
	tile := 0
	for _, m := range b.Monster {
		if m.Level == level {
			tile = m.Tile
			break
		}
	}
	if tile == 0 {
		return nil
	}
	out := make([]int, count)
	for i := range out {
		out[i] = tile
	}
	return out
}

// Frame возвращает кадр анимации монстра с базовым тайлом tile.
func (b *Bestiary) Frame(tile, tick int) int {
	frames := 4
	for _, m := range b.Monster {
		if m.Tile == tile && m.Frames > 0 {
			frames = m.Frames
			break
		}
	}
	ticks := b.FrameTicks
	if ticks <= 0 {
		ticks = 5
	}
	return tile + (tick/ticks)%frames
}

// DefaultBestiary возвращает живность оригинала.
//
// Номера взяты из кода игры: тип монстра там выбирался switch-ом по номеру
// уровня, и в данных уровня не хранился вовсе.
func DefaultBestiary() *Bestiary {
	return &Bestiary{
		Monster: []MonsterKind{
			{Level: 3, Tile: 89, Frames: 4, Name: "purple spider"},
			{Level: 4, Tile: 93, Frames: 4, Name: "red ufo"},
			{Level: 5, Tile: 97, Frames: 4, Name: "green sphere"},
			{Level: 6, Tile: 101, Frames: 4, Name: "silver spinner"},
			{Level: 7, Tile: 105, Frames: 4, Name: "green dragon"},
			{Level: 8, Tile: 109, Frames: 4, Name: "silver sphere"},
			{Level: 9, Tile: 113, Frames: 4, Name: "red sphere"},
			{Level: 10, Tile: 117, Frames: 4, Name: "spinning stars"},
		},
		FrameTicks: 5,
		KillScore:  300,
	}
}
