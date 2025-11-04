package main

import (
	//	"image/color"
	"image"
	"log/slog"

	//	"math"
	"os"

	//	"github.com/elemir/stormfell/algo"
	"github.com/elemir/gloomo"
	"github.com/elemir/gloomo/container"
	"github.com/elemir/gloomo/draw"
	gid "github.com/elemir/gloomo/id"
	"github.com/elemir/gloomo/repo"

	//	"github.com/elemir/stormfell/initialize"
	//	"github.com/elemir/stormfell/model"
	"github.com/hajimehoshi/ebiten/v2"
)

type Render interface {
	Draw(img *ebiten.Image)
}

type Game struct {
	w, h int
	// tileMap model.TileMap
	render Render
}

func (g *Game) Draw(img *ebiten.Image) {
	/*
		for i := range g.w {
			for j := range g.h {
				col := uint8(g.tileMap[i/4][j/4] * 127)
				img.Set(i, j, color.RGBA{col, col, col, 255})
			}
		}
	*/
	g.render.Draw(img)
}

func (g *Game) Update() error {
	return nil
}

func (g *Game) Layout(w int, h int) (int, int) {
	g.w, g.h = w, h

	return w, h
}

func main() {
	/*
		perlinNoise := algo.NewPerlinNoise()
		fractalNoise := algo.NewFractalNoise(perlinNoise, 8, 0.5)

		tileMap := initialize.TileMap{
			Coeff:  0.05,
			Width:  1000,
			Height: 1000,
			Noise:  fractalNoise,
			Levels: []float64{-0.3, 0},
		}
	*/

	var nodes container.SparseArray[draw.Node]
	var idGen gid.Generator

	nodeRepo := &repo.Node{
		Nodes: &nodes,
	}

	rend := gloomo.NewRender(nodeRepo)
	id := idGen.New()

	nodeRepo.Upsert(id, draw.Node{
		Draw:     draw.Rect(nodeRepo),
		Position: image.Pt(100, 100),
		Size:     image.Pt(64, 64),
	})

	ebiten.SetFullscreen(true)

	if err := ebiten.RunGame(&Game{
		render: rend,
		//		tileMap: tileMap.TileMap(),
	}); err != nil {
		slog.Error("Unable to run game", slog.Any("err", err))
		os.Exit(-1)
	}

	// Create noise generator
	// Create map
}
