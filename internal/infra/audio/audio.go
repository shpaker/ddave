// Package audio проигрывает извлечённые звуки через Ebitengine.
//
// Звуки лежат обычными WAV-файлами в assets/sounds: их можно послушать в любом
// проигрывателе, а можно подменить своими — игра просто читает файлы по именам.
package audio

import (
	"bytes"
	"fmt"
	"io/fs"
	"path"
	"strings"

	eaudio "github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"

	"github.com/shpaker/dddave/internal/port"
)

// sampleRate — частота, с которой экстрактор сохранил звуки.
const sampleRate = 44100

// Player — реализация звукового порта.
type Player struct {
	ctx *eaudio.Context
	// clips — заранее раскодированные звуки, готовые к проигрыванию.
	clips map[string][]byte
	// enabled позволяет выключить звук целиком.
	enabled bool
}

// New загружает все WAV-файлы из каталога.
//
// Звуки короткие (весь набор — тринадцать секунд), поэтому держим их в памяти
// целиком: так проигрывание не спотыкается о диск в самый неподходящий момент.
func New(fsys fs.FS, dir string) (*Player, error) {
	paths, err := fs.Glob(fsys, path.Join(dir, "*.wav"))
	if err != nil {
		return nil, fmt.Errorf("поиск звуков в %s: %w", dir, err)
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("в %s нет ни одного звука", dir)
	}

	p := &Player{
		ctx:     eaudio.NewContext(sampleRate),
		clips:   make(map[string][]byte, len(paths)),
		enabled: true,
	}

	for _, clipPath := range paths {
		raw, err := fs.ReadFile(fsys, clipPath)
		if err != nil {
			return nil, fmt.Errorf("чтение %s: %w", clipPath, err)
		}
		stream, err := wav.DecodeF32(bytes.NewReader(raw))
		if err != nil {
			return nil, fmt.Errorf("разбор %s: %w", clipPath, err)
		}
		pcm := make([]byte, stream.Length())
		if _, err := readFull(stream, pcm); err != nil {
			return nil, fmt.Errorf("чтение сэмплов %s: %w", clipPath, err)
		}
		name := strings.TrimSuffix(path.Base(clipPath), ".wav")
		p.clips[name] = pcm
	}
	return p, nil
}

// readFull вычитывает поток целиком.
func readFull(r interface{ Read([]byte) (int, error) }, buf []byte) (int, error) {
	total := 0
	for total < len(buf) {
		n, err := r.Read(buf[total:])
		total += n
		if err != nil {
			if total > 0 {
				return total, nil
			}
			return total, err
		}
		if n == 0 {
			break
		}
	}
	return total, nil
}

// SetEnabled включает или выключает звук.
func (p *Player) SetEnabled(v bool) { p.enabled = v }

// Enabled сообщает, включён ли звук.
func (p *Player) Enabled() bool { return p.enabled }

// Play проигрывает звук по имени. Неизвестное имя молча игнорируется:
// отсутствие звука не повод ронять игру.
func (p *Player) Play(name string) {
	if p == nil || !p.enabled {
		return
	}
	pcm, ok := p.clips[name]
	if !ok {
		return
	}
	pl := p.ctx.NewPlayerF32FromBytes(pcm)
	pl.Play()
}

// Names возвращает список загруженных звуков — пригодится для отладки.
func (p *Player) Names() []string {
	out := make([]string, 0, len(p.clips))
	for n := range p.clips {
		out = append(out, n)
	}
	return out
}

var _ port.Sound = (*Player)(nil)
