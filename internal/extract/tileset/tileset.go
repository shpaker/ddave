// Package tileset разбирает графику Dangerous Dave во всех трёх видеорежимах.
//
// Историческая справка, объясняющая, почему их три. 1990 год — редчайший момент,
// когда на столах одновременно стояли машины трёх поколений: CGA (4 цвета,
// 1981), EGA (16 цветов, 1984) и совсем свежая VGA (256 цветов, 1987).
// Dangerous Dave честно поддерживал все три и на старте выбирал лучший режим,
// до которого дотягивалось железо. Оригинал показывал ровно один набор; наш
// ремейк, раз уж все три лежат в файлах, будет уметь переключать их на лету.
package tileset

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
)

// Mode — набор графики.
type Mode string

// Наборы графики, которые понимает игра.
const (
	ModeCGA Mode = "cga"
	ModeEGA Mode = "ega"
	ModeVGA Mode = "vga"
)

// Tile — одна картинка тайлсета.
//
// Пиксели хранятся индексами палитры, по байту на пиксель: так проще и
// перекрашивать под другой видеорежим, и считать прозрачность.
type Tile struct {
	W, H int
	Pix  []byte
}

// At возвращает индекс цвета в точке (x, y).
func (t Tile) At(x, y int) byte {
	if x < 0 || y < 0 || x >= t.W || y >= t.H {
		return 0
	}
	return t.Pix[y*t.W+x]
}

// Set — весь тайлсет одного видеорежима.
type Set struct {
	Mode    Mode
	Tiles   []Tile
	Palette color.Palette
}

// EGAPalette — стандартные 16 цветов EGA.
//
// Те самые, которые знает в лицо каждый, кто застал DOS: тусклый набор из
// восьми «тёмных» цветов и восьми «ярких», где яркость включалась отдельным
// битом интенсивности.
var EGAPalette = color.Palette{
	color.RGBA{0x00, 0x00, 0x00, 0xFF}, // 0 чёрный
	color.RGBA{0x00, 0x00, 0xAA, 0xFF}, // 1 синий
	color.RGBA{0x00, 0xAA, 0x00, 0xFF}, // 2 зелёный
	color.RGBA{0x00, 0xAA, 0xAA, 0xFF}, // 3 бирюзовый
	color.RGBA{0xAA, 0x00, 0x00, 0xFF}, // 4 красный
	color.RGBA{0xAA, 0x00, 0xAA, 0xFF}, // 5 пурпурный
	color.RGBA{0xAA, 0x55, 0x00, 0xFF}, // 6 коричневый
	color.RGBA{0xAA, 0xAA, 0xAA, 0xFF}, // 7 светло-серый
	color.RGBA{0x55, 0x55, 0x55, 0xFF}, // 8 тёмно-серый
	color.RGBA{0x55, 0x55, 0xFF, 0xFF}, // 9 яркий синий
	color.RGBA{0x55, 0xFF, 0x55, 0xFF}, // 10 яркий зелёный
	color.RGBA{0x55, 0xFF, 0xFF, 0xFF}, // 11 яркий бирюзовый
	color.RGBA{0xFF, 0x55, 0x55, 0xFF}, // 12 яркий красный
	color.RGBA{0xFF, 0x55, 0xFF, 0xFF}, // 13 яркий пурпурный
	color.RGBA{0xFF, 0xFF, 0x55, 0xFF}, // 14 жёлтый
	color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}, // 15 белый
}

// FixedTileCount — сколько первых тайлов имеют фиксированный размер 16x16
// и хранятся без заголовка.
const FixedTileCount = 53

// fixedChunkSize — размер такого тайла в байтах: 16 строк по 4 плоскости
// шириной в 2 байта.
const fixedChunkSize = 128

// DecodeEGA разбирает содержимое EGADAVE.DAV.
//
// Формат: число тайлов, таблица смещений, дальше сами тайлы. Тайл в 128 байт —
// это картинка 16x16 без заголовка; у остальных впереди четыре байта с
// размерами, причём размеры записаны как «последний индекс», то есть на единицу
// меньше настоящих. Приём из мира ассемблера: цикл до нуля дешевле цикла до N.
func DecodeEGA(data []byte) (*Set, error) {
	if len(data) < 8 {
		return nil, fmt.Errorf("EGADAVE.DAV слишком короткий: %d байт", len(data))
	}
	count := int(binary.LittleEndian.Uint32(data))
	if count <= 0 || 4+count*4 > len(data) {
		return nil, fmt.Errorf("неправдоподобное число тайлов: %d", count)
	}

	offsets := make([]int, count)
	for i := range offsets {
		offsets[i] = int(binary.LittleEndian.Uint32(data[4+i*4:]))
	}

	set := &Set{Mode: ModeEGA, Tiles: make([]Tile, count), Palette: EGAPalette}
	for i := 0; i < count; i++ {
		start := offsets[i]
		end := len(data)
		if i+1 < count {
			end = offsets[i+1]
		}
		if start < 0 || end > len(data) || start > end {
			return nil, fmt.Errorf("тайл %d: неверные границы %d..%d", i, start, end)
		}

		tile, err := decodeEGAChunk(data[start:end])
		if err != nil {
			return nil, fmt.Errorf("тайл %d: %w", i, err)
		}
		set.Tiles[i] = tile
	}
	return set, nil
}

// decodeEGAChunk разбирает один тайл.
func decodeEGAChunk(chunk []byte) (Tile, error) {
	w, h := 16, 16
	body := chunk

	if len(chunk) != fixedChunkSize {
		if len(chunk) < 4 {
			return Tile{}, fmt.Errorf("чанк короче заголовка: %d байт", len(chunk))
		}
		// Размеры записаны на единицу меньше настоящих.
		w = int(binary.LittleEndian.Uint16(chunk)) + 1
		h = int(binary.LittleEndian.Uint16(chunk[2:])) + 1
		body = chunk[4:]
	}
	if w <= 0 || h <= 0 || w > 1024 || h > 1024 {
		return Tile{}, fmt.Errorf("неправдоподобный размер %dx%d", w, h)
	}

	rowBytes := (w + 7) / 8
	need := h * rowBytes * 4
	if len(body) < need {
		return Tile{}, fmt.Errorf("данных %d, а для %dx%d нужно %d", len(body), w, h, need)
	}

	return Tile{W: w, H: h, Pix: decodeRowPlanar(body, w, h, rowBytes)}, nil
}

// decodeRowPlanar разворачивает построчно-планарную EGA-картинку.
//
// Каждая строка хранится четырьмя порциями бит — по одной на канал
// интенсивности, красного, зелёного и синего. Так было устроено само железо:
// у EGA-карты четыре банка видеопамяти, и процессор писал в них параллельно.
func decodeRowPlanar(body []byte, w, h, rowBytes int) []byte {
	pix := make([]byte, w*h)
	// Плоскости идут в порядке I, R, G, B, а в индексе цвета биты
	// расположены как I=8, R=4, G=2, B=1.
	planeBit := [4]byte{8, 4, 2, 1}

	pos := 0
	for y := 0; y < h; y++ {
		for p := 0; p < 4; p++ {
			for bx := 0; bx < rowBytes; bx++ {
				b := body[pos]
				pos++
				for bit := 0; bit < 8; bit++ {
					x := bx*8 + bit
					if x >= w {
						continue
					}
					if b&(0x80>>bit) != 0 {
						pix[y*w+x] |= planeBit[p]
					}
				}
			}
		}
	}
	return pix
}

// Image превращает тайл в картинку с прозрачным нулевым цветом.
//
// Прозрачность по нулевому цвету — не выдумка: в оригинале спрайты рисовались
// через маску, а фон уровня был чёрным, так что чёрный пиксель спрайта и
// «дырка» в нём выглядели одинаково.
func (t Tile) Image(pal color.Palette, transparent bool) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, t.W, t.H))
	for y := 0; y < t.H; y++ {
		for x := 0; x < t.W; x++ {
			idx := t.Pix[y*t.W+x]
			if transparent && idx == 0 {
				continue // оставляем полностью прозрачным
			}
			var c color.Color = color.RGBA{0, 0, 0, 255}
			if int(idx) < len(pal) {
				c = pal[idx]
			}
			img.Set(x, y, c)
		}
	}
	return img
}
