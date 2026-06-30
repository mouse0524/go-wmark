package layout

// Positions 返回宫格中所有水印中心点坐标(相对画布)
// canvasW, canvasH: 画布宽高
// textW, textH: 单个水印的宽高
// margin: 边距
func Positions(canvasW, canvasH, textW, textH, margin int, grid GridLayout) []Point {
	if grid == GridTile {
		return tilePositions(canvasW, canvasH, textW, textH, margin)
	}

	var n int
	switch grid {
	case Grid1:
		n = 1
	case Grid2:
		n = 2
	case Grid4:
		n = 4
	case Grid9:
		n = 9
	case Grid16:
		n = 16
	case Grid25:
		n = 25
	default:
		n = 9
	}

	cols, rows := gridDims(grid)
	if grid == Grid2 {
		// 2 个点: 对角
		pts := []Point{
			{X: margin + textW/2, Y: margin + textH/2},
			{X: canvasW - margin - textW/2, Y: canvasH - margin - textH/2},
		}
		return pts
	}
	if grid == Grid1 {
		return []Point{{X: canvasW / 2, Y: canvasH / 2}}
	}

	pts := make([]Point, 0, n)
	cellW := (canvasW - 2*margin) / cols
	cellH := (canvasH - 2*margin) / rows
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			x := margin + cellW*c + cellW/2
			y := margin + cellH*r + cellH/2
			pts = append(pts, Point{X: x, Y: y})
		}
	}
	return pts
}

func gridDims(grid GridLayout) (cols, rows int) {
	switch grid {
	case Grid4:
		return 2, 2
	case Grid9:
		return 3, 3
	case Grid16:
		return 4, 4
	case Grid25:
		return 5, 5
	}
	return 3, 3
}

func tilePositions(canvasW, canvasH, textW, textH, margin int) []Point {
	stepX := textW + margin
	stepY := textH + margin
	if stepX <= 0 {
		stepX = textW
	}
	if stepY <= 0 {
		stepY = textH
	}

	var pts []Point
	for y := margin + textH/2; y < canvasH; y += stepY {
		for x := margin + textW/2; x < canvasW; x += stepX {
			pts = append(pts, Point{X: x, Y: y})
		}
	}
	return pts
}
