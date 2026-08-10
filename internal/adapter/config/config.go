// Package config читает игровые настройки из TOML.
//
// Всё, что в оригинале было зашито в машинный код (гравитация, сила прыжка,
// запас топлива джетпака), у нас лежит в текстовом файле. Это не только
// удобство моддинга: подкрутить одно число и тут же увидеть, как поменялось
// ощущение от управления — самый короткий путь понять, что геймдизайнеры
// называют game feel.
package config

import (
	"fmt"
	"io/fs"

	"github.com/BurntSushi/toml"

	"github.com/shpaker/dddave/internal/domain/game"
)

// Display — параметры окна и картинки.
type Display struct {
	ScreenWidth  int    `toml:"screen_width"`
	ScreenHeight int    `toml:"screen_height"`
	Scale        int    `toml:"scale"`
	TPS          int    `toml:"tps"`
	VideoMode    string `toml:"video_mode"`
	WindowTitle  string `toml:"window_title"`
}

// Layout — раскладка экрана: где панели, где игровое поле.
type Layout struct {
	TopBarHeight    int `toml:"top_bar_height"`
	ViewX           int `toml:"view_x"`
	ViewY           int `toml:"view_y"`
	ViewWidth       int `toml:"view_width"`
	ViewHeight      int `toml:"view_height"`
	BottomBarY      int `toml:"bottom_bar_y"`
	BottomBarHeight int `toml:"bottom_bar_height"`
}

// Camera — поведение камеры.
type Camera struct {
	Mode              string  `toml:"mode"`
	SmoothSpeed       float64 `toml:"smooth_speed"`
	DeadzoneHalfWidth float64 `toml:"deadzone_half_width"`
	OriginalJumpTiles int     `toml:"original_jump_tiles"`
}

// Physics — числа, из которых складывается ощущение от управления.
//
// Всё в целых пикселях за такт: так считал оригинал при 30 тактах в секунду.
type Physics struct {
	WalkSpeed    int `toml:"walk_speed"`
	ClimbSpeed   int `toml:"climb_speed"`
	FallSpeed    int `toml:"fall_speed"`
	JetpackSpeed int `toml:"jetpack_speed"`

	JumpTicks     int `toml:"jump_ticks"`
	JumpFastAbove int `toml:"jump_fast_above"`
	JumpSlowFrom  int `toml:"jump_slow_from"`
	JumpSlowTo    int `toml:"jump_slow_to"`

	JetpackDelay int `toml:"jetpack_delay"`
	JetpackFuel  int `toml:"jetpack_fuel"`
	DeathTicks   int `toml:"death_ticks"`

	BulletSpeed        int `toml:"bullet_speed"`
	MonsterBulletSpeed int `toml:"monster_bullet_speed"`
}

// Player — хитбокс и размеры Дэйва.
//
// Хитбокс задан восемью точками, а не прямоугольником: так делал оригинал, и
// так проще держать физику одинаковой во всех трёх видеорежимах, где спрайт
// разной ширины.
type Player struct {
	TopLeft     [2]int `toml:"top_left"`
	TopRight    [2]int `toml:"top_right"`
	RightUpper  [2]int `toml:"right_upper"`
	RightLower  [2]int `toml:"right_lower"`
	BottomRight [2]int `toml:"bottom_right"`
	BottomLeft  [2]int `toml:"bottom_left"`
	LeftLower   [2]int `toml:"left_lower"`
	LeftUpper   [2]int `toml:"left_upper"`
	Center      [2]int `toml:"center"`
	Foot        [2]int `toml:"foot"`

	SpriteWidth  int `toml:"sprite_width"`
	SpriteHeight int `toml:"sprite_height"`
}

// Rules — правила начисления жизней и очков.
type Rules struct {
	StartLives     int `toml:"start_lives"`
	BonusLifeScore int `toml:"bonus_life_score"`
	TrophyScore    int `toml:"trophy_score"`
	DoorScore      int `toml:"door_score"`
}

// Debug — отладочные переключатели.
type Debug struct {
	Overlay    bool `toml:"overlay"`
	StartLevel int  `toml:"start_level"`
}

// Config — весь конфиг игры целиком.
type Config struct {
	Display Display `toml:"display"`
	Layout  Layout  `toml:"layout"`
	Camera  Camera  `toml:"camera"`
	Physics Physics `toml:"physics"`
	Player  Player  `toml:"player"`
	Rules   Rules   `toml:"rules"`
	Debug   Debug   `toml:"debug"`
}

// Default возвращает конфиг со значениями по умолчанию.
//
// Нужен для тестов и для случая, когда файла конфига рядом не оказалось:
// игра должна запускаться, а не падать с руганью.
func Default() Config {
	return Config{
		Display: Display{
			ScreenWidth:  320,
			ScreenHeight: 200,
			Scale:        3,
			TPS:          30,
			VideoMode:    "vga",
			WindowTitle:  "DDDAVE — Dangerous Dave remake",
		},
		Layout: Layout{
			TopBarHeight: 16,
			ViewX:        0, ViewY: 16, ViewWidth: 320, ViewHeight: 160,
			BottomBarY: 176, BottomBarHeight: 24,
		},
		Camera: Camera{
			Mode: "smooth", SmoothSpeed: 4.0,
			DeadzoneHalfWidth: 48, OriginalJumpTiles: 15,
		},
		Physics: Physics{
			WalkSpeed: 2, ClimbSpeed: 2, FallSpeed: 2, JetpackSpeed: 2,
			JumpTicks: 30, JumpFastAbove: 16, JumpSlowFrom: 12, JumpSlowTo: 15,
			JetpackDelay: 10, JetpackFuel: 255, DeathTicks: 30,
			BulletSpeed: 4, MonsterBulletSpeed: 4,
		},
		Player: Player{
			TopLeft: [2]int{4, -1}, TopRight: [2]int{10, -1},
			RightUpper: [2]int{11, 4}, RightLower: [2]int{11, 12},
			BottomRight: [2]int{10, 16}, BottomLeft: [2]int{4, 16},
			LeftLower: [2]int{3, 12}, LeftUpper: [2]int{3, 4},
			Center: [2]int{6, 8}, Foot: [2]int{4, 17},
			SpriteWidth: 20, SpriteHeight: 16,
		},
		Rules: Rules{
			StartLives: 3, BonusLifeScore: 20000,
			TrophyScore: 1000, DoorScore: 2000,
		},
		Debug: Debug{Overlay: false, StartLevel: -1},
	}
}

// Load читает конфиг из файла, подставляя умолчания вместо пропущенных полей.
func Load(fsys fs.FS, path string) (Config, error) {
	cfg := Default()

	data, err := fs.ReadFile(fsys, path)
	if err != nil {
		return cfg, fmt.Errorf("чтение конфига %s: %w", path, err)
	}
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("разбор конфига %s: %w", path, err)
	}
	if err := cfg.Validate(); err != nil {
		return cfg, fmt.Errorf("конфиг %s: %w", path, err)
	}
	return cfg, nil
}

// LoadOrDefault читает конфиг, а при любой беде возвращает умолчания.
// Второе значение — ошибка, о которой стоит написать в лог, но не падать.
func LoadOrDefault(fsys fs.FS, path string) (Config, error) {
	cfg, err := Load(fsys, path)
	if err != nil {
		return Default(), err
	}
	return cfg, nil
}

// Validate проверяет, что в конфиге нет заведомо ломающих игру значений.
func (c Config) Validate() error {
	if c.Display.ScreenWidth <= 0 || c.Display.ScreenHeight <= 0 {
		return fmt.Errorf("размер экрана должен быть положительным, получили %dx%d",
			c.Display.ScreenWidth, c.Display.ScreenHeight)
	}
	if c.Display.Scale < 1 {
		return fmt.Errorf("масштаб должен быть целым числом не меньше 1, получили %d",
			c.Display.Scale)
	}
	switch c.Display.VideoMode {
	case "cga", "ega", "vga":
	default:
		return fmt.Errorf("неизвестный видеорежим %q: бывают cga, ega, vga",
			c.Display.VideoMode)
	}
	switch c.Camera.Mode {
	case "smooth", "original":
	default:
		return fmt.Errorf("неизвестный режим камеры %q: бывают smooth, original",
			c.Camera.Mode)
	}
	if c.Display.TPS < 1 {
		return fmt.Errorf("тактов в секунду должно быть не меньше 1, получили %d", c.Display.TPS)
	}
	if c.Physics.WalkSpeed <= 0 || c.Physics.FallSpeed <= 0 {
		return fmt.Errorf("скорости ходьбы и падения должны быть положительными")
	}
	if c.Physics.JumpTicks <= 0 {
		return fmt.Errorf("прыжок длиной %d тактов невозможен", c.Physics.JumpTicks)
	}
	// Хитбокс должен быть хоть какой-то ширины, иначе Дэйв пройдёт сквозь стены.
	if c.Player.RightUpper[0] <= c.Player.LeftUpper[0] {
		return fmt.Errorf("правая точка хитбокса (%d) должна быть правее левой (%d)",
			c.Player.RightUpper[0], c.Player.LeftUpper[0])
	}
	return nil
}

// Hitbox превращает конфиг в набор точек для домена.
func (c Config) Hitbox() game.Hitbox {
	p := c.Player
	return game.Hitbox{
		TopLeftX: p.TopLeft[0], TopLeftY: p.TopLeft[1],
		TopRightX: p.TopRight[0], TopRightY: p.TopRight[1],
		RightUpperX: p.RightUpper[0], RightUpperY: p.RightUpper[1],
		RightLowerX: p.RightLower[0], RightLowerY: p.RightLower[1],
		BottomRightX: p.BottomRight[0], BottomRightY: p.BottomRight[1],
		BottomLeftX: p.BottomLeft[0], BottomLeftY: p.BottomLeft[1],
		LeftLowerX: p.LeftLower[0], LeftLowerY: p.LeftLower[1],
		LeftUpperX: p.LeftUpper[0], LeftUpperY: p.LeftUpper[1],
		CenterX: p.Center[0], CenterY: p.Center[1],
		FootX: p.Foot[0], FootY: p.Foot[1],
	}
}

// PhysicsRules превращает конфиг в правила физики для домена.
func (c Config) PhysicsRules() game.Physics {
	return game.Physics{
		WalkSpeed:          c.Physics.WalkSpeed,
		ClimbSpeed:         c.Physics.ClimbSpeed,
		FallSpeed:          c.Physics.FallSpeed,
		JetpackSpeed:       c.Physics.JetpackSpeed,
		JumpTicks:          c.Physics.JumpTicks,
		JumpFastAbove:      c.Physics.JumpFastAbove,
		JumpSlowFrom:       c.Physics.JumpSlowFrom,
		JumpSlowTo:         c.Physics.JumpSlowTo,
		JetpackDelay:       c.Physics.JetpackDelay,
		JetpackFuel:        c.Physics.JetpackFuel,
		BulletSpeed:        c.Physics.BulletSpeed,
		MonsterBulletSpeed: c.Physics.MonsterBulletSpeed,
		DeathTicks:         c.Physics.DeathTicks,
		Hitbox:             c.Hitbox(),
	}
}
