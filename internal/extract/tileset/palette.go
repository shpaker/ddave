package tileset

import (
	"fmt"
	"image/color"
)

// VGAPaletteFileOffset — где в DAVE.EXE лежит палитра VGA.
//
// Забавно, что она приткнута вплотную перед таблицей уровней: 768 байт
// палитры заканчиваются ровно там, где начинается первый уровень (0x26E0A).
const (
	VGAPaletteFileOffset = 0x26B0A
	VGAPaletteSize       = 256 * 3
)

// DecodeVGAPalette читает 256-цветную палитру из образа EXE.
//
// Компоненты хранятся так, как их принимал видеочип: шесть бит на канал,
// значения 0..63. У VGA цифро-аналоговый преобразователь был именно
// шестибитным, отсюда знаменитые «262144 цвета, из них 256 одновременно».
// Растягиваем в привычные 0..255 умножением, а не сдвигом: сдвиг дал бы
// вместо чистого белого блёклый 252,252,252.
func DecodeVGAPalette(image []byte, headerSize int) (color.Palette, error) {
	off := VGAPaletteFileOffset - headerSize
	if off < 0 || off+VGAPaletteSize > len(image) {
		return nil, fmt.Errorf("палитра за пределами образа: %d..%d при длине %d",
			off, off+VGAPaletteSize, len(image))
	}
	raw := image[off : off+VGAPaletteSize]

	pal := make(color.Palette, 256)
	for i := 0; i < 256; i++ {
		r, g, b := raw[i*3], raw[i*3+1], raw[i*3+2]
		if r > 63 || g > 63 || b > 63 {
			return nil, fmt.Errorf("цвет %d вне шестибитного диапазона: %d,%d,%d", i, r, g, b)
		}
		pal[i] = color.RGBA{
			R: scale6to8(r),
			G: scale6to8(g),
			B: scale6to8(b),
			A: 255,
		}
	}
	return pal, nil
}

// scale6to8 растягивает шестибитное значение VGA в честные восемь бит.
func scale6to8(v byte) uint8 {
	return uint8((int(v)*255 + 31) / 63)
}
