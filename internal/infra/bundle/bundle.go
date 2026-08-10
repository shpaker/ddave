// Package bundle отвечает на вопрос «где лежат ресурсы игры».
//
// На настольной машине это обычные каталоги рядом с исполняемым файлом:
// assets/ и configs/. В браузере никаких каталогов нет, поэтому там те же
// файлы приезжают вшитыми в сам wasm-модуль. Всё остальное приложение об этой
// разнице не знает и просто читает io/fs.
package bundle

import "io/fs"

// Каталоги внутри файловой системы ресурсов.
const (
	AssetsDir  = "assets"
	ConfigsDir = "configs"
	LevelsDir  = "assets/levels"
	SoundsDir  = "assets/sounds"
)

// Config возвращает путь к файлу конфигурации внутри FS.
func Config(name string) string { return ConfigsDir + "/" + name }

// Exists сообщает, есть ли такой файл в файловой системе ресурсов.
func Exists(fsys fs.FS, name string) bool {
	f, err := fsys.Open(name)
	if err != nil {
		return false
	}
	_ = f.Close()
	return true
}
