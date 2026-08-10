// Package rle распаковывает данные, сжатые тем же простеньким RLE, что
// применялся в Commander Keen 1-3.
//
// Забавная деталь для понимания эпохи: Dangerous Dave вышел в 1990-м, Keen —
// в конце того же года, и метод сжатия у них общий. Ничего удивительного: обе
// игры вышли из одной комнаты в Шривпорте, где сидели Ромеро, Кармак и Холл,
// и код кочевал из проекта в проект. По сути это первое поколение того самого
// «движка», который через три года станет Doom.
//
// Алгоритм на редкость бесхитростный: старший бит управляющего байта говорит,
// копировать ли следующие N байт как есть или повторить один байт N раз.
package rle

import (
	"encoding/binary"
	"fmt"
)

// Decompress разжимает блок.
//
// Формат: UINT32LE с размером результата, затем поток управляющих байт.
func Decompress(data []byte) ([]byte, error) {
	if len(data) < 4 {
		return nil, fmt.Errorf("блок короче заголовка: %d байт", len(data))
	}
	want := int(binary.LittleEndian.Uint32(data))
	if want < 0 || want > 1<<26 {
		return nil, fmt.Errorf("неправдоподобный размер после распаковки: %d", want)
	}

	out := make([]byte, 0, want)
	pos := 4

	for len(out) < want {
		if pos >= len(data) {
			return nil, fmt.Errorf("данные оборвались: распаковано %d из %d", len(out), want)
		}
		ctrl := data[pos]
		pos++

		if ctrl&0x80 != 0 {
			// Старший бит: скопировать следующие N байт без изменений.
			n := int(ctrl&0x7F) + 1
			if pos+n > len(data) {
				n = len(data) - pos
				if n <= 0 {
					return nil, fmt.Errorf("данные оборвались на копировании")
				}
			}
			out = append(out, data[pos:pos+n]...)
			pos += n
		} else {
			// Иначе: повторить следующий байт N раз.
			if pos >= len(data) {
				return nil, fmt.Errorf("данные оборвались на повторе")
			}
			n := int(ctrl) + 3
			b := data[pos]
			pos++
			for i := 0; i < n; i++ {
				out = append(out, b)
			}
		}
	}

	// Последняя серия может выскочить за объявленный размер — подрезаем.
	if len(out) > want {
		out = out[:want]
	}
	return out, nil
}
