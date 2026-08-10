//go:build !js

package bundle

import (
	"io/fs"
	"os"
)

// FS возвращает ресурсы с диска — из каталога, откуда запущена игра.
//
// root задаёт корень; пустая строка означает текущий каталог. Так можно
// запустить игру из любого места, указав, где лежат assets/ и configs/.
func FS(root string) fs.FS {
	if root == "" {
		root = "."
	}
	return os.DirFS(root)
}

// Embedded сообщает, что ресурсы вшиты в бинарник. На настольной сборке — нет.
func Embedded() bool { return false }
