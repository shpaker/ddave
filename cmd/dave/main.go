// Команда dave — сама игра.
package main

import (
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"

	"github.com/BurntSushi/toml"

	"github.com/shpaker/dddave/internal/adapter/config"
	"github.com/shpaker/dddave/internal/adapter/levelrepo"
	"github.com/shpaker/dddave/internal/adapter/save"
	"github.com/shpaker/dddave/internal/domain/camera"
	"github.com/shpaker/dddave/internal/infra/app"
	"github.com/shpaker/dddave/internal/infra/assets"
	"github.com/shpaker/dddave/internal/infra/audio"
	"github.com/shpaker/dddave/internal/infra/bundle"
	"github.com/shpaker/dddave/internal/usecase/state"
)

func main() {
	root := flag.String("root", "", "каталог с assets/ и configs/ (по умолчанию текущий)")
	savePath := flag.String("save", "dddave-save.txt", "файл сохранения прогресса")
	flag.Parse()

	if err := run(*root, *savePath); err != nil {
		fmt.Fprintln(os.Stderr, "ошибка:", err)
		os.Exit(1)
	}
}

func run(root, savePath string) error {
	// Ресурсы приезжают либо с диска, либо вшитыми в модуль — игре всё равно.
	res := bundle.FS(root)

	cfg, err := config.LoadOrDefault(res, bundle.Config("game.toml"))
	if err != nil {
		// Не падаем: без конфига игра работает на умолчаниях.
		log.Printf("конфиг не прочитан (%v), берём умолчания", err)
	}

	tiles, tilesErr := assets.LoadAllTileSets(res, bundle.AssetsDir)
	if tilesErr != nil {
		log.Printf("ресурсы не загружены: %v", tilesErr)
	}

	machine, err := buildMachine(cfg, res, tiles != nil, tilesErr, savePath)
	if err != nil {
		return err
	}

	return app.Run(cfg, machine, func(g *app.Game) error {
		if tiles == nil {
			return nil
		}
		g.SetTileSets(tiles, cfg.Display.VideoMode)
		return nil
	})
}

// buildMachine собирает машину состояний: с графикой — настоящие экраны,
// без графики — экран-подсказка о том, что надо запустить экстрактор.
func buildMachine(cfg config.Config, res fs.FS, haveTiles bool, tilesErr error,
	savePath string) (*state.Machine, error) {

	if !haveTiles {
		report := []string{
			"error: " + tilesErr.Error(),
			"",
			"Game resources are missing.",
			"Put the original DAVE.EXE and EGADAVE.DAV into original/",
			"and run the extractor:",
			"",
			"    make extract",
		}
		m, err := state.NewMachine(state.Title, state.NewBoot(report, false))
		if err != nil {
			return nil, fmt.Errorf("сборка машины состояний: %w", err)
		}
		return m, nil
	}

	levels, err := levelrepo.Load(res, bundle.LevelsDir)
	if err != nil {
		return nil, fmt.Errorf("загрузка уровней: %w", err)
	}
	tab, err := levelrepo.LoadTilesOrDefault(res, bundle.Config("tiles.toml"))
	if err != nil {
		log.Printf("свойства тайлов не прочитаны (%v), берём настройки оригинала", err)
	}
	spr, err := levelrepo.LoadSpritesOrDefault(res, bundle.Config("sprites.toml"))
	if err != nil {
		log.Printf("таблица спрайтов не прочитана (%v), берём оригинальную", err)
	}
	bestiary, err := levelrepo.LoadBestiaryOrDefault(res, bundle.Config("monsters.toml"))
	if err != nil {
		log.Printf("бестиарий не прочитан (%v), берём живность оригинала", err)
	}

	progress := state.NewProgress(cfg.Rules.StartLives, levels.Count(),
		cfg.Rules.BonusLifeScore)

	// Автосохранение работает только там, где есть файловая система. В браузере
	// её нет, и это не повод отказываться от игры — просто прогресс не хранится.
	if !bundle.Embedded() {
		progress.SetSaver(&fileSaver{path: savePath})
		if st, found, err := save.Load(savePath); err != nil {
			log.Printf("сейв не прочитан: %v", err)
		} else if found && st.Valid(levels.Count()) {
			progress.Restore(st.Level, st.Score, st.Lives)
			log.Printf("продолжаем с уровня %d, счёт %d, жизней %d",
				st.Level+1, st.Score, st.Lives)
		}
	}

	play := state.NewPlay(progress, levels, tab, spr, cfg.PhysicsRules(),
		layoutFrom(cfg), bestiary, cameraFrom(cfg),
		cfg.Rules.DoorScore, cfg.Debug.Overlay)

	// Звук: без него игра прекрасно работает, поэтому неудачу только логируем.
	if player, err := audio.New(res, bundle.SoundsDir); err != nil {
		log.Printf("звук не загружен: %v", err)
	} else {
		soundMap := state.DefaultSoundMap()
		if data, err := fs.ReadFile(res, bundle.Config("sounds.toml")); err == nil {
			if err := toml.Unmarshal(data, &soundMap); err != nil {
				log.Printf("раскладка звуков не прочитана: %v", err)
			}
		}
		play.SetSound(player, soundMap)
	}

	if cfg.Debug.StartLevel >= 0 {
		play.SetLevel(cfg.Debug.StartLevel)
	}

	m, err := state.NewMachine(state.Title,
		state.NewTitle(true),
		play,
		state.NewLevelDone(progress, spr, 60),
		state.NewGameOver(progress, cfg.Rules.StartLives),
	)
	if err != nil {
		return nil, fmt.Errorf("сборка машины состояний: %w", err)
	}
	return m, nil
}

// fileSaver — реализация сохранения поверх текстового файла.
type fileSaver struct{ path string }

func (f *fileSaver) Save(level, score, lives int) error {
	return save.Save(f.path, save.State{Level: level, Score: score, Lives: lives})
}

func (f *fileSaver) Clear() error { return save.Clear(f.path) }

// cameraFrom переносит настройки камеры из конфига.
func cameraFrom(cfg config.Config) camera.Config {
	c := camera.DefaultConfig()
	c.Mode = camera.Mode(cfg.Camera.Mode)
	c.SmoothSpeed = int(cfg.Camera.SmoothSpeed)
	c.DeadzoneHalfWidth = int(cfg.Camera.DeadzoneHalfWidth)
	c.JumpTiles = cfg.Camera.OriginalJumpTiles
	return c
}

// layoutFrom переносит раскладку экрана из конфига.
func layoutFrom(cfg config.Config) state.Layout {
	return state.Layout{
		TopBarHeight: cfg.Layout.TopBarHeight,
		ViewX:        cfg.Layout.ViewX,
		ViewY:        cfg.Layout.ViewY,
		ViewWidth:    cfg.Layout.ViewWidth,
		ViewHeight:   cfg.Layout.ViewHeight,
		BottomBarY:   cfg.Layout.BottomBarY,
	}
}
