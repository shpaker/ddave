package lzexe

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Пути к оригинальным файлам. Их нет в репозитории, поэтому тесты,
// которым они нужны, аккуратно пропускаются.
func originalPath(t *testing.T, name string) string {
	t.Helper()
	p := filepath.Join("..", "..", "..", "original", name)
	if _, err := os.Stat(p); err != nil {
		t.Skipf("нет файла %s — тест пропущен (положите оригинал в original/)", p)
	}
	return p
}

func TestDetectPacked(t *testing.T) {
	data, err := os.ReadFile(originalPath(t, "DAVE.PACKED.EXE"))
	if err != nil {
		t.Fatal(err)
	}
	ver, err := Detect(data)
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if ver != V091 {
		t.Errorf("версия = %d, хотели 91", ver)
	}
}

func TestDetectUnpacked(t *testing.T) {
	data, err := os.ReadFile(originalPath(t, "DAVE.EXE"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Detect(data); !errors.Is(err, ErrNotPacked) {
		t.Errorf("для распакованного файла ждали ErrNotPacked, получили %v", err)
	}
}

// TestDecompressMatchesReference — главный тест этого пакета.
//
// У нас на руках обе версии одного и того же файла: сжатая и разжатая
// каноническим UNLZEXE. Значит, наш распаковщик можно проверить не «на глазок»,
// а побайтово.
func TestDecompressMatchesReference(t *testing.T) {
	packed, err := os.ReadFile(originalPath(t, "DAVE.PACKED.EXE"))
	if err != nil {
		t.Fatal(err)
	}
	reference, err := os.ReadFile(originalPath(t, "DAVE.EXE"))
	if err != nil {
		t.Fatal(err)
	}

	got, wasPacked, err := LoadModule(packed)
	if err != nil {
		t.Fatalf("LoadModule(сжатый): %v", err)
	}
	if !wasPacked {
		t.Fatal("сжатый файл не опознан как сжатый")
	}

	want, wasPacked, err := LoadModule(reference)
	if err != nil {
		t.Fatalf("LoadModule(эталон): %v", err)
	}
	if wasPacked {
		t.Fatal("эталон почему-то опознан как сжатый")
	}

	// Распакованный образ может быть длиннее эталонного на хвост нулей
	// (эталон обрезан по загрузочному размеру), поэтому сравниваем общую часть
	// и требуем, чтобы хвост был пустым.
	n := len(want)
	if len(got) < n {
		t.Fatalf("распаковали %d байт, эталон %d — короче эталона", len(got), n)
	}
	if !bytes.Equal(got[:n], want) {
		for i := 0; i < n; i++ {
			if got[i] != want[i] {
				t.Fatalf("первое расхождение на смещении образа %d (0x%X): got=0x%02X want=0x%02X",
					i, i, got[i], want[i])
			}
		}
	}
	for i := n; i < len(got); i++ {
		if got[i] != 0 {
			t.Fatalf("за пределами эталона на %d (0x%X) не ноль: 0x%02X", i, i, got[i])
		}
	}
	t.Logf("распаковано %d байт, эталон %d — совпадают", len(got), n)
}

func TestDetectRejectsGarbage(t *testing.T) {
	if _, err := Detect([]byte{1, 2, 3}); err == nil {
		t.Error("на мусоре ждали ошибку")
	}
	if _, err := Detect(make([]byte, 64)); err == nil {
		t.Error("на нулях без MZ ждали ошибку")
	}
}
