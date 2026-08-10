package levels

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/shpaker/dddave/internal/extract/lzexe"
)

const headerSize = 0x200

func loadImage(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "original", "DAVE.EXE"))
	if err != nil {
		t.Skip("нет original/DAVE.EXE — тест пропущен")
	}
	image, _, err := lzexe.LoadModule(raw)
	if err != nil {
		t.Fatalf("LoadModule: %v", err)
	}
	return image
}

func TestExtractLevels(t *testing.T) {
	world, err := Extract(loadImage(t), headerSize)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(world.Levels) != LevelCount {
		t.Fatalf("уровней %d, ожидали %d", len(world.Levels), LevelCount)
	}

	for _, lv := range world.Levels {
		if len(lv.tiles) != TilesBytes {
			t.Errorf("ур.%d: тайлов %d, ожидали %d", lv.Number, len(lv.tiles), TilesBytes)
		}
		if len(lv.Rows) != TilesHeight {
			t.Errorf("ур.%d: строк %d, ожидали %d", lv.Number, len(lv.Rows), TilesHeight)
		}
		for y, row := range lv.Rows {
			if len(row) != TilesWidth*2 {
				t.Errorf("ур.%d строка %d: длина %d, ожидали %d",
					lv.Number, y, len(row), TilesWidth*2)
			}
		}
		// Номеров тайлов больше 158 в игре не бывает.
		for i, tl := range lv.tiles {
			if tl > 158 {
				t.Fatalf("ур.%d: тайл %d в клетке %d выходит за тайлсет",
					lv.Number, tl, i)
			}
		}
		// Дэйв обязан появляться внутри уровня.
		if lv.StartX < 0 || lv.StartX >= TilesWidth*16 {
			t.Errorf("ур.%d: старт X=%d вне уровня", lv.Number, lv.StartX)
		}
		if lv.StartY < 0 || lv.StartY >= TilesHeight*16 {
			t.Errorf("ур.%d: старт Y=%d вне уровня", lv.Number, lv.StartY)
		}
		if len(lv.Monster) != MonsterSlots {
			t.Errorf("ур.%d: слотов монстров %d, ожидали %d",
				lv.Number, len(lv.Monster), MonsterSlots)
		}
	}
}

// Первые два уровня в оригинале нарочно без монстров: игрока сперва учат
// прыгать и собирать, и только потом начинают в него стрелять.
func TestFirstLevelsHaveNoMonsters(t *testing.T) {
	world, err := Extract(loadImage(t), headerSize)
	if err != nil {
		t.Fatal(err)
	}
	for _, lv := range world.Levels[:2] {
		for i, m := range lv.Monster {
			if m.Enabled {
				t.Errorf("ур.%d: монстр %d включён, а в оригинале их тут нет",
					lv.Number, i)
			}
		}
	}
	// А вот дальше монстры обязаны быть.
	total := 0
	for _, lv := range world.Levels[2:] {
		for _, m := range lv.Monster {
			if m.Enabled {
				total++
			}
		}
	}
	if total < 10 {
		t.Errorf("на уровнях 3..10 включено всего %d монстров — подозрительно мало", total)
	}
}

func TestItemsTable(t *testing.T) {
	world, err := Extract(loadImage(t), headerSize)
	if err != nil {
		t.Fatal(err)
	}
	// Дверь — тайл 2 и 2000 очков, трофей — тайл 10 и 1000 очков.
	if world.Items.Tile[0] != 2 || world.Items.Points[0] != 2000 {
		t.Errorf("дверь: тайл %d, очки %d — ожидали 2 и 2000",
			world.Items.Tile[0], world.Items.Points[0])
	}
	if world.Items.Tile[3] != 10 || world.Items.Points[3] != 1000 {
		t.Errorf("трофей: тайл %d, очки %d — ожидали 10 и 1000",
			world.Items.Tile[3], world.Items.Points[3])
	}
	for i, p := range world.Items.Points {
		if p < 0 {
			t.Errorf("предмет %d даёт отрицательные очки: %d", i, p)
		}
	}
}

// Секретные зоны есть ровно на уровнях 5, 8, 9 и 10.
func TestWarpZones(t *testing.T) {
	world, err := Extract(loadImage(t), headerSize)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]int{5: 2, 8: 6, 9: 7, 10: 1}
	for _, lv := range world.Levels {
		expected, has := want[lv.Number]
		if has {
			if lv.Warp.Target != expected {
				t.Errorf("ур.%d: секретка ведёт в %d, ожидали %d",
					lv.Number, lv.Warp.Target, expected)
			}
		} else if lv.Warp.Target != 0 {
			t.Errorf("ур.%d: неожиданная секретка в %d", lv.Number, lv.Warp.Target)
		}
	}
}

// Первый уровень — визитная карточка игры, проверим его вручную.
func TestFirstLevelLandmarks(t *testing.T) {
	world, err := Extract(loadImage(t), headerSize)
	if err != nil {
		t.Fatal(err)
	}
	lv := world.Levels[0]

	counts := map[byte]int{}
	for _, tl := range lv.tiles {
		counts[tl]++
	}
	// На первом уровне обязаны быть дверь (тайл 2) и трофей (тайл 10).
	if counts[2] == 0 {
		t.Error("на первом уровне нет двери")
	}
	if counts[10] == 0 {
		t.Error("на первом уровне нет трофея")
	}
	// И кирпичные стены по краям.
	if counts[17] < 50 {
		t.Errorf("кирпичей всего %d — на рамку уровня не похоже", counts[17])
	}
	// В сырых данных startY = 144, но это экранная координата, с учётом
	// панели счёта. В системе координат уровня это 128 — Дэйв стоит на полу,
	// а не внутри него.
	if lv.StartX != 32 || lv.StartY != 128 {
		t.Errorf("старт первого уровня (%d,%d), ожидали (32,128)", lv.StartX, lv.StartY)
	}
	// И проверим по существу: под ногами должен быть твёрдый тайл.
	below := lv.tiles[(lv.StartY/16+1)*TilesWidth+lv.StartX/16]
	if below == 0 {
		t.Errorf("под стартовой точкой пусто (тайл %d) — Дэйв провалится", below)
	}
}
