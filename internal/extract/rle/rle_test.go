package rle

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// pack собирает блок с заголовком размера.
func pack(size int, body ...byte) []byte {
	out := make([]byte, 4)
	binary.LittleEndian.PutUint32(out, uint32(size))
	return append(out, body...)
}

func TestDecompressLiteral(t *testing.T) {
	// 0x80 => скопировать 1 байт как есть.
	got, err := Decompress(pack(1, 0x80, 0xAA))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, []byte{0xAA}) {
		t.Errorf("получили % X", got)
	}
}

func TestDecompressRun(t *testing.T) {
	// 0x00 => повторить следующий байт 3 раза.
	got, err := Decompress(pack(3, 0x00, 0x11))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, []byte{0x11, 0x11, 0x11}) {
		t.Errorf("получили % X", got)
	}
}

// Пример прямо из документации формата.
func TestDecompressDocExample(t *testing.T) {
	body := []byte{
		0x80, 0xAA, // скопировать AA
		0x00, 0x00, // три нуля
		0x81, 0xBB, 0xCC, // скопировать BB CC
		0x05, 0xDD, // восемь раз DD
	}
	want := []byte{
		0xAA,
		0x00, 0x00, 0x00,
		0xBB, 0xCC,
		0xDD, 0xDD, 0xDD, 0xDD, 0xDD, 0xDD, 0xDD, 0xDD,
	}
	got, err := Decompress(pack(len(want), body...))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("получили % X\nхотели   % X", got, want)
	}
}

func TestDecompressTrimsOverrun(t *testing.T) {
	// Последняя серия перебирает объявленный размер — лишнее надо срезать.
	// В оригинальных данных VGA такое встречается на самом деле.
	got, err := Decompress(pack(5, 0x05, 0xEE))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 5 {
		t.Errorf("длина %d, хотели ровно 5", len(got))
	}
}

func TestDecompressErrors(t *testing.T) {
	if _, err := Decompress([]byte{1, 2}); err == nil {
		t.Error("на огрызке ждали ошибку")
	}
	if _, err := Decompress(pack(100, 0x00)); err == nil {
		t.Error("на оборванных данных ждали ошибку")
	}
}
