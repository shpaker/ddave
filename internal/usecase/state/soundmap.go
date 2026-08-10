package state

// SoundMap — какой звук играть на какое событие.
//
// Живёт в конфиге, поэтому «переозвучить» игру можно, не трогая код: имена
// здесь — это просто файлы из assets/sounds без расширения.
type SoundMap struct {
	Jump          string `toml:"jump"`
	Pickup        string `toml:"pickup"`
	Treasure      string `toml:"treasure"`
	Trophy        string `toml:"trophy"`
	JetpackPickup string `toml:"jetpack_pickup"`
	Shoot         string `toml:"shoot"`
	Death         string `toml:"death"`
	MonsterDie    string `toml:"monster_die"`
	LevelDone     string `toml:"level_done"`
	GameOver      string `toml:"game_over"`
}

// DefaultSoundMap возвращает раскладку по умолчанию.
func DefaultSoundMap() SoundMap {
	return SoundMap{
		Jump: "jumping", Pickup: "gotsomethng", Treasure: "treasure",
		Trophy: "gottrophy", JetpackPickup: "tojetpack", Shoot: "walking",
		Death: "explosion", MonsterDie: "explosion",
		LevelDone: "nextlevel", GameOver: "ouch",
	}
}
