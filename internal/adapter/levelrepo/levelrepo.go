// Package levelrepo читает уровни и свойства тайлов с диска.
//
// Это тот самый «репозиторий» из чистой архитектуры: игровая логика просит
// «дай мне третий уровень», не зная ни про TOML, ни про пути к файлам. В
// тестах этот же интерфейс подменяется уровнем, собранным прямо в коде.
package levelrepo

import (
	"fmt"
	"io/fs"
	"path"
	"sort"

	"github.com/BurntSushi/toml"

	"github.com/shpaker/dddave/internal/domain/geom"
	"github.com/shpaker/dddave/internal/domain/level"
	"github.com/shpaker/dddave/internal/domain/sprites"
	"github.com/shpaker/dddave/internal/domain/tiles"
)

// levelFile повторяет то, что записал экстрактор.
type levelFile struct {
	Number  int      `toml:"number"`
	StartX  int      `toml:"start_x"`
	StartY  int      `toml:"start_y"`
	Falling bool     `toml:"falling"`
	Rows    []string `toml:"rows"`
	Path    [][2]int `toml:"path"`

	Warp struct {
		Target  int  `toml:"target"`
		X       int  `toml:"x"`
		Y       int  `toml:"y"`
		ScrollX int  `toml:"scroll_x"`
		Falling bool `toml:"falling"`
	} `toml:"warp"`

	Monster []struct {
		Enabled    bool `toml:"enabled"`
		X          int  `toml:"x"`
		Y          int  `toml:"y"`
		PathOffset int  `toml:"path_offset"`
		Calmness   int  `toml:"calmness"`
	} `toml:"monster"`
}

// Repo — набор уровней, прочитанных с диска.
type Repo struct {
	levels []*level.Level
}

// Count возвращает число уровней.
func (r *Repo) Count() int { return len(r.levels) }

// Level возвращает уровень по номеру (0-based).
//
// Возвращается свежая копия: подобранный алмаз меняет карту, и второй заход
// на тот же уровень должен начинаться с нетронутой.
func (r *Repo) Level(index int) (*level.Level, error) {
	if index < 0 || index >= len(r.levels) {
		return nil, fmt.Errorf("уровня %d не существует (всего %d)", index+1, len(r.levels))
	}
	src := r.levels[index]
	clone, err := level.New(src.Index, src.Tiles())
	if err != nil {
		return nil, err
	}
	clone.Path = append([]level.PathStep(nil), src.Path...)
	clone.Monsters = append([]level.MonsterSpawn(nil), src.Monsters...)
	clone.Start = src.Start
	clone.Warp = src.Warp
	return clone, nil
}

// Load читает все уровни из каталога dir (обычно assets/levels).
func Load(fsys fs.FS, dir string) (*Repo, error) {
	paths, err := fs.Glob(fsys, path.Join(dir, "level*.toml"))
	if err != nil {
		return nil, fmt.Errorf("поиск уровней в %s: %w", dir, err)
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("в %s нет ни одного уровня — экстрактор не запускали?", dir)
	}
	sort.Strings(paths)

	repo := &Repo{}
	for _, p := range paths {
		lv, err := loadLevel(fsys, p)
		if err != nil {
			return nil, err
		}
		repo.levels = append(repo.levels, lv)
	}
	return repo, nil
}

func loadLevel(fsys fs.FS, path string) (*level.Level, error) {
	data, err := fs.ReadFile(fsys, path)
	if err != nil {
		return nil, fmt.Errorf("чтение %s: %w", path, err)
	}
	var lf levelFile
	if err := toml.Unmarshal(data, &lf); err != nil {
		return nil, fmt.Errorf("разбор %s: %w", path, err)
	}

	if len(lf.Rows) != level.Height {
		return nil, fmt.Errorf("%s: строк %d, ожидали %d", path, len(lf.Rows), level.Height)
	}

	grid := make([]level.TileID, 0, level.Width*level.Height)
	for y, row := range lf.Rows {
		if len(row) != level.Width*2 {
			return nil, fmt.Errorf("%s: строка %d длиной %d, ожидали %d символов",
				path, y, len(row), level.Width*2)
		}
		for x := 0; x < level.Width; x++ {
			v, err := parseHexByte(row[x*2], row[x*2+1])
			if err != nil {
				return nil, fmt.Errorf("%s: строка %d, тайл %d: %w", path, y, x, err)
			}
			grid = append(grid, level.TileID(v))
		}
	}

	lv, err := level.New(lf.Number-1, grid)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	lv.Start = level.StartState{
		Pos:     geom.Vec{X: float64(lf.StartX), Y: float64(lf.StartY)},
		Falling: lf.Falling,
	}

	for _, step := range lf.Path {
		lv.Path = append(lv.Path, level.PathStep{DX: int8(step[0]), DY: int8(step[1])})
	}

	for _, m := range lf.Monster {
		lv.Monsters = append(lv.Monsters, level.MonsterSpawn{
			Enabled:    m.Enabled,
			Pos:        geom.Vec{X: float64(m.X), Y: float64(m.Y)},
			PathOffset: m.PathOffset,
			Calmness:   m.Calmness,
		})
	}

	// Ноль в поле target означает «секретки нет»; в домене это -1.
	target := lf.Warp.Target - 1
	if lf.Warp.Target == 0 {
		target = -1
	}
	lv.Warp = level.WarpZone{
		Target:  target,
		Pos:     geom.Vec{X: float64(lf.Warp.X), Y: float64(lf.Warp.Y)},
		ScrollX: lf.Warp.ScrollX,
		Falling: lf.Warp.Falling,
	}

	return lv, nil
}

func parseHexByte(hi, lo byte) (int, error) {
	h, err := hexDigit(hi)
	if err != nil {
		return 0, err
	}
	l, err := hexDigit(lo)
	if err != nil {
		return 0, err
	}
	return h<<4 | l, nil
}

func hexDigit(c byte) (int, error) {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0'), nil
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10, nil
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10, nil
	}
	return 0, fmt.Errorf("%q — не шестнадцатеричная цифра", c)
}

// LoadTiles читает таблицу свойств тайлов.
func LoadTiles(fsys fs.FS, path string) (*tiles.Table, error) {
	data, err := fs.ReadFile(fsys, path)
	if err != nil {
		return nil, fmt.Errorf("чтение %s: %w", path, err)
	}
	var t tiles.Table
	if err := toml.Unmarshal(data, &t); err != nil {
		return nil, fmt.Errorf("разбор %s: %w", path, err)
	}
	if len(t.Solid) == 0 {
		return nil, fmt.Errorf("%s: не задано ни одного твёрдого тайла — сквозь такой мир Дэйв провалится", path)
	}
	t.Prepare()
	return &t, nil
}

// LoadTilesOrDefault читает таблицу, а при беде возвращает настройки оригинала.
func LoadTilesOrDefault(fsys fs.FS, path string) (*tiles.Table, error) {
	t, err := LoadTiles(fsys, path)
	if err != nil {
		return tiles.Default(), err
	}
	return t, nil
}

// LoadSprites читает таблицу спрайтов.
func LoadSprites(fsys fs.FS, path string) (*sprites.Set, error) {
	data, err := fs.ReadFile(fsys, path)
	if err != nil {
		return nil, fmt.Errorf("чтение %s: %w", path, err)
	}
	var s sprites.Set
	if err := toml.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("разбор %s: %w", path, err)
	}
	if len(s.Dave.WalkRight) == 0 || len(s.Dave.WalkLeft) == 0 {
		return nil, fmt.Errorf("%s: не заданы кадры ходьбы Дэйва", path)
	}
	return &s, nil
}

// LoadBestiary читает описание монстров.
func LoadBestiary(fsys fs.FS, path string) (*sprites.Bestiary, error) {
	data, err := fs.ReadFile(fsys, path)
	if err != nil {
		return nil, fmt.Errorf("чтение %s: %w", path, err)
	}
	var b sprites.Bestiary
	if err := toml.Unmarshal(data, &b); err != nil {
		return nil, fmt.Errorf("разбор %s: %w", path, err)
	}
	if len(b.Monster) == 0 {
		return nil, fmt.Errorf("%s: не описано ни одного монстра", path)
	}
	return &b, nil
}

// LoadBestiaryOrDefault читает бестиарий, а при беде берёт живность оригинала.
func LoadBestiaryOrDefault(fsys fs.FS, path string) (*sprites.Bestiary, error) {
	b, err := LoadBestiary(fsys, path)
	if err != nil {
		return sprites.DefaultBestiary(), err
	}
	return b, nil
}

// LoadSpritesOrDefault читает таблицу спрайтов, а при беде берёт оригинальную.
func LoadSpritesOrDefault(fsys fs.FS, path string) (*sprites.Set, error) {
	s, err := LoadSprites(fsys, path)
	if err != nil {
		return sprites.Default(), err
	}
	return s, nil
}
