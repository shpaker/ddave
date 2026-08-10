package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultIsValid(t *testing.T) {
	if err := Default().Validate(); err != nil {
		t.Fatalf("конфиг по умолчанию невалиден: %v", err)
	}
}

func TestRealConfigLoads(t *testing.T) {
	// Проверяем именно тот файл, который поедет с игрой.
	cfg, err := Load(os.DirFS(filepath.Join("..", "..", "..")), "configs/game.toml")
	if err != nil {
		t.Fatalf("не загрузился configs/game.toml: %v", err)
	}
	if cfg.Display.ScreenWidth != 320 || cfg.Display.ScreenHeight != 200 {
		t.Errorf("экран %dx%d, а у оригинала 320x200",
			cfg.Display.ScreenWidth, cfg.Display.ScreenHeight)
	}
	if cfg.Physics.WalkSpeed <= 0 {
		t.Error("скорость ходьбы должна быть положительной, иначе Дэйв не сдвинется")
	}
	if cfg.Display.TPS != 30 {
		t.Errorf("тактов в секунду %d, а у оригинала было 30", cfg.Display.TPS)
	}
}

func TestLoadOverridesDefaults(t *testing.T) {
	dir := t.TempDir()
	// Указываем только часть полей — остальные обязаны взяться из умолчаний.
	body := "[display]\nscale = 5\n\n[physics]\nwalk_speed = 7\n"
	if err := os.WriteFile(filepath.Join(dir, "game.toml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(os.DirFS(dir), "game.toml")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Display.Scale != 5 {
		t.Errorf("Scale = %d, хотели 5", cfg.Display.Scale)
	}
	if cfg.Physics.WalkSpeed != 7 {
		t.Errorf("WalkSpeed = %v, хотели 7", cfg.Physics.WalkSpeed)
	}
	if cfg.Display.ScreenWidth != 320 {
		t.Errorf("ScreenWidth = %d, должно было остаться умолчание 320",
			cfg.Display.ScreenWidth)
	}
	if cfg.Rules.StartLives != 3 {
		t.Errorf("StartLives = %d, должно было остаться умолчание 3", cfg.Rules.StartLives)
	}
}

func TestValidateCatchesNonsense(t *testing.T) {
	tests := []struct {
		name  string
		spoil func(*Config)
	}{
		{"нулевой масштаб", func(c *Config) { c.Display.Scale = 0 }},
		{"выдуманный видеорежим", func(c *Config) { c.Display.VideoMode = "hercules" }},
		{"выдуманная камера", func(c *Config) { c.Camera.Mode = "cinematic" }},
		{"нулевой экран", func(c *Config) { c.Display.ScreenWidth = 0 }},
		{"схлопнутый хитбокс", func(c *Config) { c.Player.RightUpper = [2]int{0, 4} }},
		{"нулевой TPS", func(c *Config) { c.Display.TPS = 0 }},
		{"прыжок в ноль тактов", func(c *Config) { c.Physics.JumpTicks = 0 }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := Default()
			tc.spoil(&cfg)
			if err := cfg.Validate(); err == nil {
				t.Error("ожидали ошибку валидации")
			}
		})
	}
}

func TestLoadOrDefaultSurvivesMissingFile(t *testing.T) {
	cfg, err := LoadOrDefault(os.DirFS(t.TempDir()), "нет-такого.toml")
	if err == nil {
		t.Error("ожидали сообщение об ошибке")
	}
	if cfg.Display.ScreenWidth != 320 {
		t.Error("при отсутствии файла игра обязана стартовать с умолчаниями")
	}
}
