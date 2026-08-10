// Package sound достаёт из DAVE.EXE звуки PC-спикера и превращает их в WAV.
//
// Немного о том, что мы вообще извлекаем. У IBM PC не было звуковой карты —
// был динамик, подключённый к таймеру. Программа задавала таймеру делитель, и
// динамик начинал пищать на частоте 1193182/делитель. Никаких сэмплов, никакой
// громкости: только частота и тишина. Поэтому формат и называется «обратная
// частота» — в файле лежат не герцы, а делители.
//
// Отсюда же узнаваемое звучание всей эпохи: писк, скрип и щелчки, из которых
// composers ухитрялись лепить мелодии.
package sound

import (
	"encoding/binary"
	"fmt"
	"strings"
)

// Смещение и размер блока звуков в файле DAVE.EXE.
const (
	SoundsFileOffset = 0x1C4E0
	SoundsSize       = 0x12A0
)

// pitTimerFrequency — тактовая частота таймера IBM PC.
//
// 1 193 182 герца — это 315/88 мегагерца, поделённые на 12. Число выглядит
// случайным, но оно родом из телевидения: инженеры IBM взяли готовый дешёвый
// кварц на 14,31818 МГц, применявшийся в цветном NTSC-телевидении.
const pitTimerFrequency = 1193182

// updateRate — сколько значений частоты проигрывается в секунду.
//
// Игры этого семейства обновляли динамик по прерыванию таймера, обычно 140 раз
// в секунду.
const updateRate = 140

// Sound — один звуковой эффект.
type Sound struct {
	// Name — имя из файла: HitWall, Falling, OUCH! и прочие.
	Name string
	// Priority — приоритет: звук с большим числом перебивает меньший.
	Priority int
	// Rate — заявленная скорость обновления.
	Rate int
	// Divisors — последовательность делителей частоты. Ноль означает тишину.
	Divisors []uint16
}

// Duration возвращает длительность звука в секундах.
func (s Sound) Duration() float64 {
	return float64(len(s.Divisors)) / updateRate
}

// Extract разбирает блок звуков из загрузочного образа EXE.
func Extract(image []byte, headerSize int) ([]Sound, error) {
	off := SoundsFileOffset - headerSize
	if off < 0 || off+SoundsSize > len(image) {
		return nil, fmt.Errorf("блок звуков за пределами образа: %d", off)
	}
	data := image[off : off+SoundsSize]

	if string(data[:4]) != "SPK\x00" && string(data[:4]) != "SND\x00" {
		return nil, fmt.Errorf("не похоже на звуковой блок: сигнатура %q", data[:4])
	}

	// Число звуков в заголовке не записано, зато первая запись каталога
	// указывает, где каталог заканчивается: всё, что до первого звука,
	// и есть таблица записей по 16 байт.
	const headerLen = 0x10
	const entryLen = 16
	if len(data) < headerLen+entryLen {
		return nil, fmt.Errorf("блок звуков слишком мал: %d байт", len(data))
	}
	firstOffset := int(binary.LittleEndian.Uint16(data[headerLen:]))
	if firstOffset <= headerLen || firstOffset > len(data) {
		return nil, fmt.Errorf("неправдоподобное смещение первого звука: %d", firstOffset)
	}
	count := (firstOffset - headerLen) / entryLen

	sounds := make([]Sound, 0, count)
	for i := 0; i < count; i++ {
		e := headerLen + i*entryLen
		start := int(binary.LittleEndian.Uint16(data[e:]))
		if start <= 0 || start >= len(data) {
			continue
		}
		name := strings.TrimRight(string(data[e+4:e+16]), "\x00 ")

		s := Sound{
			Name:     name,
			Priority: int(data[e+2]),
			Rate:     int(data[e+3]),
		}
		// Читаем делители до маркера конца.
		for p := start; p+1 < len(data); p += 2 {
			v := binary.LittleEndian.Uint16(data[p:])
			if v == 0xFFFF {
				break
			}
			s.Divisors = append(s.Divisors, v)
		}
		if len(s.Divisors) == 0 {
			continue
		}
		// Больше полусотни слотов авторы сами пометили как «->UNUSED<-» —
		// заготовки под звуки, до которых не дошли руки. Трогательная деталь,
		// но в игру их тащить незачем.
		if strings.Contains(s.Name, "UNUSED") {
			continue
		}
		sounds = append(sounds, s)
	}
	if len(sounds) == 0 {
		return nil, fmt.Errorf("не удалось разобрать ни одного звука")
	}
	return sounds, nil
}

// Render превращает последовательность делителей в моно-PCM 16 бит.
//
// Динамик умел только квадратную волну — включён или выключен, — поэтому и
// синтезируем мы именно её. Громкость держим невысокой: оригинал в этом смысле
// был безжалостен, а мы всё-таки в наушниках.
func (s Sound) Render(sampleRate int, amplitude float64) []int16 {
	if sampleRate <= 0 {
		sampleRate = 44100
	}
	samplesPerStep := sampleRate / updateRate
	out := make([]int16, 0, samplesPerStep*len(s.Divisors))

	// Фаза сохраняется между шагами, иначе на стыках будут щелчки.
	phase := 0.0
	amp := int16(amplitude * 32767)

	for _, div := range s.Divisors {
		if div == 0 {
			// Тишина.
			for i := 0; i < samplesPerStep; i++ {
				out = append(out, 0)
			}
			phase = 0
			continue
		}
		freq := float64(pitTimerFrequency) / float64(div)
		step := freq / float64(sampleRate)
		for i := 0; i < samplesPerStep; i++ {
			phase += step
			if phase >= 1 {
				phase -= 1
			}
			if phase < 0.5 {
				out = append(out, amp)
			} else {
				out = append(out, -amp)
			}
		}
	}
	return out
}
