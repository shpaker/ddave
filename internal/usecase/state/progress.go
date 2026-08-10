package state

// Progress — состояние партии, общее для всех экранов.
//
// Экраны в машине состояний независимы и ничего друг о друге не знают, но
// счёт, жизни и номер уровня должны переживать переходы между ними. Поэтому
// они живут отдельной структурой, которую экраны делят по указателю.
type Progress struct {
	// Level — текущий уровень, 0-based.
	Level int
	// Score — набранные очки.
	Score int
	// Lives — сколько Дэйвов в запасе.
	Lives int
	// LevelCount — сколько всего уровней.
	LevelCount int

	// Warped сообщает, что на следующий уровень мы попали через секретную
	// зону, а не через дверь.
	Warped bool
	// WarpX, WarpY — куда поставить Дэйва после переноса.
	WarpX, WarpY int
	// WarpScrollX — с какой колонки показывать уровень после переноса.
	WarpScrollX int

	// nextBonusAt — при каком счёте выдать следующую дополнительную жизнь.
	nextBonusAt int
	// bonusStep — через сколько очков выдаётся бонусная жизнь.
	bonusStep int

	// saver, если задан, хранит прогресс между запусками.
	saver Saver
}

// Saver сохраняет прогресс между запусками игры.
//
// Интерфейс объявлен здесь, у потребителя, а реализация живёт в адаптере —
// так игровая логика ничего не знает ни про файлы, ни про их формат.
type Saver interface {
	Save(level, score, lives int) error
	Clear() error
}

// SetSaver подключает хранилище прогресса.
func (p *Progress) SetSaver(s Saver) { p.saver = s }

// Persist сохраняет текущий прогресс, если хранилище подключено.
func (p *Progress) Persist() {
	if p.saver == nil {
		return
	}
	// Ошибку сохранения намеренно не поднимаем наверх: не смогли записать
	// сейв — обидно, но играть это не мешает.
	_ = p.saver.Save(p.Level, p.Score, p.Lives)
}

// Forget стирает сохранение — жизни кончились, начинаем сначала.
func (p *Progress) Forget() {
	if p.saver != nil {
		_ = p.saver.Clear()
	}
}

// Restore подставляет прочитанный прогресс.
func (p *Progress) Restore(level, score, lives int) {
	p.Level, p.Score, p.Lives = level, score, lives
	// Порог бонусной жизни сдвигаем за уже набранный счёт, иначе при
	// продолжении игры сразу посыплются жизни.
	if p.bonusStep > 0 {
		p.nextBonusAt = p.bonusStep
		for p.nextBonusAt <= p.Score {
			p.nextBonusAt += p.bonusStep
		}
	}
}

// NewProgress начинает новую партию.
func NewProgress(lives, levelCount, bonusEvery int) *Progress {
	if bonusEvery <= 0 {
		bonusEvery = 20000
	}
	return &Progress{
		Lives:       lives,
		LevelCount:  levelCount,
		bonusStep:   bonusEvery,
		nextBonusAt: bonusEvery,
	}
}

// AddScore начисляет очки и возвращает true, если за них дали жизнь.
//
// Бонусная жизнь за очки — механика родом из аркадных автоматов: она даёт
// смысл собирать сокровища даже тогда, когда до выхода уже рукой подать.
func (p *Progress) AddScore(points int) bool {
	if points <= 0 {
		return false
	}
	p.Score += points
	if p.bonusStep > 0 && p.Score >= p.nextBonusAt {
		p.Lives++
		// Считаем от достигнутого, чтобы за один жирный трофей не сыпалось
		// сразу несколько жизней.
		for p.Score >= p.nextBonusAt {
			p.nextBonusAt += p.bonusStep
		}
		return true
	}
	return false
}

// LoseLife отнимает жизнь и сообщает, остались ли ещё.
func (p *Progress) LoseLife() bool {
	if p.Lives > 0 {
		p.Lives--
	}
	return p.Lives > 0
}

// NextLevel переводит на следующий уровень.
// Возвращает false, если уровни кончились — значит, игра пройдена.
func (p *Progress) NextLevel() bool {
	if p.Level+1 >= p.LevelCount {
		return false
	}
	p.Level++
	return true
}

// Reset начинает партию заново, сохраняя число уровней.
func (p *Progress) Reset(lives int) {
	p.Level = 0
	p.Score = 0
	p.Lives = lives
	p.Warped = false
	p.nextBonusAt = p.bonusStep
}
