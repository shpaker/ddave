package original

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func originalDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join("..", "..", "..", "original")
	if _, err := os.Stat(filepath.Join(dir, "DAVE.EXE")); err != nil {
		t.Skip("нет original/DAVE.EXE — тест пропущен")
	}
	return dir
}

func TestLoadRealGame(t *testing.T) {
	f, err := Load(originalDir(t))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(f.Image) == 0 {
		t.Fatal("образ пуст")
	}
	// Уровни должны быть внутри образа.
	need := ImageOffset(LevelsFileOffset) + LevelSize*LevelCount
	if len(f.Image) < need {
		t.Errorf("образ %d байт, а уровням нужно минимум %d", len(f.Image), need)
	}
	if f.Ega == nil {
		t.Error("EGADAVE.DAV не найден")
	}
	for _, line := range f.Report() {
		t.Log(line)
	}
}

// Оба файла — сжатый и распакованный — должны давать одинаковые уровни.
func TestPackedAndUnpackedAgree(t *testing.T) {
	dir := originalDir(t)
	if _, err := os.Stat(filepath.Join(dir, "DAVE.PACKED.EXE")); err != nil {
		t.Skip("нет сжатой версии — тест пропущен")
	}

	plain, err := Load(dir)
	if err != nil {
		t.Fatalf("Load(распакованный): %v", err)
	}

	// Готовим каталог, где лежит только сжатая версия под именем DAVE.EXE.
	tmp := t.TempDir()
	packedSrc, err := os.ReadFile(filepath.Join(dir, "DAVE.PACKED.EXE"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "DAVE.EXE"), packedSrc, 0o644); err != nil {
		t.Fatal(err)
	}

	packed, err := Load(tmp)
	if err != nil {
		t.Fatalf("Load(сжатый): %v", err)
	}
	if !packed.WasPacked {
		t.Error("сжатая версия не опознана как сжатая")
	}

	off := ImageOffset(LevelsFileOffset)
	size := LevelSize * LevelCount
	a := plain.Image[off : off+size]
	b := packed.Image[off : off+size]
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("уровни разошлись на байте %d: %d != %d", i, a[i], b[i])
		}
	}
}

func TestLoadRejectsEmptyDir(t *testing.T) {
	_, err := Load(t.TempDir())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("ждали ErrNotFound, получили %v", err)
	}
}

func TestValidateRejectsForeignExe(t *testing.T) {
	// Собираем правдоподобный, но чужой EXE: заголовок MZ и мусор вместо данных.
	tmp := t.TempDir()
	fake := make([]byte, 0x40000)
	fake[0], fake[1] = 'M', 'Z'
	fake[8] = 0x20 // заголовок в 32 параграфа
	for i := 0x200; i < len(fake); i++ {
		fake[i] = 0xFF // тайл 255 в игре невозможен
	}
	if err := os.WriteFile(filepath.Join(tmp, "DAVE.EXE"), fake, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(tmp); err == nil {
		t.Error("чужой EXE должен отвергаться проверкой")
	}
}

func TestImageOffset(t *testing.T) {
	if got := ImageOffset(LevelsFileOffset); got != 0x26C0A {
		t.Errorf("ImageOffset(0x26E0A) = 0x%X, хотели 0x26C0A", got)
	}
}
