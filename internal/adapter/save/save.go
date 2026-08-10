// Package save хранит прогресс игрока в обычном текстовом файле.
//
// В оригинале сохранения не было вовсе: умер последним Дэйвом — начинай с
// первого уровня. Мы это смягчаем, но в духе всего остального проекта — сейв
// лежит человекочитаемым текстом рядом с игрой. Его можно открыть, почитать
// и, если рука не дрогнет, поправить.
package save

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// State — то, что мы помним между запусками.
type State struct {
	Level int
	Score int
	Lives int
}

// Valid проверяет, что сейв не испорчен правкой руками.
func (s State) Valid(levelCount int) bool {
	return s.Level >= 0 && s.Level < levelCount &&
		s.Score >= 0 && s.Lives > 0
}

// Save записывает прогресс.
//
// Пишем через временный файл и переименование: если игру закроют ровно в
// момент записи, старый сейв уцелеет, а не превратится в огрызок.
func Save(path string, s State) error {
	tmp := path + ".tmp"
	body := fmt.Sprintf(
		"# DDDAVE save file. Правится руками на свой страх и риск.\n"+
			"level = %d\nscore = %d\nlives = %d\n",
		s.Level, s.Score, s.Lives)

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("создание каталога для сейва: %w", err)
	}
	if err := os.WriteFile(tmp, []byte(body), 0o644); err != nil {
		return fmt.Errorf("запись сейва: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("замена сейва: %w", err)
	}
	return nil
}

// Load читает прогресс. Отсутствие файла — не ошибка, а обычное дело.
func Load(path string) (State, bool, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return State{}, false, nil
	}
	if err != nil {
		return State{}, false, fmt.Errorf("чтение сейва: %w", err)
	}
	defer func() { _ = f.Close() }()

	var s State
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			continue
		}
		switch strings.TrimSpace(key) {
		case "level":
			s.Level = n
		case "score":
			s.Score = n
		case "lives":
			s.Lives = n
		}
	}
	if err := sc.Err(); err != nil {
		return State{}, false, fmt.Errorf("разбор сейва: %w", err)
	}
	return s, true, nil
}

// Clear удаляет сейв. Вызывается, когда кончились жизни: начинать надо
// сначала, как в оригинале.
func Clear(path string) error {
	err := os.Remove(path)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("удаление сейва: %w", err)
	}
	return nil
}
