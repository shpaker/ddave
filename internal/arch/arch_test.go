// Package arch не содержит кода — только тест, стерегущий направление
// зависимостей между слоями.
//
// Это дешёвая страховка: чистая архитектура разваливается не одним махом, а
// одним «ну я только тут разочек импортну ebiten в домен». Пусть за этим
// следит CI, а не человеческая бдительность.
package arch

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const modulePath = "github.com/shpaker/dddave"

// layerRule описывает, что конкретному слою импортировать запрещено.
type layerRule struct {
	// dir — каталог слоя относительно корня репозитория.
	dir string
	// forbidden — подстроки путей импорта, которых в этом слое быть не должно.
	forbidden []string
	// why — человеческое объяснение, попадающее в текст ошибки.
	why string
}

// Зависимости направлены строго внутрь: infra -> adapter -> usecase -> domain.
var rules = []layerRule{
	{
		dir: "internal/domain",
		forbidden: []string{
			"github.com/hajimehoshi/ebiten",
			"github.com/BurntSushi/toml",
			modulePath + "/internal/infra",
			modulePath + "/internal/adapter",
			modulePath + "/internal/usecase",
			modulePath + "/internal/extract",
			"os", "net", "image", "path/filepath",
		},
		why: "домен обязан быть чистым: ни движка, ни файлов, ни картинок",
	},
	{
		// Физика не имеет права знать, какой картинкой рисуют Дэйва.
		// Спрайт в CGA, EGA и VGA разной ширины, а столкновения обязаны
		// считаться одинаково — только по хитбоксу из конфига.
		dir:       "internal/domain/game",
		forbidden: []string{modulePath + "/internal/domain/sprites"},
		why:       "коллизии считаются по хитбоксу, а не по размеру спрайта",
	},
	{
		dir: "internal/usecase",
		forbidden: []string{
			"github.com/hajimehoshi/ebiten",
			modulePath + "/internal/infra",
			modulePath + "/internal/adapter",
			"image",
		},
		why: "сценарии не должны знать ни про движок, ни про конкретные адаптеры",
	},
	{
		dir: "internal/port",
		forbidden: []string{
			"github.com/hajimehoshi/ebiten",
			modulePath + "/internal/infra",
			modulePath + "/internal/adapter",
		},
		why: "порты — это интерфейсы, они не знают своих реализаций",
	},
}

func TestLayerDependencies(t *testing.T) {
	root := repoRoot(t)

	for _, rule := range rules {
		dir := filepath.Join(root, rule.dir)
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			t.Logf("слой %s ещё не создан — пропускаем", rule.dir)
			continue
		}

		err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") {
				return nil
			}
			// Тесты слоя могут импортировать чуть больше — например,
			// "os" для чтения тестовых данных.
			if strings.HasSuffix(path, "_test.go") {
				return nil
			}

			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			for _, imp := range file.Imports {
				got := strings.Trim(imp.Path.Value, `"`)
				for _, bad := range rule.forbidden {
					if got == bad || strings.HasPrefix(got, bad+"/") {
						rel, _ := filepath.Rel(root, path)
						t.Errorf("%s импортирует %q — нельзя.\n  Правило слоя %s: %s",
							rel, got, rule.dir, rule.why)
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatalf("обход %s: %v", rule.dir, err)
		}
	}
}

// repoRoot поднимается вверх до каталога с go.mod.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for i := 0; i < 10; i++ {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	t.Fatal("не нашли go.mod — где корень репозитория?")
	return ""
}
