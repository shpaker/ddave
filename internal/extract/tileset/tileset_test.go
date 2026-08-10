package tileset

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/shpaker/dddave/internal/extract/lzexe"
)

const headerSize = 0x200

func loadOriginals(t *testing.T) (image, ega []byte) {
	t.Helper()
	dir := filepath.Join("..", "..", "..", "original")
	raw, err := os.ReadFile(filepath.Join(dir, "DAVE.EXE"))
	if err != nil {
		t.Skip("нет original/DAVE.EXE — тест пропущен")
	}
	image, _, err = lzexe.LoadModule(raw)
	if err != nil {
		t.Fatalf("LoadModule: %v", err)
	}
	ega, err = os.ReadFile(filepath.Join(dir, "EGADAVE.DAV"))
	if err != nil {
		t.Fatalf("EGADAVE.DAV: %v", err)
	}
	return image, ega
}

func TestDecodeEGA(t *testing.T) {
	_, egaData := loadOriginals(t)

	set, err := DecodeEGA(egaData)
	if err != nil {
		t.Fatalf("DecodeEGA: %v", err)
	}
	if len(set.Tiles) != 401 {
		t.Errorf("тайлов %d, у оригинала 401", len(set.Tiles))
	}
	// Первые 53 тайла — ровно 16x16 без заголовка.
	for i := 0; i < FixedTileCount; i++ {
		tl := set.Tiles[i]
		if tl.W != 16 || tl.H != 16 {
			t.Fatalf("тайл %d: %dx%d, ожидали 16x16", i, tl.W, tl.H)
		}
		if len(tl.Pix) != 256 {
			t.Fatalf("тайл %d: пикселей %d, ожидали 256", i, len(tl.Pix))
		}
	}
	// В EGA всего 16 цветов, значит индекс никогда не выходит за 15.
	for i, tl := range set.Tiles {
		for _, p := range tl.Pix {
			if p > 15 {
				t.Fatalf("тайл %d: индекс цвета %d вне палитры EGA", i, p)
			}
		}
	}
	// Кирпичная стена не может быть пустой.
	if allZero(set.Tiles[17].Pix) {
		t.Error("тайл 17 (кирпич) пуст — что-то не так с разбором")
	}
}

func TestDecodeVGA(t *testing.T) {
	image, _ := loadOriginals(t)

	pal, err := DecodeVGAPalette(image, headerSize)
	if err != nil {
		t.Fatalf("палитра: %v", err)
	}
	if len(pal) != 256 {
		t.Fatalf("в палитре %d цветов", len(pal))
	}
	// Нулевой цвет — чёрный, пятнадцатый — белый: так устроена нижняя
	// половина палитры, унаследованная от EGA.
	if r, g, b, _ := pal[0].RGBA(); r|g|b != 0 {
		t.Errorf("цвет 0 не чёрный: %v", pal[0])
	}
	if r, g, b, _ := pal[15].RGBA(); r>>8 != 255 || g>>8 != 255 || b>>8 != 255 {
		t.Errorf("цвет 15 не белый: %v", pal[15])
	}

	set, err := DecodeVGA(image, VGATilesFileOffset-headerSize, pal)
	if err != nil {
		t.Fatalf("DecodeVGA: %v", err)
	}
	if len(set.Tiles) != 158 {
		t.Errorf("тайлов %d, ожидали 158", len(set.Tiles))
	}
	// Число тайлов VGA важно: именно по этой нумерации заданы карты уровней.
	for i := 0; i < FixedTileCount; i++ {
		if set.Tiles[i].W != 16 || set.Tiles[i].H != 16 {
			t.Fatalf("тайл %d: %dx%d, ожидали 16x16", i, set.Tiles[i].W, set.Tiles[i].H)
		}
	}
	// Спрайт Дэйва — 20x16.
	if set.Tiles[53].W != 20 || set.Tiles[53].H != 16 {
		t.Errorf("тайл 53 (Дэйв): %dx%d, ожидали 20x16",
			set.Tiles[53].W, set.Tiles[53].H)
	}
	if allZero(set.Tiles[17].Pix) {
		t.Error("тайл 17 (кирпич) пуст")
	}
}

func TestDecodeCGA(t *testing.T) {
	image, _ := loadOriginals(t)

	set, err := DecodeCGA(image, CGATilesFileOffset-headerSize)
	if err != nil {
		t.Fatalf("DecodeCGA: %v", err)
	}
	if len(set.Tiles) != 239 {
		t.Errorf("тайлов %d, ожидали 239", len(set.Tiles))
	}
	// В CGA всего четыре цвета.
	for i, tl := range set.Tiles {
		for _, p := range tl.Pix {
			if p > 3 {
				t.Fatalf("тайл %d: индекс цвета %d, а в CGA их всего 4", i, p)
			}
		}
	}
}

func TestPaletteRejectsBadOffset(t *testing.T) {
	if _, err := DecodeVGAPalette(make([]byte, 10), headerSize); err == nil {
		t.Error("на коротком образе ждали ошибку")
	}
}

func TestScale6to8(t *testing.T) {
	// Ключевая проверка: 63 обязано давать ровно 255, иначе белый выйдет серым.
	if got := scale6to8(63); got != 255 {
		t.Errorf("scale6to8(63) = %d, хотели 255", got)
	}
	if got := scale6to8(0); got != 0 {
		t.Errorf("scale6to8(0) = %d, хотели 0", got)
	}
}

func allZero(b []byte) bool {
	for _, v := range b {
		if v != 0 {
			return false
		}
	}
	return true
}
