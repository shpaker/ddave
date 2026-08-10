// Package original находит и проверяет оригинальные файлы Dangerous Dave.
//
// Игре они не нужны — она живёт на том, что разложил экстрактор. Но перед
// извлечением надо убедиться, что нам подсунули именно «Дэйва», а не случайный
// EXE: разбирать чужой файл по чужим смещениям — верный способ получить
// красивую кашу вместо графики.
package original

import (
	"crypto/md5"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/shpaker/dddave/internal/extract/lzexe"
)

// Известные смещения внутри загрузочного образа DAVE.EXE.
//
// Все опубликованные смещения (0x26E0A для уровней и так далее) указаны для
// файла целиком, с заголовком EXE в 512 байт. Мы работаем с образом без
// заголовка, поэтому вычитаем HeaderSize — так смещения перестают зависеть от
// того, какой утилитой файл когда-то разжимали.
const (
	// HeaderSize — размер заголовка канонически распакованного DAVE.EXE.
	HeaderSize = 0x200

	// LevelsFileOffset — уровни в файле.
	LevelsFileOffset = 0x26E0A
	// LevelSize — размер одного уровня.
	LevelSize = 1280
	// LevelCount — сколько уровней в игре.
	LevelCount = 10
)

// ImageOffset переводит опубликованное файловое смещение в смещение образа.
func ImageOffset(fileOffset int) int { return fileOffset - HeaderSize }

// Files — набор оригинальных файлов игры.
type Files struct {
	// ExePath — путь к DAVE.EXE (сжатому или нет).
	ExePath string
	// EgaPath — путь к EGADAVE.DAV.
	EgaPath string

	// Image — загрузочный образ EXE, уже распакованный при необходимости.
	Image []byte
	// Ega — содержимое EGADAVE.DAV целиком.
	Ega []byte

	// WasPacked сообщает, пришлось ли распаковывать LZEXE.
	WasPacked bool
	// ExeMD5 — контрольная сумма исходного файла EXE.
	ExeMD5 string
	// EgaMD5 — контрольная сумма EGADAVE.DAV.
	EgaMD5 string
	// ExeSize — размер исходного файла EXE на диске.
	ExeSize int
}

// exeCandidates — как обычно называют главный файл игры.
// Регистр разный, потому что DOS был к нему равнодушен, а Unix — нет.
var exeCandidates = []string{
	"DAVE.EXE", "dave.exe", "DAVE.PACKED.EXE", "Dave.exe",
}

var egaCandidates = []string{
	"EGADAVE.DAV", "egadave.dav", "EgaDave.dav",
}

// ErrNotFound означает, что оригинальных файлов в каталоге нет.
var ErrNotFound = errors.New("оригинальные файлы игры не найдены")

// Load находит файлы в каталоге dir, читает их и проверяет.
func Load(dir string) (*Files, error) {
	exePath, err := findFirst(dir, exeCandidates)
	if err != nil {
		return nil, fmt.Errorf("%w: нет DAVE.EXE в %s", ErrNotFound, dir)
	}

	raw, err := os.ReadFile(exePath)
	if err != nil {
		return nil, fmt.Errorf("чтение %s: %w", exePath, err)
	}

	image, wasPacked, err := lzexe.LoadModule(raw)
	if err != nil {
		return nil, fmt.Errorf("разбор %s: %w", exePath, err)
	}

	f := &Files{
		ExePath:   exePath,
		Image:     image,
		WasPacked: wasPacked,
		ExeMD5:    checksum(raw),
		ExeSize:   len(raw),
	}

	// EGADAVE.DAV не обязателен: без него просто не будет EGA-режима.
	if egaPath, err := findFirst(dir, egaCandidates); err == nil {
		ega, err := os.ReadFile(egaPath)
		if err != nil {
			return nil, fmt.Errorf("чтение %s: %w", egaPath, err)
		}
		f.EgaPath = egaPath
		f.Ega = ega
		f.EgaMD5 = checksum(ega)
	}

	if err := f.Validate(); err != nil {
		return f, err
	}
	return f, nil
}

// Validate проверяет, что перед нами действительно Dangerous Dave.
//
// Формальная сверка контрольной суммы тут не годится: копий игры в сети
// множество, и они слегка разные. Поэтому проверяем по существу — лежат ли по
// известным смещениям осмысленные данные.
func (f *Files) Validate() error {
	off := ImageOffset(LevelsFileOffset)
	need := off + LevelSize*LevelCount
	if off < 0 || need > len(f.Image) {
		return fmt.Errorf("образ слишком мал (%d байт): уровни должны занимать байты %d..%d",
			len(f.Image), off, need)
	}

	// Тайлов в игре меньше 160, так что байт со значением 200 в карте уровня
	// означает, что мы читаем не то место.
	for lv := 0; lv < LevelCount; lv++ {
		base := off + lv*LevelSize + 256
		tiles := f.Image[base : base+1000]
		var zeros int
		for _, t := range tiles {
			if t > 158 {
				return fmt.Errorf("уровень %d: тайл %d выходит за пределы тайлсета — похоже, это не DAVE.EXE",
					lv+1, t)
			}
			if t == 0 {
				zeros++
			}
		}
		// Уровень целиком из пустоты или целиком из стен — тоже дурной знак.
		if zeros == len(tiles) {
			return fmt.Errorf("уровень %d пуст — похоже, это не DAVE.EXE", lv+1)
		}
	}

	if f.Ega != nil {
		if len(f.Ega) < 8 {
			return fmt.Errorf("EGADAVE.DAV слишком короткий: %d байт", len(f.Ega))
		}
		count := binary.LittleEndian.Uint32(f.Ega)
		if count == 0 || int(4+count*4) > len(f.Ega) {
			return fmt.Errorf("EGADAVE.DAV: неправдоподобное число тайлов %d", count)
		}
	}
	return nil
}

// Report возвращает человекочитаемый отчёт о найденных файлах.
//
// Текст латиницей: отчёт показывается на экране игры встроенным растровым
// шрифтом, а он кириллицы не знает.
func (f *Files) Report() []string {
	packed := "not packed"
	if f.WasPacked {
		packed = "LZEXE packed -> unpacked by us"
	}
	lines := []string{
		fmt.Sprintf("EXE : %s", filepath.Base(f.ExePath)),
		fmt.Sprintf("      %d bytes, %s", f.ExeSize, packed),
		fmt.Sprintf("      md5 %s", f.ExeMD5),
		fmt.Sprintf("      load image %d bytes", len(f.Image)),
	}
	if f.Ega != nil {
		lines = append(lines,
			fmt.Sprintf("EGA : %s", filepath.Base(f.EgaPath)),
			fmt.Sprintf("      %d bytes, %d tiles",
				len(f.Ega), binary.LittleEndian.Uint32(f.Ega)),
		)
	} else {
		lines = append(lines, "EGA : missing (EGA video mode unavailable)")
	}
	lines = append(lines,
		"",
		fmt.Sprintf("LEVELS: %d x %d bytes at image 0x%X",
			LevelCount, LevelSize, ImageOffset(LevelsFileOffset)),
	)
	return lines
}

func findFirst(dir string, names []string) (string, error) {
	for _, n := range names {
		p := filepath.Join(dir, n)
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", ErrNotFound
}

func checksum(data []byte) string {
	sum := md5.Sum(data)
	return hex.EncodeToString(sum[:])
}
