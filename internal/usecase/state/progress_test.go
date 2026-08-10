package state

import "testing"

func TestBonusLifeAtThreshold(t *testing.T) {
	p := NewProgress(3, 10, 20000)

	if got := p.AddScore(19999); got {
		t.Error("жизнь выдана раньше порога")
	}
	if p.Lives != 3 {
		t.Errorf("жизней %d, ожидали 3", p.Lives)
	}

	if got := p.AddScore(1); !got {
		t.Error("на 20000 очков жизнь не выдана")
	}
	if p.Lives != 4 {
		t.Errorf("жизней %d, ожидали 4", p.Lives)
	}
}

// Один жирный трофей не должен сыпать жизнями пачкой.
func TestBigScoreGivesOneLife(t *testing.T) {
	p := NewProgress(3, 10, 20000)
	p.AddScore(100000)
	if p.Lives != 4 {
		t.Errorf("за раз выдано %d жизней вместо одной (всего %d)",
			p.Lives-3, p.Lives)
	}
	// Следующий порог должен быть выше набранного счёта.
	if p.nextBonusAt <= p.Score {
		t.Errorf("следующий порог %d не выше счёта %d", p.nextBonusAt, p.Score)
	}
	// И следующая жизнь выдаётся уже за новый порог.
	p.AddScore(20000)
	if p.Lives != 5 {
		t.Errorf("жизней %d, ожидали 5", p.Lives)
	}
}

func TestLoseLife(t *testing.T) {
	p := NewProgress(2, 10, 20000)

	if alive := p.LoseLife(); !alive {
		t.Error("после первой гибели жизни ещё должны остаться")
	}
	if alive := p.LoseLife(); alive {
		t.Error("жизни кончились, а игра считает иначе")
	}
	if p.Lives != 0 {
		t.Errorf("жизней %d, ожидали 0", p.Lives)
	}
	// Уйти в минус нельзя.
	p.LoseLife()
	if p.Lives != 0 {
		t.Errorf("жизней %d — ушли в минус", p.Lives)
	}
}

func TestNextLevelStopsAtLast(t *testing.T) {
	p := NewProgress(3, 3, 20000)

	for i := 0; i < 2; i++ {
		if !p.NextLevel() {
			t.Fatalf("переход на уровень %d не удался", i+2)
		}
	}
	if p.Level != 2 {
		t.Errorf("на уровне %d, ожидали 2", p.Level)
	}
	if p.NextLevel() {
		t.Error("после последнего уровня переход должен возвращать false")
	}
}

func TestResetStartsOver(t *testing.T) {
	p := NewProgress(3, 10, 20000)
	p.AddScore(50000)
	p.NextLevel()
	p.LoseLife()

	p.Reset(3)
	if p.Level != 0 || p.Score != 0 || p.Lives != 3 {
		t.Errorf("после Reset: уровень %d, счёт %d, жизней %d",
			p.Level, p.Score, p.Lives)
	}
	// И бонусный порог тоже должен сброситься.
	if !p.AddScore(20000) {
		t.Error("после Reset бонусная жизнь не выдалась за 20000")
	}
}

func TestZeroBonusStepIsSafe(t *testing.T) {
	// Нулевой шаг бонуса в конфиге не должен ронять игру делением на ноль.
	p := NewProgress(3, 10, 0)
	p.AddScore(1000000)
	if p.Lives < 3 {
		t.Error("жизни пропали на ровном месте")
	}
}
