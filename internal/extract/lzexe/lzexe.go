// Package lzexe распаковывает DOS-овские EXE, сжатые упаковщиком LZEXE
// версий 0.90 и 0.91.
//
// Немного истории. LZEXE написал в 1989 году француз Фабрис Беллар — тот
// самый, который позже подарит миру FFmpeg и QEMU. Упаковщик приделывал к
// программе крошечный распаковщик и ужимал её примерно вдвое: DAVE.EXE из
// 172 килобайт превращался в 76. В эпоху, когда игра ехала к покупателю на
// дискете в 360 килобайт, это было не оптимизацией, а вопросом жизни.
//
// Для нас это значит вот что: почти любая копия Dangerous Dave из сети —
// сжатая, и по каноническим смещениям в ней лежит не графика, а машинный код
// распаковщика. Поэтому экстрактор обязан уметь разжимать образ сам.
package lzexe

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// ErrNotPacked означает, что файл не сжат LZEXE. Это не беда: значит,
// работать можно прямо с ним.
var ErrNotPacked = errors.New("файл не сжат LZEXE")

// Version — версия упаковщика.
type Version int

// Версии LZEXE, которые мы понимаем.
const (
	V090 Version = 90
	V091 Version = 91
)

// headerWords — сколько 16-битных слов занимает заголовок MZ.
const headerWords = 0x10

// Detect определяет, сжат ли образ, и какой версией упаковщика.
//
// Сигнатура «LZ09»/«LZ91» лежит в зарезервированном поле заголовка MZ по
// смещению 0x1C — том самом, которое обычная программа не использует.
func Detect(data []byte) (Version, error) {
	if len(data) < 0x20 {
		return 0, fmt.Errorf("файл слишком короткий для EXE: %d байт", len(data))
	}
	if !(data[0] == 'M' && data[1] == 'Z') && !(data[0] == 'Z' && data[1] == 'M') {
		return 0, fmt.Errorf("это не EXE: нет сигнатуры MZ")
	}

	h := readHeader(data)
	// e_lfarlc должен указывать на 0x1c, а номер оверлея быть нулевым —
	// так LZEXE помечает свои файлы.
	if h[0x0c] != 0x1c || h[0x0d] != 0 {
		return 0, ErrNotPacked
	}

	switch string(data[0x1c:0x20]) {
	case "LZ09":
		return V090, nil
	case "LZ91":
		return V091, nil
	default:
		return 0, ErrNotPacked
	}
}

// LoadModule возвращает загрузочный образ EXE — то есть файл без заголовка.
//
// Если файл сжат, образ получается распаковкой; если нет — просто отрезанием
// заголовка. Именно с образом дальше работает экстрактор: все известные
// смещения данных Dangerous Dave отсчитываются от начала образа, а не файла,
// и потому не зависят от того, какой утилитой и когда файл разжимали.
func LoadModule(data []byte) ([]byte, bool, error) {
	ver, err := Detect(data)
	switch {
	case errors.Is(err, ErrNotPacked):
		h := readHeader(data)
		start := int(h[4]) << 4
		if start > len(data) {
			return nil, false, fmt.Errorf("заголовок EXE (%d) длиннее файла (%d)", start, len(data))
		}
		out := make([]byte, len(data)-start)
		copy(out, data[start:])
		return out, false, nil
	case err != nil:
		return nil, false, err
	}

	out, err := decompress(data, ver)
	if err != nil {
		return nil, false, fmt.Errorf("распаковка LZEXE %d: %w", ver, err)
	}
	return out, true, nil
}

// readHeader читает 16 слов заголовка MZ.
func readHeader(data []byte) [headerWords]uint16 {
	var h [headerWords]uint16
	for i := range h {
		h[i] = binary.LittleEndian.Uint16(data[i*2:])
	}
	return h
}

// decompress разжимает сжатый образ.
func decompress(data []byte, _ Version) ([]byte, error) {
	h := readHeader(data)

	headerParas := int(h[4]) // e_cparhdr — размер заголовка в параграфах
	csPara := int(h[0x0b])   // e_cs — сегмент распаковщика
	infoAt := (csPara + headerParas) << 4

	if infoAt+16 > len(data) {
		return nil, fmt.Errorf("блок информации за пределами файла (%d > %d)", infoAt+16, len(data))
	}

	// Восемь слов служебной информации в начале распаковщика.
	// Нас интересует только пятое — размер сжатого образа в параграфах.
	var info [8]uint16
	for i := range info {
		info[i] = binary.LittleEndian.Uint16(data[infoAt+i*2:])
	}
	compressedParas := int(info[4])

	start := (csPara - compressedParas + headerParas) << 4
	if start < 0 || start >= len(data) {
		return nil, fmt.Errorf("начало сжатых данных вне файла: %d", start)
	}

	src := &reader{data: data, pos: start}
	bits, err := newBitstream(src)
	if err != nil {
		return nil, err
	}

	// Ёмкость с запасом: LZEXE обычно жмёт примерно вдвое.
	out := make([]byte, 0, len(data)*3)

	for {
		b, err := bits.bit()
		if err != nil {
			return nil, err
		}
		if b == 1 {
			// Одиночный байт как есть.
			v, err := src.readByte()
			if err != nil {
				return nil, err
			}
			out = append(out, v)
			continue
		}

		var span int16
		var length int

		b, err = bits.bit()
		if err != nil {
			return nil, err
		}
		if b == 0 {
			// Короткая ссылка: длина 2..5, смещение -256..-1.
			hi, err := bits.bit()
			if err != nil {
				return nil, err
			}
			lo, err := bits.bit()
			if err != nil {
				return nil, err
			}
			// Скобки обязательны: в Go «+» связывает крепче, чем «|».
			length = (hi<<1 | lo) + 2

			v, err := src.readByte()
			if err != nil {
				return nil, err
			}
			span = int16(uint16(v) | 0xff00)
		} else {
			// Длинная ссылка: 13-битное смещение, длина в трёх младших битах.
			lowByte, err := src.readByte()
			if err != nil {
				return nil, err
			}
			hiByte, err := src.readByte()
			if err != nil {
				return nil, err
			}
			s := uint16(lowByte) | (uint16(hiByte&0xf8) << 5) | 0xe000
			span = int16(s)
			length = int(hiByte&0x07) + 2

			if length == 2 {
				// Расширенная форма: длина отдельным байтом.
				v, err := src.readByte()
				if err != nil {
					return nil, err
				}
				switch v {
				case 0:
					// Конец сжатого образа.
					return out, nil
				case 1:
					// Смена сегмента — данных не порождает.
					continue
				default:
					length = int(v) + 1
				}
			}
		}

		// Копируем из уже распакованного назад по span.
		for ; length > 0; length-- {
			idx := len(out) + int(span)
			if idx < 0 || idx >= len(out) {
				return nil, fmt.Errorf("ссылка за пределы распакованных данных: %d (длина %d)", idx, len(out))
			}
			out = append(out, out[idx])
		}
	}
}

// reader — курсор по исходным данным.
type reader struct {
	data []byte
	pos  int
}

func (r *reader) readByte() (byte, error) {
	if r.pos >= len(r.data) {
		return 0, errors.New("сжатые данные оборвались")
	}
	v := r.data[r.pos]
	r.pos++
	return v, nil
}

func (r *reader) readWord() (uint16, error) {
	if r.pos+2 > len(r.data) {
		return 0, errors.New("сжатые данные оборвались на слове")
	}
	v := binary.LittleEndian.Uint16(r.data[r.pos:])
	r.pos += 2
	return v, nil
}

// bitstream выдаёт биты управляющего потока.
//
// Биты пакуются в 16-битные слова и читаются с младшего — так было дешевле
// всего разбирать поток на 8086, где сдвиг на единицу стоил один такт.
type bitstream struct {
	src   *reader
	buf   uint16
	count int
}

func newBitstream(src *reader) (*bitstream, error) {
	w, err := src.readWord()
	if err != nil {
		return nil, err
	}
	return &bitstream{src: src, buf: w, count: 16}, nil
}

func (b *bitstream) bit() (int, error) {
	v := int(b.buf & 1)
	b.count--
	if b.count == 0 {
		w, err := b.src.readWord()
		if err != nil {
			return 0, err
		}
		b.buf = w
		b.count = 16
	} else {
		b.buf >>= 1
	}
	return v, nil
}
