// Package levels достаёт из DAVE.EXE всё, что описывает игровой мир:
// карты уровней, точки появления Дэйва, монстров с их маршрутами, секретные
// зоны и таблицу ценностей сокровищ.
//
// Любопытная деталь эпохи: всё это лежит в исполняемом файле не «ресурсами», а
// обычными массивами данных, какие объявляют прямо в коде на C. Ромеро правил
// уровни своим редактором, тот выплёвывал исходник с массивами, и всё это
// пересобиралось вместе с игрой. Идея «данные отдельно от кода» придёт в
// id Software буквально через год — вместе с Commander Keen.
package levels

import (
	"encoding/binary"
	"fmt"
)

// Смещения таблиц внутри файла DAVE.EXE (не образа).
const (
	LevelsFileOffset  = 0x26E0A
	StartsFileOffset  = 0x257E8
	MonsterFileOffset = 0x25B66
	ItemsFileOffset   = 0x2590A
	WarpTargetOffset  = 0x2583A
	WarpScrollOffset  = 0x25862
	WarpStartYOffset  = 0x1710
	WarpFlagsOffset   = 0x1716
)

// Размеры данных уровня.
const (
	LevelCount   = 10
	LevelSize    = 1280
	PathBytes    = 256
	TilesWidth   = 100
	TilesHeight  = 10
	TilesBytes   = TilesWidth * TilesHeight
	MonsterSlots = 4
	// MonsterRecordSize — сколько байт занимает описание монстров одного уровня.
	MonsterRecordSize = 80
)

// Флаг начального состояния Дэйва из оригинала.
const (
	// MotionStanding — Дэйв появляется стоя на твёрдом.
	MotionStanding = 0x24
	// MotionFalling — Дэйв появляется в падении.
	MotionFalling = 0x28
)

// StatusBarHeight — высота панели счёта в пикселях.
//
// Важная тонкость: вертикальные координаты в таблицах оригинала заданы
// экранными, то есть уже с учётом этой панели. Первый уровень хранит startY
// = 144, но пол там как раз на 144, и Дэйв стоял бы внутри кирпича. На самом
// деле имелось в виду 144 - 16 = 128, то есть девятая строка тайлов.
// Поэтому при извлечении мы переводим координаты в систему уровня.
const StatusBarHeight = 16

// Monster — описание монстра на уровне.
type Monster struct {
	Enabled    bool `toml:"enabled"`
	X          int  `toml:"x"`
	Y          int  `toml:"y"`
	PathOffset int  `toml:"path_offset"`
	// Calmness — «спокойствие»: чем больше, тем реже монстр стреляет.
	Calmness int `toml:"calmness"`
}

// Warp — секретная зона уровня.
type Warp struct {
	// Target — номер уровня (1-based), куда ведёт зона. 0 — зоны нет.
	Target  int  `toml:"target"`
	X       int  `toml:"x"`
	Y       int  `toml:"y"`
	ScrollX int  `toml:"scroll_x"`
	Falling bool `toml:"falling"`
}

// Level — весь уровень целиком.
type Level struct {
	Number  int       `toml:"number"`
	StartX  int       `toml:"start_x"`
	StartY  int       `toml:"start_y"`
	Falling bool      `toml:"falling"`
	Warp    Warp      `toml:"warp"`
	Monster []Monster `toml:"monster"`
	// Path — маршрут монстров: пары смещений в пикселях за такт.
	Path [][2]int `toml:"path"`
	// Rows — карта уровня: 10 строк по 100 тайлов, hex по два символа на тайл.
	Rows []string `toml:"rows"`

	// tiles — та же карта, но в удобном для проверки виде.
	tiles []byte
}

// Tiles возвращает сырую карту тайлов уровня.
func (l *Level) Tiles() []byte { return l.tiles }

// Items — таблица ценностей: какой тайл сколько очков приносит.
type Items struct {
	// Tile — номера тайлов подбираемых предметов и дверей.
	Tile []int `toml:"tile"`
	// Points — сколько очков даёт соответствующий тайл.
	Points []int `toml:"points"`
}

// World — всё извлечённое из EXE описание игрового мира.
type World struct {
	Levels []*Level
	Items  Items
}

// imageOffset переводит файловое смещение в смещение образа.
func imageOffset(fileOffset, headerSize int) int { return fileOffset - headerSize }

// Extract разбирает все таблицы. image — загрузочный образ EXE,
// headerSize — размер заголовка канонически распакованного файла (0x200).
func Extract(image []byte, headerSize int) (*World, error) {
	need := imageOffset(LevelsFileOffset, headerSize) + LevelSize*LevelCount
	if need > len(image) {
		return nil, fmt.Errorf("образ мал: нужно %d байт, есть %d", need, len(image))
	}

	w := &World{Levels: make([]*Level, LevelCount)}

	startsAt := imageOffset(StartsFileOffset, headerSize)
	monstersAt := imageOffset(MonsterFileOffset, headerSize)
	warpTargetAt := imageOffset(WarpTargetOffset, headerSize)
	warpScrollAt := imageOffset(WarpScrollOffset, headerSize)
	warpY := int(binary.LittleEndian.Uint16(image[imageOffset(WarpStartYOffset, headerSize):]))
	warpFlags := int(binary.LittleEndian.Uint16(image[imageOffset(WarpFlagsOffset, headerSize):]))

	for i := 0; i < LevelCount; i++ {
		base := imageOffset(LevelsFileOffset, headerSize) + i*LevelSize

		lv := &Level{Number: i + 1}

		// Маршрут монстров: 128 пар знаковых байт. Маркер 0xEA завершает путь.
		raw := image[base : base+PathBytes]
		for p := 0; p+1 < len(raw); p += 2 {
			dx, dy := int(int8(raw[p])), int(int8(raw[p+1]))
			lv.Path = append(lv.Path, [2]int{dx, dy})
			if raw[p] == 0xEA {
				break
			}
		}

		// Карта тайлов.
		lv.tiles = make([]byte, TilesBytes)
		copy(lv.tiles, image[base+PathBytes:base+PathBytes+TilesBytes])
		lv.Rows = make([]string, TilesHeight)
		for y := 0; y < TilesHeight; y++ {
			row := lv.tiles[y*TilesWidth : (y+1)*TilesWidth]
			s := make([]byte, 0, TilesWidth*2)
			const hexDigits = "0123456789abcdef"
			for _, t := range row {
				s = append(s, hexDigits[t>>4], hexDigits[t&0x0F])
			}
			lv.Rows[y] = string(s)
		}

		// Где и как появляется Дэйв.
		lv.Falling = image[startsAt+i] == MotionFalling
		lv.StartX = int(binary.LittleEndian.Uint16(image[startsAt+10+i*2:]))
		lv.StartY = int(binary.LittleEndian.Uint16(image[startsAt+30+i*2:])) - StatusBarHeight

		// Монстры.
		mo := monstersAt + i*MonsterRecordSize
		lv.Monster = make([]Monster, 0, MonsterSlots)
		for m := 0; m < MonsterSlots; m++ {
			enabled := binary.LittleEndian.Uint16(image[mo+m*2:]) != 0
			lv.Monster = append(lv.Monster, Monster{
				Enabled:    enabled,
				X:          int(binary.LittleEndian.Uint16(image[mo+8+m*2:])),
				Y:          int(binary.LittleEndian.Uint16(image[mo+16+m*2:])),
				PathOffset: int(binary.LittleEndian.Uint16(image[mo+24+m*2:])),
				Calmness:   int(int16(binary.LittleEndian.Uint16(image[mo+32+m*2:]))),
			})
		}

		// Секретная зона.
		target := int(binary.LittleEndian.Uint16(image[warpTargetAt+i*2:]))
		lv.Warp = Warp{
			Target:  target,
			ScrollX: int(binary.LittleEndian.Uint16(image[warpScrollAt+i*2:])),
			X:       int(binary.LittleEndian.Uint16(image[warpScrollAt+20+i*2:])),
			Y:       warpY - StatusBarHeight,
			Falling: warpFlags == MotionFalling,
		}

		w.Levels[i] = lv
	}

	// Таблица ценностей: десять тайлов и десять сумм очков.
	itemsAt := imageOffset(ItemsFileOffset, headerSize)
	for i := 0; i < 10; i++ {
		w.Items.Tile = append(w.Items.Tile,
			int(binary.LittleEndian.Uint16(image[itemsAt+i*2:])))
		w.Items.Points = append(w.Items.Points,
			int(binary.LittleEndian.Uint16(image[itemsAt+20+i*2:])))
	}

	return w, nil
}
