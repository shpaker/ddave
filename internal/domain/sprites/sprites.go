// Package sprites решает, каким тайлом нарисовать подвижный объект.
//
// Вся таблица приезжает из конфига, поэтому в коде нет ни одного номера
// спрайта: можно перерисовать Дэйва, поменять номера в текстовом файле — и
// игра подхватит нового героя, ничего не зная о том, что он изменился.
package sprites

import "github.com/shpaker/dddave/internal/domain/game"

// Dave — кадры Дэйва во всех его состояниях.
type Dave struct {
	Idle         int   `toml:"idle"`
	WalkRight    []int `toml:"walk_right"`
	WalkLeft     []int `toml:"walk_left"`
	JumpRight    int   `toml:"jump_right"`
	JumpLeft     int   `toml:"jump_left"`
	Climb        []int `toml:"climb"`
	JetpackRight int   `toml:"jetpack_right"`
	JetpackLeft  int   `toml:"jetpack_left"`
	Dead         []int `toml:"dead"`

	WalkTicks  int `toml:"walk_ticks"`
	ClimbTicks int `toml:"climb_ticks"`
	DeathTicks int `toml:"death_ticks"`
}

// Bullet — кадры снарядов.
type Bullet struct {
	Right        int `toml:"right"`
	Left         int `toml:"left"`
	MonsterRight int `toml:"monster_right"`
	MonsterLeft  int `toml:"monster_left"`
}

// UI — тайлы надписей интерфейса.
type UI struct {
	JetpackLabel int `toml:"jetpack_label"`
	GunLabel     int `toml:"gun_label"`
	DavesLabel   int `toml:"daves_label"`
	LevelLabel   int `toml:"level_label"`
	ScoreLabel   int `toml:"score_label"`
	DoorHint     int `toml:"door_hint"`
	WarpHint     int `toml:"warp_hint"`

	// DigitFirst — тайл цифры «0»; остальные идут за ним подряд.
	DigitFirst int `toml:"digit_first"`

	LifeIcon    int `toml:"life_icon"`
	TrophyIcon  int `toml:"trophy_icon"`
	JetpackIcon int `toml:"jetpack_icon"`
	GunIcon     int `toml:"gun_icon"`
}

// Digit возвращает тайл цифры d (0..9).
func (u UI) Digit(d int) int {
	if d < 0 || d > 9 {
		return u.DigitFirst
	}
	return u.DigitFirst + d
}

// Set — вся таблица спрайтов.
type Set struct {
	Dave   Dave   `toml:"dave"`
	Bullet Bullet `toml:"bullet"`
	UI     UI     `toml:"ui"`
}

// Default возвращает набор оригинала.
func Default() *Set {
	return &Set{
		Dave: Dave{
			Idle:      56,
			WalkRight: []int{53, 54, 55},
			WalkLeft:  []int{57, 58, 59},
			JumpRight: 67, JumpLeft: 68,
			Climb:        []int{71, 72, 73},
			JetpackRight: 77, JetpackLeft: 80,
			Dead:       []int{129, 130, 131, 132},
			WalkTicks:  5,
			ClimbTicks: 5,
			DeathTicks: 3,
		},
		Bullet: Bullet{Right: 127, Left: 128, MonsterRight: 121, MonsterLeft: 124},
		UI: UI{
			JetpackLabel: 133, GunLabel: 134, DavesLabel: 135,
			LevelLabel: 136, ScoreLabel: 137, DoorHint: 138, WarpHint: 141,
			DigitFirst: 148,
			LifeIcon:   143, TrophyIcon: 10, JetpackIcon: 4, GunIcon: 20,
		},
	}
}

// DaveFrame выбирает кадр Дэйва по его состоянию.
//
// Порядок проверок важен и повторяет оригинал: гибель перекрывает всё,
// джетпак — прыжок, прыжок — ходьбу. Иначе взорвавшийся Дэйв продолжал бы
// бодро перебирать ногами.
func (s *Set) DaveFrame(p *game.Player, tick int) int {
	d := s.Dave

	if !p.Alive() {
		return pick(d.Dead, tick/max1(d.DeathTicks))
	}
	if p.Jetpack {
		if p.LastDir >= game.DirNone {
			return d.JetpackRight
		}
		return d.JetpackLeft
	}
	if p.Climbing {
		return pick(d.Climb, p.AnimTick/max1(d.ClimbTicks))
	}
	if p.Jumping || !p.OnGround {
		if p.LastDir >= game.DirNone {
			return d.JumpRight
		}
		return d.JumpLeft
	}

	switch p.LastDir {
	case game.DirRight:
		return pick(d.WalkRight, p.AnimTick/max1(d.WalkTicks))
	case game.DirLeft:
		return pick(d.WalkLeft, p.AnimTick/max1(d.WalkTicks))
	default:
		return d.Idle
	}
}

// BulletFrame выбирает кадр пули по направлению полёта.
func (s *Set) BulletFrame(dir game.Direction, monster bool) int {
	if monster {
		if dir >= game.DirNone {
			return s.Bullet.MonsterRight
		}
		return s.Bullet.MonsterLeft
	}
	if dir >= game.DirNone {
		return s.Bullet.Right
	}
	return s.Bullet.Left
}

// pick берёт кадр из серии по кругу; пустая серия даёт нулевой тайл.
func pick(frames []int, i int) int {
	if len(frames) == 0 {
		return 0
	}
	if i < 0 {
		i = -i
	}
	return frames[i%len(frames)]
}

func max1(v int) int {
	if v < 1 {
		return 1
	}
	return v
}
