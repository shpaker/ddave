//go:build js

package bundle

import (
	"embed"
	"io/fs"
)

// data — ресурсы, вшитые в wasm-модуль.
//
// Каталог наполняется перед сборкой: `make wasm` копирует туда assets/ и
// configs/. В репозитории он пуст (лежит только заглушка), потому что
// содержимое assets/ извлекается из оригинального DAVE.EXE и чужим данным
// в репозитории не место.
//
//go:embed all:data
var data embed.FS

// FS возвращает вшитые ресурсы. Аргумент игнорируется: в браузере
// файловой системы нет, брать больше неоткуда.
func FS(string) fs.FS {
	sub, err := fs.Sub(data, "data")
	if err != nil {
		// Такое возможно только если каталог data не попал в сборку.
		return data
	}
	return sub
}

// Embedded сообщает, что ресурсы вшиты в бинарник.
func Embedded() bool { return true }
