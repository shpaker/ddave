package tileset

import (
	"encoding/binary"
	"fmt"
	"image/color"

	"github.com/shpaker/dddave/internal/extract/rle"
)

// Смещения графики внутри файла DAVE.EXE (не образа!).
//
// Взяты из ModdingWiki и подтверждены на нашей копии: по этим адресам лежат
// сжатые блоки, каждый со своей таблицей смещений внутри.
const (
	CGATilesFileOffset = 0x0c620
	CGATilesSize       = 0x5AD0
	VGATilesFileOffset = 0x120f0
	VGATilesSize       = 0xA3F0
)

// vgaFixedChunk — размер тайла 16x16 при байте на пиксель.
const vgaFixedChunk = 16 * 16

// cgaFixedChunk — размер тайла 16x16 при двух битах на пиксель.
const cgaFixedChunk = 16 * 16 * 2 / 8

// container разбирает общий для всех режимов контейнер:
// число картинок, таблица смещений, данные.
func container(blob []byte) ([][]byte, error) {
	if len(blob) < 8 {
		return nil, fmt.Errorf("блок слишком мал: %d байт", len(blob))
	}
	count := int(binary.LittleEndian.Uint32(blob))
	if count <= 0 || 4+count*4 > len(blob) {
		return nil, fmt.Errorf("неправдоподобное число картинок: %d", count)
	}
	offsets := make([]int, count)
	for i := range offsets {
		offsets[i] = int(binary.LittleEndian.Uint32(blob[4+i*4:]))
	}

	chunks := make([][]byte, count)
	for i := 0; i < count; i++ {
		start := offsets[i]
		end := len(blob)
		if i+1 < count {
			end = offsets[i+1]
		}
		if start < 0 || end > len(blob) || start > end {
			return nil, fmt.Errorf("картинка %d: неверные границы %d..%d", i, start, end)
		}
		chunks[i] = blob[start:end]
	}
	return chunks, nil
}

// DecodeVGA разбирает VGA-тайлсет из загрузочного образа EXE.
//
// Формат самый простой из трёх: байт на пиксель, никаких плоскостей. Именно
// так работала VGA в режиме 13h — линейный кадровый буфер, где пиксель это
// просто индекс в палитре. После жонглирования битовыми плоскостями EGA это
// казалось программистам подарком судьбы.
func DecodeVGA(image []byte, imageOffset int, pal color.Palette) (*Set, error) {
	if imageOffset < 0 || imageOffset+VGATilesSize > len(image) {
		return nil, fmt.Errorf("VGA-блок за пределами образа: %d", imageOffset)
	}
	blob, err := rle.Decompress(image[imageOffset : imageOffset+VGATilesSize])
	if err != nil {
		return nil, fmt.Errorf("распаковка VGA-блока: %w", err)
	}
	chunks, err := container(blob)
	if err != nil {
		return nil, fmt.Errorf("VGA-контейнер: %w", err)
	}

	set := &Set{Mode: ModeVGA, Tiles: make([]Tile, len(chunks)), Palette: pal}
	for i, c := range chunks {
		t, err := decodeVGAChunk(c)
		if err != nil {
			// Хвостовые записи контейнера — не картинки, а служебные данные;
			// подставляем пустой тайл, чтобы не терять нумерацию.
			set.Tiles[i] = Tile{W: 1, H: 1, Pix: []byte{0}}
			continue
		}
		set.Tiles[i] = t
	}
	return set, nil
}

func decodeVGAChunk(chunk []byte) (Tile, error) {
	if len(chunk) == vgaFixedChunk {
		pix := make([]byte, vgaFixedChunk)
		copy(pix, chunk)
		return Tile{W: 16, H: 16, Pix: pix}, nil
	}
	if len(chunk) < 4 {
		return Tile{}, fmt.Errorf("чанк короче заголовка")
	}
	// В VGA размеры записаны как есть, без хитростей EGA.
	w := int(binary.LittleEndian.Uint16(chunk))
	h := int(binary.LittleEndian.Uint16(chunk[2:]))
	body := chunk[4:]

	// А у последних десяти чанков — цифр счёта — размеры записаны наоборот,
	// старшим байтом вперёд: вместо «08 00» там лежит «00 08». Похоже на
	// недосмотр в инструментарии, которым Ромеро готовил ресурсы: цифры
	// явно паковались отдельным проходом. Распознаём и такой вариант.
	if w*h != len(body) {
		bw := int(binary.BigEndian.Uint16(chunk))
		bh := int(binary.BigEndian.Uint16(chunk[2:]))
		if bw > 0 && bh > 0 && bw*bh == len(body) {
			w, h = bw, bh
		}
	}

	if w <= 0 || h <= 0 || w > 512 || h > 512 || w*h > len(body) {
		return Tile{}, fmt.Errorf("неправдоподобный размер %dx%d при %d байтах", w, h, len(body))
	}
	pix := make([]byte, w*h)
	copy(pix, body[:w*h])
	return Tile{W: w, H: h, Pix: pix}, nil
}

// CGAPalette — палитра CGA номер 1, яркая версия.
//
// Тот самый набор, над которым до сих пор смеются: чёрный, ядовито-бирюзовый,
// кричаще-пурпурный и белый. Выбора у художника не было — CGA умела показывать
// ровно четыре цвета за раз, и палитры были жёстко зашиты в железо.
var CGAPalette = color.Palette{
	color.RGBA{0x00, 0x00, 0x00, 0xFF},
	color.RGBA{0x55, 0xFF, 0xFF, 0xFF},
	color.RGBA{0xFF, 0x55, 0xFF, 0xFF},
	color.RGBA{0xFF, 0xFF, 0xFF, 0xFF},
}

// DecodeCGA разбирает CGA-тайлсет из загрузочного образа EXE.
//
// Два бита на пиксель, четыре пикселя в байте, старшие биты — левее.
func DecodeCGA(image []byte, imageOffset int) (*Set, error) {
	if imageOffset < 0 || imageOffset+CGATilesSize > len(image) {
		return nil, fmt.Errorf("CGA-блок за пределами образа: %d", imageOffset)
	}
	blob, err := rle.Decompress(image[imageOffset : imageOffset+CGATilesSize])
	if err != nil {
		return nil, fmt.Errorf("распаковка CGA-блока: %w", err)
	}
	chunks, err := container(blob)
	if err != nil {
		return nil, fmt.Errorf("CGA-контейнер: %w", err)
	}

	set := &Set{Mode: ModeCGA, Tiles: make([]Tile, len(chunks)), Palette: CGAPalette}
	for i, c := range chunks {
		t, err := decodeCGAChunk(c)
		if err != nil {
			set.Tiles[i] = Tile{W: 1, H: 1, Pix: []byte{0}}
			continue
		}
		set.Tiles[i] = t
	}
	return set, nil
}

func decodeCGAChunk(chunk []byte) (Tile, error) {
	w, h := 16, 16
	body := chunk

	if len(chunk) != cgaFixedChunk {
		if len(chunk) < 4 {
			return Tile{}, fmt.Errorf("чанк короче заголовка")
		}
		w = int(binary.LittleEndian.Uint16(chunk)) + 1
		h = int(binary.LittleEndian.Uint16(chunk[2:])) + 1
		body = chunk[4:]
	}
	if w <= 0 || h <= 0 || w > 512 || h > 512 {
		return Tile{}, fmt.Errorf("неправдоподобный размер %dx%d", w, h)
	}

	rowBytes := (w + 3) / 4
	if len(body) < rowBytes*h {
		return Tile{}, fmt.Errorf("данных %d, нужно %d для %dx%d",
			len(body), rowBytes*h, w, h)
	}

	pix := make([]byte, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			b := body[y*rowBytes+x/4]
			// Пиксели упакованы парами бит, старшая пара — самая левая.
			shift := uint(6 - 2*(x%4))
			pix[y*w+x] = (b >> shift) & 0x03
		}
	}
	return Tile{W: w, H: h, Pix: pix}, nil
}
