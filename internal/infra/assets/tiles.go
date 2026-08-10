// Package assets загружает извлечённые ресурсы с диска в память движка.
//
// Игра принципиально не знает про DAVE.EXE: она читает только PNG-атлас и
// JSON с раскладкой, которые оставил после себя экстрактор. Хотите свои
// тайлы — перерисуйте PNG, и игра подхватит их без пересборки.
package assets

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	_ "image/png" // регистрируем декодер PNG
	"io/fs"
	"path"

	"github.com/hajimehoshi/ebiten/v2"
)

// Placement повторяет то, что записал экстрактор.
type Placement struct {
	Index int `json:"index"`
	X     int `json:"x"`
	Y     int `json:"y"`
	W     int `json:"w"`
	H     int `json:"h"`
}

type atlasMeta struct {
	Mode   string      `json:"mode"`
	Count  int         `json:"count"`
	Places []Placement `json:"places"`
}

// TileSet — тайлсет одного видеорежима, готовый к отрисовке.
type TileSet struct {
	Mode  string
	sheet *ebiten.Image
	tiles []*ebiten.Image
}

// Count возвращает число тайлов.
func (t *TileSet) Count() int { return len(t.tiles) }

// SpriteFirst — с какого номера в наборе начинаются спрайты.
//
// Всё, что до него, — фоновые тайлы 16x16, и они лежат во всех трёх наборах
// под одинаковыми номерами.
const SpriteFirst = 53

// Tile возвращает картинку тайла по номеру в нумерации VGA.
//
// VGA выбран за основу, потому что именно его нумерацией записаны карты
// уровней внутри DAVE.EXE.
func (t *TileSet) Tile(index int) *ebiten.Image {
	i := t.mapIndex(index)
	if i < 0 || i >= len(t.tiles) {
		return nil
	}
	return t.tiles[i]
}

// mapIndex переводит номер спрайта из нумерации VGA в нумерацию своего набора.
//
// Наборы разного размера: 158 картинок в VGA, 239 в CGA и 401 в EGA. Разница
// не случайна — на каждый спрайт CGA хранит две картинки, а EGA четыре
// (изображение и маски). Поэтому после фоновых тайлов номера расходятся с
// шагом 1, 2 и 4 соответственно.
//
// Ровно эти шаги видны и в таблице анимаций внутри самого DAVE.EXE, где один
// объект записан тройкой вида (121,122,123) для VGA, (195,197,199) для CGA и
// (337,341,345) для EGA.
//
// Без этого перевода в CGA прыжок и джетпак рисовались белыми масками, а в
// EGA Дэйв переставал поворачиваться: по номерам «вправо» лежали кадры,
// смотрящие влево.
func (t *TileSet) mapIndex(i int) int {
	if i < SpriteFirst {
		return i
	}
	switch t.Mode {
	case "cga":
		return SpriteFirst + 1 + (i-SpriteFirst)*2
	case "ega":
		return SpriteFirst + 3 + (i-SpriteFirst)*4
	default:
		return i
	}
}

// LoadTileSet читает атлас режима mode из каталога dir файловой системы fsys.
func LoadTileSet(fsys fs.FS, dir, mode string) (*TileSet, error) {
	pngPath := path.Join(dir, fmt.Sprintf("tiles_%s.png", mode))
	metaPath := path.Join(dir, fmt.Sprintf("tiles_%s.json", mode))

	metaRaw, err := fs.ReadFile(fsys, metaPath)
	if err != nil {
		return nil, fmt.Errorf("чтение раскладки %s: %w", metaPath, err)
	}
	var meta atlasMeta
	if err := json.Unmarshal(metaRaw, &meta); err != nil {
		return nil, fmt.Errorf("разбор раскладки %s: %w", metaPath, err)
	}

	pngRaw, err := fs.ReadFile(fsys, pngPath)
	if err != nil {
		return nil, fmt.Errorf("открытие атласа %s: %w", pngPath, err)
	}

	src, _, err := image.Decode(bytes.NewReader(pngRaw))
	if err != nil {
		return nil, fmt.Errorf("разбор атласа %s: %w", pngPath, err)
	}
	sheet := ebiten.NewImageFromImage(src)

	ts := &TileSet{Mode: mode, sheet: sheet, tiles: make([]*ebiten.Image, meta.Count)}
	bounds := sheet.Bounds()
	for _, p := range meta.Places {
		if p.Index < 0 || p.Index >= meta.Count {
			continue
		}
		if p.W <= 0 || p.H <= 0 {
			continue
		}
		r := image.Rect(p.X, p.Y, p.X+p.W, p.Y+p.H)
		if !r.In(bounds) {
			return nil, fmt.Errorf("тайл %d выходит за атлас: %v вне %v", p.Index, r, bounds)
		}
		ts.tiles[p.Index] = sheet.SubImage(r).(*ebiten.Image)
	}
	return ts, nil
}

// LoadAllTileSets пытается загрузить все три режима.
//
// Отсутствие какого-то режима не беда: играть можно и на одном, просто музей
// видеорежимов окажется поскромнее.
func LoadAllTileSets(fsys fs.FS, dir string) (map[string]*TileSet, error) {
	out := map[string]*TileSet{}
	var firstErr error
	for _, mode := range []string{"vga", "ega", "cga"} {
		ts, err := LoadTileSet(fsys, dir, mode)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		out[mode] = ts
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("не загружен ни один тайлсет: %w", firstErr)
	}
	return out, nil
}
