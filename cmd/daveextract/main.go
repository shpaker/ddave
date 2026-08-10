// Команда daveextract вытаскивает данные из оригинального DAVE.EXE и
// раскладывает их рядом с игрой в открытом виде.
//
// Смысл затеи: игра не должна знать про DAVE.EXE вовсе. Экстрактор один раз
// разбирает оригинал, а дальше всё живёт обычными файлами — PNG, которые можно
// открыть в любом просмотрщике, и текстовыми конфигами, которые можно править
// в блокноте. Побочный, но приятный эффект — моддинг из коробки.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"

	"github.com/shpaker/dddave/internal/adapter/original"
	"github.com/shpaker/dddave/internal/extract/levels"
	"github.com/shpaker/dddave/internal/extract/sound"
	"github.com/shpaker/dddave/internal/extract/tileset"
)

func main() {
	inDir := flag.String("in", "original", "каталог с оригинальными файлами игры")
	outDir := flag.String("out", "assets", "куда складывать извлечённое")
	sheets := flag.Bool("sheets", true, "рисовать обзорные листы тайлов для глаз человека")
	flag.Parse()

	if err := run(*inDir, *outDir, *sheets); err != nil {
		fmt.Fprintln(os.Stderr, "ошибка:", err)
		os.Exit(1)
	}
}

func run(inDir, outDir string, sheets bool) error {
	files, err := original.Load(inDir)
	if err != nil {
		return err
	}
	for _, line := range files.Report() {
		fmt.Println(line)
	}
	fmt.Println()

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("создание %s: %w", outDir, err)
	}

	// --- Палитра VGA -------------------------------------------------------
	pal, err := tileset.DecodeVGAPalette(files.Image, original.HeaderSize)
	if err != nil {
		return fmt.Errorf("палитра VGA: %w", err)
	}
	fmt.Printf("палитра VGA: %d цветов\n", len(pal))

	// --- Тайлсеты ----------------------------------------------------------
	sets := map[tileset.Mode]*tileset.Set{}

	vga, err := tileset.DecodeVGA(files.Image,
		tileset.VGATilesFileOffset-original.HeaderSize, pal)
	if err != nil {
		return fmt.Errorf("VGA-тайлсет: %w", err)
	}
	sets[tileset.ModeVGA] = vga

	cga, err := tileset.DecodeCGA(files.Image,
		tileset.CGATilesFileOffset-original.HeaderSize)
	if err != nil {
		return fmt.Errorf("CGA-тайлсет: %w", err)
	}
	sets[tileset.ModeCGA] = cga

	if files.Ega != nil {
		ega, err := tileset.DecodeEGA(files.Ega)
		if err != nil {
			return fmt.Errorf("EGA-тайлсет: %w", err)
		}
		sets[tileset.ModeEGA] = ega
	}

	for _, mode := range []tileset.Mode{tileset.ModeVGA, tileset.ModeEGA, tileset.ModeCGA} {
		set, ok := sets[mode]
		if !ok {
			continue
		}
		fmt.Printf("%s: %d тайлов (%s)\n", mode, len(set.Tiles),
			join(set.SizeHistogram(), 4))

		atlas := tileset.BuildAtlas(set, 512, tileset.FixedTileCount)
		pngPath := filepath.Join(outDir, fmt.Sprintf("tiles_%s.png", mode))
		if err := atlas.SavePNG(pngPath); err != nil {
			return err
		}
		metaPath := filepath.Join(outDir, fmt.Sprintf("tiles_%s.json", mode))
		if err := writeJSON(metaPath, map[string]any{
			"mode":   string(mode),
			"count":  len(set.Tiles),
			"places": atlas.Places,
		}); err != nil {
			return err
		}

		if sheets {
			sheetPath := filepath.Join(outDir, fmt.Sprintf("sheet_%s.png", mode))
			if err := tileset.SaveSheet(set, sheetPath, 16, 34, 0, 160); err != nil {
				return err
			}
		}
	}

	// --- Мир: уровни, монстры, секретки, ценности --------------------------
	world, err := levels.Extract(files.Image, original.HeaderSize)
	if err != nil {
		return fmt.Errorf("разбор уровней: %w", err)
	}

	levelsDir := filepath.Join(outDir, "levels")
	if err := os.MkdirAll(levelsDir, 0o755); err != nil {
		return err
	}
	for _, lv := range world.Levels {
		path := filepath.Join(levelsDir, fmt.Sprintf("level%02d.toml", lv.Number))
		if err := writeTOML(path, lv); err != nil {
			return err
		}
	}
	fmt.Printf("уровней: %d -> %s\n", len(world.Levels), levelsDir)

	if err := writeTOML(filepath.Join(outDir, "items.toml"), world.Items); err != nil {
		return err
	}

	// --- Звуки PC-спикера ---------------------------------------------------
	sounds, err := sound.Extract(files.Image, original.HeaderSize)
	if err != nil {
		fmt.Printf("звуки не извлечены: %v\n", err)
	} else {
		soundDir := filepath.Join(outDir, "sounds")
		if err := os.MkdirAll(soundDir, 0o755); err != nil {
			return err
		}
		var total float64
		for _, snd := range sounds {
			pcm := snd.Render(44100, 0.25)
			name := sound.SafeFileName(snd.Name)
			path := filepath.Join(soundDir, name+".wav")
			if err := sound.WriteWAV(path, pcm, 44100); err != nil {
				return err
			}
			total += snd.Duration()
		}
		fmt.Printf("звуков: %d -> %s (всего %.1f сек)\n",
			len(sounds), soundDir, total)
		for i, snd := range sounds {
			if i >= 8 {
				fmt.Printf("   ... и ещё %d\n", len(sounds)-8)
				break
			}
			fmt.Printf("   %-14s %5.2f сек, приоритет %d\n",
				snd.Name, snd.Duration(), snd.Priority)
		}
	}

	// Проверочная отрисовка: уровень настоящими тайлами. Если экстрактор
	// где-то ошибся, это станет видно сразу.
	if sheets {
		for _, n := range []int{0, 1} {
			lv := world.Levels[n]
			previewPath := filepath.Join(outDir, fmt.Sprintf("preview_level%02d.png", lv.Number))
			if err := tileset.RenderLevel(vga, lv.Tiles(),
				levels.TilesWidth, levels.TilesHeight, 16, previewPath); err != nil {
				return err
			}
			fmt.Printf("проверочная отрисовка: %s\n", previewPath)
		}
	}
	fmt.Printf("ценности предметов: тайлы %v, очки %v\n",
		world.Items.Tile, world.Items.Points)

	// Короткая сводка по уровням — чтобы человек сразу видел, что извлеклось.
	fmt.Println("\nсводка по уровням:")
	for _, lv := range world.Levels {
		monsters := 0
		for _, m := range lv.Monster {
			if m.Enabled {
				monsters++
			}
		}
		warp := "-"
		if lv.Warp.Target != 0 {
			warp = fmt.Sprintf("-> ур.%d", lv.Warp.Target)
		}
		fmt.Printf("  ур.%2d  старт (%3d,%3d)%s  монстров %d  секретка %s\n",
			lv.Number, lv.StartX, lv.StartY,
			map[bool]string{true: " падая", false: "      "}[lv.Falling],
			monsters, warp)
	}

	return nil
}

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("сериализация %s: %w", path, err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("запись %s: %w", path, err)
	}
	return nil
}

func writeTOML(path string, v any) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("создание %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()

	if _, err := fmt.Fprintf(f,
		"# Извлечено из оригинального DAVE.EXE утилитой daveextract.\n"+
			"# Файл можно править руками: карта уровня — 10 строк по 100 тайлов,\n"+
			"# по два шестнадцатеричных знака на тайл.\n\n"); err != nil {
		return err
	}
	if err := toml.NewEncoder(f).Encode(v); err != nil {
		return fmt.Errorf("запись %s: %w", path, err)
	}
	return nil
}

func join(items []string, max int) string {
	if len(items) > max {
		items = items[:max]
	}
	out := ""
	for i, s := range items {
		if i > 0 {
			out += ", "
		}
		out += s
	}
	return out
}
