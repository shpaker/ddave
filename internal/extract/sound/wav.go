package sound

import (
	"encoding/binary"
	"fmt"
	"os"
)

// WriteWAV сохраняет моно-PCM 16 бит в обычный WAV-файл.
//
// Пишем руками, без библиотек: заголовок WAV — это сорок четыре байта, и
// тянуть ради них зависимость было бы странно.
func WriteWAV(path string, samples []int16, sampleRate int) error {
	const (
		numChannels   = 1
		bitsPerSample = 16
	)
	dataSize := len(samples) * 2
	byteRate := sampleRate * numChannels * bitsPerSample / 8
	blockAlign := numChannels * bitsPerSample / 8

	buf := make([]byte, 0, 44+dataSize)
	put32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		buf = append(buf, b[:]...)
	}
	put16 := func(v uint16) {
		var b [2]byte
		binary.LittleEndian.PutUint16(b[:], v)
		buf = append(buf, b[:]...)
	}

	buf = append(buf, "RIFF"...)
	put32(uint32(36 + dataSize))
	buf = append(buf, "WAVE"...)

	buf = append(buf, "fmt "...)
	put32(16)                    // размер блока fmt
	put16(1)                     // PCM без сжатия
	put16(numChannels)           //
	put32(uint32(sampleRate))    //
	put32(uint32(byteRate))      //
	put16(uint16(blockAlign))    //
	put16(uint16(bitsPerSample)) //

	buf = append(buf, "data"...)
	put32(uint32(dataSize))
	for _, s := range samples {
		put16(uint16(s))
	}

	if err := os.WriteFile(path, buf, 0o644); err != nil {
		return fmt.Errorf("запись %s: %w", path, err)
	}
	return nil
}

// SafeFileName превращает имя звука из игры в имя файла.
//
// В оригинале звуки называются людскими именами вроде «OUCH!» и
// «Jump» — для файловой системы их надо слегка причесать.
func SafeFileName(name string) string {
	out := make([]rune, 0, len(name))
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			out = append(out, r)
		case r >= 'A' && r <= 'Z':
			out = append(out, r+('a'-'A'))
		case r == ' ', r == '_', r == '-':
			out = append(out, '_')
		}
	}
	if len(out) == 0 {
		return "sound"
	}
	return string(out)
}
