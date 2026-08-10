// Copyright 2026 The Ebitengine Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// vmdriver — headless-драйвер для DDDAVE.
//
// Основан на шаблоне из скилла run-ebitengine-app-headless репозитория
// Ebitengine и доработан под наши нужды: вместо правки кода под каждый
// эксперимент сценарий ввода задаётся строкой в флаге -script.
//
// Формат сценария — команды через запятую:
//
//	t:120     прокрутить 120 тактов
//	+Right    зажать клавишу
//	-Right    отпустить клавишу
//	tap:Alt   нажать и отпустить за один такт
//	shot      снять промежуточный кадр в отдельный PNG
//
// Пример: прошагать вправо и прыгнуть, сняв три кадра:
//
//	go run ./tools/vmdriver -pkg ./cmd/dave -script "t:30,shot,+Right,t:60,shot,tap:Alt,t:40,shot"
package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"image/png"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/exp/vmhost"
)

var (
	pkg      = flag.String("pkg", "./cmd/dave", "пакет игры-гостя")
	ticks    = flag.Int("ticks", 60, "сколько тактов прокрутить, если сценарий не задан")
	out      = flag.String("out", "frame.png", "куда положить финальный кадр")
	logicalW = flag.Int("w", 320, "логическая ширина экрана")
	logicalH = flag.Int("h", 200, "логическая высота экрана")
	script   = flag.String("script", "", "сценарий ввода, см. комментарий в начале файла")
	guestDir = flag.String("dir", "", "рабочий каталог гостя (по умолчанию текущий)")
)

// keyNames — клавиши, доступные в сценарии.
var keyNames = map[string]ebiten.Key{
	"Left": ebiten.KeyArrowLeft, "Right": ebiten.KeyArrowRight,
	"Up": ebiten.KeyArrowUp, "Down": ebiten.KeyArrowDown,
	"Alt": ebiten.KeyAltLeft, "Ctrl": ebiten.KeyControlLeft,
	"Shift": ebiten.KeyShiftLeft, "Space": ebiten.KeySpace,
	"Enter": ebiten.KeyEnter, "Esc": ebiten.KeyEscape,
	"V": ebiten.KeyV, "F1": ebiten.KeyF1, "F2": ebiten.KeyF2, "F3": ebiten.KeyF3, "F4": ebiten.KeyF4,
	"A": ebiten.KeyA, "D": ebiten.KeyD, "W": ebiten.KeyW, "S": ebiten.KeyS,
	"Z": ebiten.KeyZ, "X": ebiten.KeyX, "C": ebiten.KeyC,
	"1": ebiten.KeyDigit1, "2": ebiten.KeyDigit2, "3": ebiten.KeyDigit3,
	"4": ebiten.KeyDigit4, "5": ebiten.KeyDigit5, "6": ebiten.KeyDigit6,
	"7": ebiten.KeyDigit7, "8": ebiten.KeyDigit8, "9": ebiten.KeyDigit9,
	"0": ebiten.KeyDigit0,
}

// driver — хост: сам является ebiten.Game и гоняет одного гостя.
type driver struct {
	guest              *vmhost.GuestSession
	screen             *ebiten.Image
	dumped             bool
	guestSessionClosed bool
	closeErr           error
	shots              int

	audioStreams []*vmhost.GuestAudioStream
}

func (d *driver) onAudioStream(s *vmhost.GuestAudioStream) {
	d.audioStreams = append(d.audioStreams, s)
}

func (d *driver) appendAudioStreams(dst []*vmhost.GuestAudioStream) []*vmhost.GuestAudioStream {
	d.audioStreams = slices.DeleteFunc(d.audioStreams, func(s *vmhost.GuestAudioStream) bool {
		return s.IsClosed()
	})
	return append(dst, d.audioStreams...)
}

func (d *driver) Update() error {
	defer func() {
		if err := d.guest.Close(); err != nil {
			d.closeErr = err
		}
		d.guestSessionClosed = true
	}()

	scale := ebiten.Monitor().DeviceScaleFactor()
	d.screen = ebiten.NewImage(int(float64(*logicalW)*scale), int(float64(*logicalH)*scale))
	if err := d.guest.SetOutsideScreen(d.screen); err != nil {
		return err
	}

	if err := d.runScript(); err != nil {
		return err
	}

	d.guest.AdvanceFrame()
	if !d.guest.WaitFrame() {
		return ebiten.Termination
	}
	if !d.guest.CompositeFrame() {
		return errors.New("не удалось скомпоновать кадр гостя")
	}

	// Заодно сообщим, что гость наиграл по звуку — пригодится на этапе звука.
	if streams := d.appendAudioStreams(nil); len(streams) > 0 {
		slog.Info("гость играет звук", "потоков", len(streams),
			"частота", d.guest.AudioSampleRate())
	}

	if err := d.dump(*out); err != nil {
		return err
	}
	d.dumped = true
	return ebiten.Termination
}

// runScript исполняет сценарий ввода из флага -script.
func (d *driver) runScript() error {
	if strings.TrimSpace(*script) == "" {
		d.guest.AdvanceTicks(*ticks)
		return nil
	}

	for _, raw := range strings.Split(*script, ",") {
		cmd := strings.TrimSpace(raw)
		if cmd == "" {
			continue
		}
		switch {
		case cmd == "shot":
			if err := d.snapshot(d.shots); err != nil {
				return err
			}
			d.shots++

		case strings.HasPrefix(cmd, "t:"):
			n, err := strconv.Atoi(cmd[2:])
			if err != nil {
				return fmt.Errorf("сценарий: не понял число тактов в %q: %w", cmd, err)
			}
			d.guest.AdvanceTicks(n)

		case strings.HasPrefix(cmd, "tap:"):
			key, err := lookupKey(cmd[4:])
			if err != nil {
				return err
			}
			d.guest.PressKey(key)
			d.guest.AdvanceTicks(1)
			d.guest.ReleaseKey(key)
			d.guest.AdvanceTicks(1)

		case strings.HasPrefix(cmd, "+"):
			key, err := lookupKey(cmd[1:])
			if err != nil {
				return err
			}
			d.guest.PressKey(key)

		case strings.HasPrefix(cmd, "-"):
			key, err := lookupKey(cmd[1:])
			if err != nil {
				return err
			}
			d.guest.ReleaseKey(key)

		default:
			return fmt.Errorf("сценарий: непонятная команда %q", cmd)
		}
	}
	return nil
}

func lookupKey(name string) (ebiten.Key, error) {
	key, ok := keyNames[strings.TrimSpace(name)]
	if !ok {
		return 0, fmt.Errorf("сценарий: неизвестная клавиша %q", name)
	}
	return key, nil
}

// snapshot снимает промежуточный кадр в отдельный файл.
func (d *driver) snapshot(index int) error {
	d.guest.AdvanceFrame()
	if !d.guest.WaitFrame() {
		return fmt.Errorf("кадр %d не отрисовался: %w", index, d.guest.Err())
	}
	if !d.guest.CompositeFrame() {
		return fmt.Errorf("кадр %d не скомпоновался", index)
	}
	return d.dump(fmt.Sprintf("%s_%02d.png", strings.TrimSuffix(*out, ".png"), index))
}

func (d *driver) dump(path string) error {
	b := d.screen.Bounds()
	img := image.NewRGBA(b)
	d.screen.ReadPixels(img.Pix)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		_ = f.Close()
	}()
	return png.Encode(f, img)
}

func (d *driver) Draw(*ebiten.Image) {}

func (d *driver) Layout(outsideWidth, outsideHeight int) (int, int) {
	return outsideWidth, outsideHeight
}

func main() {
	if err := xmain(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func xmain() error {
	flag.Parse()
	if *pkg == "" {
		return errors.New("укажите пакет гостя через -pkg")
	}

	dir, err := os.MkdirTemp("", "vg")
	if err != nil {
		return err
	}
	defer func() {
		_ = os.RemoveAll(dir)
	}()

	ln, err := net.Listen("unix", filepath.Join(dir, "g.sock"))
	if err != nil {
		return err
	}
	defer func() {
		_ = ln.Close()
	}()

	endpoint, err := vmhost.EndpointURLFromAddr(ln.Addr())
	if err != nil {
		return err
	}

	guestBin := filepath.Join(dir, "guest")
	build := exec.Command("go", "build", "-tags", "ebitenginevm", "-o", guestBin, *pkg)
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		return fmt.Errorf("сборка гостя не удалась: %w", err)
	}

	cmd := exec.Command(guestBin)
	cmd.Env = append(os.Environ(), "EBITENGINE_VM_ENDPOINT="+endpoint)
	cmd.Stderr = os.Stderr
	if *guestDir != "" {
		cmd.Dir = *guestDir
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("не удалось запустить гостя: %w", err)
	}
	var processDone bool
	defer func() {
		if processDone {
			return
		}
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()

	if dl, ok := ln.(interface{ SetDeadline(time.Time) error }); ok {
		if err := dl.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
			return err
		}
	}
	conn, err := ln.Accept()
	if err != nil {
		return fmt.Errorf("гость не подключился: %w", err)
	}
	if err := ln.Close(); err != nil {
		return fmt.Errorf("не удалось закрыть слушателя: %w", err)
	}

	d := &driver{}
	guest, err := vmhost.NewGuestSession(conn, &vmhost.NewGuestSessionOptions{
		IdleTimeout:   20 * time.Second,
		OnAudioStream: d.onAudioStream,
	})
	if err != nil {
		return err
	}
	d.guest = guest

	ebiten.SetWindowVisible(false)
	runErr := ebiten.RunGame(d)

	if d.closeErr != nil {
		slog.Warn("сессия гостя закрылась с ошибкой", "err", d.closeErr)
	}
	var waitErr error
	if d.guestSessionClosed {
		waitErr = waitForGuestExit(cmd)
	} else {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}
	processDone = true

	if runErr != nil {
		return fmt.Errorf("прогон хоста упал: %w", runErr)
	}
	if waitErr != nil {
		return waitErr
	}
	if err := guest.Err(); err != nil && !errors.Is(err, ebiten.Termination) {
		return fmt.Errorf("сессия гостя упала: %w", err)
	}
	if !d.dumped {
		if err := guest.Err(); err != nil {
			return fmt.Errorf("гость завершился раньше, чем сняли кадр: %w", err)
		}
		return errors.New("кадр не снят: прогон должен пройти хотя бы один такт")
	}
	slog.Info("кадр записан", "path", *out, "снимков", d.shots)
	return nil
}

func waitForGuestExit(cmd *exec.Cmd) error {
	const guestExitTimeout = 30 * time.Second

	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()
	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("гость завершился с ошибкой: %w", err)
		}
		return nil
	case <-time.After(guestExitTimeout):
		_ = cmd.Process.Kill()
		<-done
		return fmt.Errorf("гость не завершился за %v (не завис ли его Update?)", guestExitTimeout)
	}
}
