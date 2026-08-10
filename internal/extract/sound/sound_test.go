package sound

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/shpaker/dddave/internal/extract/lzexe"
)

const headerSize = 0x200

func loadImage(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "original", "DAVE.EXE"))
	if err != nil {
		t.Skip("нет original/DAVE.EXE — тест пропущен")
	}
	image, _, err := lzexe.LoadModule(raw)
	if err != nil {
		t.Fatalf("LoadModule: %v", err)
	}
	return image
}

func TestExtractSounds(t *testing.T) {
	sounds, err := Extract(loadImage(t), headerSize)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	// Настоящих звуков в игре двенадцать; остальные слоты помечены авторами
	// как «->UNUSED<-» и отбрасываются.
	if len(sounds) != 12 {
		t.Errorf("звуков %d, ожидали 12", len(sounds))
	}

	byName := map[string]Sound{}
	for _, s := range sounds {
		byName[s.Name] = s
	}
	for _, want := range []string{"HitWall", "Jumping", "GotTrophy", "explosion", "OUCH!"} {
		if _, ok := byName[want]; !ok {
			t.Errorf("не нашёлся звук %q", want)
		}
	}

	// Звук — это последовательность делителей, а не пустота.
	for _, s := range sounds {
		if len(s.Divisors) == 0 {
			t.Errorf("звук %q пуст", s.Name)
		}
		if s.Duration() <= 0 || s.Duration() > 10 {
			t.Errorf("звук %q длится %.2f сек — неправдоподобно", s.Name, s.Duration())
		}
	}
}

// Проверяем, что делители дают слышимые человеком частоты.
func TestFrequenciesAreAudible(t *testing.T) {
	sounds, err := Extract(loadImage(t), headerSize)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range sounds {
		for _, d := range s.Divisors {
			if d == 0 {
				continue // тишина
			}
			freq := float64(pitTimerFrequency) / float64(d)
			if freq < 20 || freq > 20000 {
				t.Errorf("звук %q: частота %.0f Гц вне слышимого диапазона (делитель %d)",
					s.Name, freq, d)
				break
			}
		}
	}
}

func TestRenderProducesSquareWave(t *testing.T) {
	s := Sound{
		Name: "test",
		// 1193182/2394 ≈ 498 Гц, близко к ноте «си».
		Divisors: []uint16{2394, 0, 2394},
	}
	pcm := s.Render(44100, 0.5)

	wantLen := 3 * (44100 / updateRate)
	if len(pcm) != wantLen {
		t.Fatalf("сэмплов %d, ожидали %d", len(pcm), wantLen)
	}

	// В середине — тишина.
	step := 44100 / updateRate
	for i := step; i < 2*step; i++ {
		if pcm[i] != 0 {
			t.Fatalf("на месте тишины сэмпл %d = %d", i, pcm[i])
		}
	}
	// А по краям — колебания.
	var high, low int
	for i := 0; i < step; i++ {
		if pcm[i] > 0 {
			high++
		}
		if pcm[i] < 0 {
			low++
		}
	}
	if high == 0 || low == 0 {
		t.Errorf("это не квадратная волна: плюсов %d, минусов %d", high, low)
	}
}

func TestSafeFileName(t *testing.T) {
	tests := map[string]string{
		"OUCH!":       "ouch",
		"GotTrophy":   "gottrophy",
		"HitWall":     "hitwall",
		"Flying!":     "flying",
		"GotSomethng": "gotsomethng",
		"":            "sound",
	}
	for in, want := range tests {
		if got := SafeFileName(in); got != want {
			t.Errorf("SafeFileName(%q) = %q, хотели %q", in, got, want)
		}
	}
}

// WAV должен получаться валидным: правильный заголовок и непустые данные.
func TestWriteWAV(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.wav")
	samples := make([]int16, 100)
	for i := range samples {
		samples[i] = int16(i * 100)
	}
	if err := WriteWAV(path, samples, 44100); err != nil {
		t.Fatalf("WriteWAV: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != 44+len(samples)*2 {
		t.Errorf("размер файла %d, ожидали %d", len(data), 44+len(samples)*2)
	}
	if string(data[:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		t.Errorf("это не WAV: %q %q", data[:4], data[8:12])
	}
	if string(data[36:40]) != "data" {
		t.Errorf("нет блока data: %q", data[36:40])
	}
}
