package state

import (
	"github.com/shpaker/dddave/internal/port"
)

// Тайлы титульного экрана в нумерации VGA-набора.
const (
	// logoFirstTile — первый из четырёх кадров логотипа «Dangerous Dave».
	// Буквы в оригинале горят, и анимация огня разложена на четыре кадра.
	logoFirstTile = 144
	logoFrames    = 4
	// logoFrameTicks — сколько тактов держится один кадр пламени.
	logoFrameTicks = 6
)

// TitleScreen — титульный экран.
//
// В 1990-м такой экран был не украшением, а необходимостью: игра стартовала
// мгновенно, и без заставки игрок не успевал понять, что вообще запустилось.
// Ромеро всегда относился к титульным экранам как к обложке пластинки — по ним
// игру узнавали на дискетах, ходивших по рукам.
type TitleScreen struct {
	ticks int
	// ready сообщает, загружена ли графика: без неё рисуем текстовую версию.
	ready bool
}

// NewTitle создаёт титульный экран. graphics говорит, есть ли тайлсет.
func NewTitle(graphics bool) *TitleScreen { return &TitleScreen{ready: graphics} }

// ID возвращает имя состояния.
func (t *TitleScreen) ID() ID { return Title }

// Enter сбрасывает анимацию.
func (t *TitleScreen) Enter(ID) { t.ticks = 0 }

// Update слушает клавиши: подтверждение начинает игру, выход закрывает её.
func (t *TitleScreen) Update(in port.Input) ID {
	t.ticks++
	if in == nil {
		return None
	}
	if in.JustPressed(port.ActionQuit) {
		return Quit
	}
	if in.JustPressed(port.ActionConfirm) || in.JustPressed(port.ActionJump) {
		return Playing
	}
	return None
}

// Draw рисует логотип и подсказки.
func (t *TitleScreen) Draw(r port.Renderer) {
	r.Fill(port.RGB(0, 0, 0))

	if t.ready {
		frame := logoFirstTile + (t.ticks/logoFrameTicks)%logoFrames
		w, _ := r.TileSize(frame)
		r.DrawTile(frame, (320-w)/2, 18, false)
	} else {
		r.DrawText(112, 30, "DANGEROUS DAVE", port.RGB(255, 170, 0))
	}

	r.DrawText(88, 96, "IN THE DESERTED", port.RGB(170, 170, 170))
	r.DrawText(92, 110, "PIRATE'S HIDEOUT!", port.RGB(170, 170, 170))

	// Мигающая подсказка — приём родом из аркадных автоматов.
	if (t.ticks/20)%2 == 0 {
		r.DrawText(84, 140, "PRESS ENTER TO PLAY", port.RGB(255, 255, 85))
	}

	r.DrawText(52, 168, "ORIGINAL BY JOHN ROMERO, 1990", port.RGB(85, 85, 120))
	r.DrawText(100, 182, "REMAKE: ESC QUITS", port.RGB(85, 85, 120))
}

var _ State = (*TitleScreen)(nil)
