package tileset

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
)

// RenderLevel рисует карту уровня настоящими тайлами и сохраняет в PNG.
//
// Это самая честная проверка работы экстрактора: если графика разобрана верно,
// а карта прочитана правильно, то и только тогда картинка окажется похожей на
// уровень из игры. Любая ошибка в смещениях, палитре или порядке битовых
// плоскостей тут же бросится в глаза.
func RenderLevel(set *Set, tiles []byte, width, height, tileSize int, path string) error {
	img := image.NewRGBA(image.Rect(0, 0, width*tileSize, height*tileSize))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.RGBA{0, 0, 0, 255}},
		image.Point{}, draw.Src)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			id := int(tiles[y*width+x])
			if id < 0 || id >= len(set.Tiles) {
				continue
			}
			t := set.Tiles[id]
			// Тайлы уровня рисуем непрозрачными: чёрный тут — честный чёрный.
			sub := t.Image(set.Palette, false)
			draw.Draw(img,
				image.Rect(x*tileSize, y*tileSize, x*tileSize+t.W, y*tileSize+t.H),
				sub, image.Point{}, draw.Over)
		}
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	return png.Encode(f, img)
}
