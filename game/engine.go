package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Engine struct {
	snakeX, snakeY float32
}

func (e *Engine) Update() error {
	e.MoveSnake()
	return nil
}

func NewEngine(x, y float32) *Engine {
	return &Engine{
		snakeX: x,
		snakeY: y,
	}
}

func (e *Engine) Draw(screen *ebiten.Image) {
	vector.FillRect(
		screen,
		e.snakeX, e.snakeY,
		16, 16,
		color.RGBA{255, 100, 100, 255},
		false,
	)
}

func (e *Engine) MoveSnake() {
	switch {
	case ebiten.IsKeyPressed(ebiten.KeyK):
		e.snakeY -= playerSpeed
	case ebiten.IsKeyPressed(ebiten.KeyJ):
		e.snakeY += playerSpeed
	case ebiten.IsKeyPressed(ebiten.KeyH):
		e.snakeX -= playerSpeed
	case ebiten.IsKeyPressed(ebiten.KeyL):
		e.snakeX += playerSpeed
	}
}

func (e *Engine) Layout(outsideWidth, outSideHeight int) (int, int) {
	return outsideWidth, outSideHeight
}
