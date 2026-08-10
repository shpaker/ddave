package state

import (
	"fmt"

	"github.com/shpaker/dddave/internal/port"
)

// Boot — временное состояние ранних этапов.
//
// Его задача — показать, что каркас живой и что оригинальные файлы найдены и
// проверены. На третьем этапе его заменят настоящий титульный экран и игровой
// режим.
type Boot struct {
	ticks int
	// report — строки отчёта о найденных оригинальных файлах.
	report []string
	// ok сообщает, всё ли в порядке с ресурсами.
	ok bool
}

// NewBoot создаёт заглушку с отчётом о ресурсах.
func NewBoot(report []string, ok bool) *Boot {
	return &Boot{report: report, ok: ok}
}

// ID возвращает имя состояния.
func (b *Boot) ID() ID { return Title }

// Enter сбрасывает счётчик тактов.
func (b *Boot) Enter(ID) { b.ticks = 0 }

// Update считает такты и слушает выход.
func (b *Boot) Update(in port.Input) ID {
	b.ticks++
	if in != nil && in.JustPressed(port.ActionQuit) {
		return Quit
	}
	return None
}

// Draw рисует заголовок, статус ресурсов и бегущий индикатор тактов.
func (b *Boot) Draw(r port.Renderer) {
	r.Fill(port.RGB(0, 0, 40))

	r.DrawText(8, 14, "DDDAVE", port.RGB(255, 255, 85))
	r.DrawText(70, 14, "Dangerous Dave remake", port.RGB(120, 120, 160))

	// Тексты на экране — латиницей: встроенный растровый шрифт кириллицы не
	// знает, да и оригинал 1990 года был англоязычным.
	status, statusColor := "ORIGINAL GAME FILES NOT FOUND", port.RGB(255, 85, 85)
	if b.ok {
		status, statusColor = "ORIGINAL VERIFIED - DATA READABLE", port.RGB(85, 255, 85)
	}
	r.DrawText(8, 32, status, statusColor)
	r.FillRect(8, 47, 304, 1, statusColor)

	y := 56
	for _, line := range b.report {
		r.DrawText(8, y, line, port.RGB(170, 170, 170))
		y += 12
		if y > 168 {
			break
		}
	}

	// Бегущий квадратик — доказательство, что такты идут.
	x := 8 + (b.ticks*2)%296
	r.FillRect(x, 172, 8, 4, port.RGB(255, 255, 85))
	r.DrawText(8, 184, fmt.Sprintf("ticks: %d    ESC - quit", b.ticks), port.RGB(100, 100, 120))
}

var _ State = (*Boot)(nil)
