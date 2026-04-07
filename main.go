package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/pedro-git-projects/vim-snake/game"
)

func main() {
	ebiten.SetWindowSize(game.WindowWidth, game.WindowHeight)
	ebiten.SetWindowTitle(game.WindowTitle)
	if err := ebiten.RunGame(game.NewEngine(152, 122)); err != nil {
		log.Fatal(err)
	}
}
