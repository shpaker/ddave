package levelrepo

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/shpaker/dddave/internal/domain/level"
	"github.com/shpaker/dddave/internal/domain/tiles"
)

func repoOrSkip(t *testing.T) *Repo {
	t.Helper()
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "assets", "levels")); err != nil {
		t.Skip("нет assets/levels — сначала запустите экстрактор")
	}
	r, err := Load(os.DirFS(root), "assets/levels")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return r
}

func TestAllLevelsLoad(t *testing.T) {
	r := repoOrSkip(t)
	if r.Count() != 10 {
		t.Fatalf("уровней %d, в игре их 10", r.Count())
	}
	for i := 0; i < r.Count(); i++ {
		if _, err := r.Level(i); err != nil {
			t.Errorf("уровень %d не читается: %v", i+1, err)
		}
	}
	if _, err := r.Level(99); err == nil {
		t.Error("несуществующий уровень должен давать ошибку")
	}
}

// Каждый уровень должен быть в принципе проходим: есть дверь и трофей,
// и Дэйву есть где появиться.
func TestEveryLevelIsCompletable(t *testing.T) {
	r := repoOrSkip(t)
	tab := tiles.Default()

	for i := 0; i < r.Count(); i++ {
		lv, err := r.Level(i)
		if err != nil {
			t.Fatal(err)
		}

		var doors, trophies int
		for y := 0; y < level.Height; y++ {
			for x := 0; x < level.Width; x++ {
				id := int(lv.Tile(x, y))
				if tab.IsDoor(id) {
					doors++
				}
				if p, ok := tab.PickupAt(id); ok && p.Kind == tiles.KindTrophy {
					trophies++
				}
			}
		}
		if doors == 0 {
			t.Errorf("уровень %d: нет двери — выйти невозможно", i+1)
		}
		if trophies == 0 {
			t.Errorf("уровень %d: нет трофея — дверь не откроется", i+1)
		}

		// Дэйв не должен появляться внутри стены.
		sx := int(lv.Start.Pos.X) / level.TileSize
		sy := int(lv.Start.Pos.Y) / level.TileSize
		if tab.IsSolid(int(lv.Tile(sx, sy))) {
			t.Errorf("уровень %d: старт (%d,%d) внутри стены", i+1, sx, sy)
		}
		if tab.IsDeadly(int(lv.Tile(sx, sy))) {
			t.Errorf("уровень %d: старт (%d,%d) в смертельном тайле", i+1, sx, sy)
		}
	}
}

// Секретные зоны ведут в существующие уровни.
func TestWarpTargetsAreValid(t *testing.T) {
	r := repoOrSkip(t)
	warps := 0
	for i := 0; i < r.Count(); i++ {
		lv, err := r.Level(i)
		if err != nil {
			t.Fatal(err)
		}
		if lv.Warp.Target < 0 {
			continue
		}
		warps++
		if lv.Warp.Target >= r.Count() {
			t.Errorf("уровень %d: секретка ведёт в несуществующий уровень %d",
				i+1, lv.Warp.Target+1)
		}
	}
	if warps == 0 {
		t.Error("не нашлось ни одной секретной зоны, а их четыре")
	}
}

// Репозиторий обязан выдавать копии: подобранный алмаз не должен исчезать
// из уровня навсегда.
func TestLevelsAreHandedOutAsCopies(t *testing.T) {
	r := repoOrSkip(t)

	first, err := r.Level(0)
	if err != nil {
		t.Fatal(err)
	}
	// Стираем весь уровень в первой копии.
	for y := 0; y < level.Height; y++ {
		for x := 0; x < level.Width; x++ {
			first.SetTile(x, y, 0)
		}
	}

	second, err := r.Level(0)
	if err != nil {
		t.Fatal(err)
	}
	var nonEmpty int
	for y := 0; y < level.Height; y++ {
		for x := 0; x < level.Width; x++ {
			if second.Tile(x, y) != 0 {
				nonEmpty++
			}
		}
	}
	if nonEmpty == 0 {
		t.Error("второй заход на уровень получил стёртую карту — выдаются не копии")
	}
}

func TestLoadRejectsMissingDir(t *testing.T) {
	if _, err := Load(os.DirFS(t.TempDir()), "нет"); err == nil {
		t.Error("ожидали ошибку на пустом каталоге")
	}
}

func TestTilesConfigLoads(t *testing.T) {
	tab, err := LoadTiles(os.DirFS(filepath.Join("..", "..", "..")), "configs/tiles.toml")
	if err != nil {
		t.Fatalf("не загрузился configs/tiles.toml: %v", err)
	}
	if !tab.IsSolid(17) {
		t.Error("тайл 17 (кирпич) должен быть твёрдым")
	}
	if !tab.IsDeadly(6) {
		t.Error("тайл 6 (огонь) должен убивать")
	}
	if !tab.IsClimbable(33) {
		t.Error("тайл 33 (дерево) должен быть лазательным")
	}
	if !tab.IsDoor(2) {
		t.Error("тайл 2 должен быть дверью")
	}
}
