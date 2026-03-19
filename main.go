package main

import (
	"fmt"
	"image/color"
	_ "image/jpeg"
	"log"
	"math"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
)

const (
	tileSpacing  = 1  // spacing
	headerHeight = 60 // header
	// game states
	StateMenu    = 0
	StatePlaying = 1
	StateRules   = 2
)

// Global dimension variables
var (
	gameWidth, gameHeight int

	gameFont  font.Face
	smallFont font.Face
	hugeFont  font.Face

	mineImage *ebiten.Image
)

func init() {
	tt, err := opentype.Parse(goregular.TTF)
	if err != nil {
		log.Fatal(err)
	}

	// fonts
	const dpi = 72
	gameFont, err = opentype.NewFace(tt, &opentype.FaceOptions{
		Size:    20,
		DPI:     dpi,
		Hinting: font.HintingFull,
	})
	if err != nil {
		log.Fatal(err)
	}
	smallFont, err = opentype.NewFace(tt, &opentype.FaceOptions{
		Size:    14,
		DPI:     dpi,
		Hinting: font.HintingFull,
	})
	if err != nil {
		log.Fatal(err)
	}
	hugeFont, err = opentype.NewFace(tt, &opentype.FaceOptions{
		Size:    72,
		DPI:     dpi,
		Hinting: font.HintingFull,
	})
	if err != nil {
		log.Fatal(err)
	}

	// bomb image
	img, _, err := ebitenutil.NewImageFromFile("img_bomb.jpg")
	if err != nil {
		log.Printf("Bomb image not found. Using a circle instead.")
	} else {
		mineImage = img
	}
}

// Rules text
const rulesText = `The game is about revealing tiles on the board in such a way
as to not hit a mine.

Each revealed tile shows the number of mines directly
touching that tile (from one to eight; if there are zero mines,
the tile will have no number).

Use these numbers to deduce where the mines are hidden.

If you mark a tile with a flag, it is protected from being revealed,
preventing accidental mine triggers.

CONTROLS:
Left Mouse Button: Reveal tile.
Right Mouse Button: Flag / Question mark / Empty tile.
Hint: "HINT" button / "h" key.`

// board
type Cell struct {
	touching                      int
	mine, revealed, flagged, question bool
}
type Board struct {
	rows, cols, mines, revealedCount, flagCount, questionCount int
	cells                                                      [][]Cell
	placed, gameOver, won                                      bool
}

func NewBoard(r, c, m int) *Board {
	cells := make([][]Cell, r)
	for i := range cells {
		cells[i] = make([]Cell, c)
	}
	return &Board{
		rows: r, cols: c, mines: m,
		cells: cells, placed: false, revealedCount: 0,
		gameOver: false, won: false,
		flagCount: 0, questionCount: 0,
	}
}

func (b *Board) inBounds(x, y int) bool {
	return x >= 0 && x < b.rows && y >= 0 && y < b.cols
}

func (b *Board) neighbors(x, y int) [][2]int {
	var n [][2]int
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			if dx == 0 && dy == 0 {
				continue
			}
			nx, ny := x+dx, y+dy
			if b.inBounds(nx, ny) {
				n = append(n, [2]int{nx, ny})
			}
		}
	}
	return n
}

func (b *Board) placeMines(exX, exY int) {
	if b.placed {
		return
	}
	rand.Seed(time.Now().UnixNano())
	exclude := map[int]bool{}
	exclude[exX*b.cols+exY] = true
	for _, p := range b.neighbors(exX, exY) {
		exclude[p[0]*b.cols+p[1]] = true
	}
	remaining := b.mines
	total := b.rows * b.cols
	if remaining > total-len(exclude) {
		remaining = total - len(exclude)
	}
	for remaining > 0 {
		i := rand.Intn(total)
		if exclude[i] {
			continue
		}
		x := i / b.cols
		y := i % b.cols
		if b.cells[x][y].mine {
			continue
		}
		b.cells[x][y].mine = true
		remaining--
	}
	for x := 0; x < b.rows; x++ {
		for y := 0; y < b.cols; y++ {
			if b.cells[x][y].mine {
				continue
			}
			cnt := 0
			for _, n := range b.neighbors(x, y) {
				if b.cells[n[0]][n[1]].mine {
					cnt++
				}
			}
			b.cells[x][y].touching = cnt
		}
	}
	b.placed = true
}

func (b *Board) reveal(x, y int) {
	if !b.inBounds(x, y) || b.gameOver || b.won {
		return
	}
	if !b.placed {
		b.placeMines(x, y)
	}
	cell := &b.cells[x][y]

	if cell.revealed || cell.flagged || cell.question {
		return
	}

	cell.revealed = true
	b.revealedCount++
	if cell.mine {
		b.gameOver = true
		b.revealAllMines()
		return
	}
	if b.checkWin() {
		b.won = true
		b.gameOver = true
		b.flagAllMines()
		return
	}
	if cell.touching == 0 {
		for _, n := range b.neighbors(x, y) {
			nx, ny := n[0], n[1]
			if !b.cells[nx][ny].revealed && !b.cells[nx][ny].flagged && !b.cells[nx][ny].question {
				b.reveal(nx, ny)
			}
		}
	}
}

func (b *Board) revealAllMines() {
	for x := 0; x < b.rows; x++ {
		for y := 0; y < b.cols; y++ {
			if b.cells[x][y].mine {
				b.cells[x][y].revealed = true
			}
		}
	}
}

func (b *Board) flagAllMines() {
	for x := 0; x < b.rows; x++ {
		for y := 0; y < b.cols; y++ {
			if b.cells[x][y].mine {
				if !b.cells[x][y].flagged {
					b.cells[x][y].flagged = true
					b.flagCount++
				}
				if b.cells[x][y].question {
					b.cells[x][y].question = false
					b.questionCount--
				}
			}
		}
	}
}

func (b *Board) flag(x, y int) {
	if !b.inBounds(x, y) || b.gameOver || b.won || b.cells[x][y].revealed {
		return
	}

	cell := &b.cells[x][y]

	if !cell.flagged && !cell.question {
		cell.flagged = true
		b.flagCount++
	} else if cell.flagged {
		cell.flagged = false
		b.flagCount--
		cell.question = true
		b.questionCount++
	} else if cell.question {
		cell.question = false
		b.questionCount--
	}
}

func (b *Board) checkWin() bool {
	totalCells := b.rows * b.cols
	return b.revealedCount == totalCells-b.mines
}

// game structure
type Game struct {
	state int
	board *Board

	tileSize int
	offsetX  int
	offsetY  int

	menuRows  int
	menuCols  int
	menuMines int

	hintActive  bool
	hintEndTime time.Time
}

func isClicked(x, y, w, h int) bool {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		mx, my := ebiten.CursorPosition()
		return mx >= x && mx <= x+w && my >= y && my <= y+h
	}
	return false
}

func (g *Game) calculateLayout() {
	availW := float64(gameWidth)
	availH := float64(gameHeight - headerHeight)

	sizeX := (availW / float64(g.menuCols)) - tileSpacing
	sizeY := (availH / float64(g.menuRows)) - tileSpacing

	optimalSize := math.Min(sizeX, sizeY)
	g.tileSize = int(optimalSize)
	if g.tileSize < 1 {
		g.tileSize = 1
	}

	boardPixelW := g.menuCols*(g.tileSize+tileSpacing) - tileSpacing
	boardPixelH := g.menuRows*(g.tileSize+tileSpacing) - tileSpacing

	g.offsetX = (gameWidth - boardPixelW) / 2
	g.offsetY = headerHeight + (int(availH)-boardPixelH)/2
}

func (g *Game) Update() error {
	// menu
	if g.state == StateMenu {
		centerX := gameWidth / 2
		startY := 250

		if isClicked(centerX+20, startY, 30, 30) && g.menuRows > 5 {
			g.menuRows--
		}
		if isClicked(centerX+60, startY, 30, 30) && g.menuRows < 200 {
			g.menuRows++
		}

		if isClicked(centerX+20, startY+50, 30, 30) && g.menuCols > 5 {
			g.menuCols--
		}
		if isClicked(centerX+60, startY+50, 30, 30) && g.menuCols < 200 {
			g.menuCols++
		}

		maxMines := (g.menuRows * g.menuCols) / 2
		if g.menuMines > maxMines {
			g.menuMines = maxMines
		}

		if isClicked(centerX+20, startY+100, 30, 30) && g.menuMines > 1 {
			g.menuMines--
		}
		if isClicked(centerX+60, startY+100, 30, 30) && g.menuMines < maxMines {
			g.menuMines++
		}

		if isClicked(centerX-100, startY+180, 200, 50) {
			g.board = NewBoard(g.menuRows, g.menuCols, g.menuMines)
			g.calculateLayout()
			g.state = StatePlaying
			g.hintActive = false
		}

		if isClicked(centerX-100, startY+240, 200, 50) {
			g.state = StateRules
		}

		if isClicked(centerX-100, startY+300, 200, 50) {
			return ebiten.Termination
		}

		return nil
	}

	// rules
	if g.state == StateRules {
		centerX := gameWidth / 2
		if isClicked(centerX-100, gameHeight-100, 200, 50) || inpututil.IsKeyJustPressed(ebiten.KeyM) || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			g.state = StateMenu
		}
		return nil
	}

	// game window
	if g.state == StatePlaying {
		if g.hintActive && time.Now().After(g.hintEndTime) {
			g.hintActive = false
		}

		if isClicked(gameWidth-110, 10, 100, 40) || inpututil.IsKeyJustPressed(ebiten.KeyM) {
			g.state = StateMenu
			return nil
		}
		if isClicked(gameWidth-240, 10, 120, 40) || inpututil.IsKeyJustPressed(ebiten.KeyR) {
			g.board = NewBoard(g.board.rows, g.board.cols, g.board.mines)
			g.hintActive = false
			return nil
		}
		if (isClicked(gameWidth-350, 10, 100, 40) || inpututil.IsKeyJustPressed(ebiten.KeyH)) && !g.board.gameOver && !g.board.won {
			g.hintActive = true
			g.hintEndTime = time.Now().Add(2 * time.Second)
		}

		if g.board.gameOver {
			return nil
		}

		mx, my := ebiten.CursorPosition()
		if my < headerHeight {
			return nil
		}

		localX := mx - g.offsetX
		localY := my - g.offsetY

		if localX < 0 || localY < 0 {
			return nil
		}

		col := localX / (g.tileSize + tileSpacing)
		row := localY / (g.tileSize + tileSpacing)

		if col >= g.board.cols || row >= g.board.rows {
			return nil
		}

		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			g.board.reveal(row, col)
		}
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
			g.board.flag(row, col)
		}
	}
	return nil
}

func drawButton(screen *ebiten.Image, x, y, w, h int, label string, col color.Color) {
	vector.DrawFilledRect(screen, float32(x), float32(y), float32(w), float32(h), col, false)

	bounds := text.BoundString(gameFont, label)
	textW := bounds.Max.X - bounds.Min.X
	textH := bounds.Max.Y - bounds.Min.Y

	textX := x + (w-textW)/2
	textY := y + (h+textH)/2

	text.Draw(screen, label, gameFont, textX, textY, color.White)
}

func (g *Game) Draw(screen *ebiten.Image) {
	// menu
	if g.state == StateMenu {
		screen.Fill(color.RGBA{20, 20, 25, 255})

		centerX := gameWidth / 2
		startY := 250

		title := "--- MINESWEEPER ---"
		bounds := text.BoundString(gameFont, title)
		textW := bounds.Max.X - bounds.Min.X
		textH := bounds.Max.Y - bounds.Min.Y

		rectW := float32(textW + 60)
		rectH := float32(textH + 30)
		rectX := float32(centerX) - rectW/2
		rectY := float32(startY-100) - rectH/2

		vector.DrawFilledRect(screen, rectX, rectY, rectW, rectH, color.RGBA{50, 50, 80, 255}, false)
		text.Draw(screen, title, gameFont, centerX-textW/2, int(rectY+rectH/2+float32(textH)/3), color.White)

		labelRows := fmt.Sprintf("Rows: %d", g.menuRows)
		text.Draw(screen, labelRows, gameFont, centerX-130, startY+25, color.White)
		drawButton(screen, centerX+20, startY, 30, 30, "_", color.RGBA{150, 50, 50, 255})
		drawButton(screen, centerX+60, startY, 30, 30, "+", color.RGBA{50, 150, 50, 255})

		labelCols := fmt.Sprintf("Columns: %d", g.menuCols)
		text.Draw(screen, labelCols, gameFont, centerX-130, startY+75, color.White)
		drawButton(screen, centerX+20, startY+50, 30, 30, "_", color.RGBA{150, 50, 50, 255})
		drawButton(screen, centerX+60, startY+50, 30, 30, "+", color.RGBA{50, 150, 50, 255})

		labelMines := fmt.Sprintf("Mines: %d", g.menuMines)
		text.Draw(screen, labelMines, gameFont, centerX-130, startY+125, color.White)
		drawButton(screen, centerX+20, startY+100, 30, 30, "_", color.RGBA{150, 50, 50, 255})
		drawButton(screen, centerX+60, startY+100, 30, 30, "+", color.RGBA{50, 150, 50, 255})

		limitText := fmt.Sprintf("(Max: %d)", (g.menuRows*g.menuCols)/2)
		text.Draw(screen, limitText, smallFont, centerX+100, startY+120, color.White)

		drawButton(screen, centerX-100, startY+180, 200, 50, "START GAME", color.RGBA{50, 100, 200, 255})
		drawButton(screen, centerX-100, startY+240, 200, 50, "RULES", color.RGBA{100, 100, 150, 255})
		drawButton(screen, centerX-100, startY+300, 200, 50, "EXIT", color.RGBA{150, 50, 50, 255})
		return
	}

	// rules
	if g.state == StateRules {
		screen.Fill(color.RGBA{20, 20, 25, 255})
		centerX := gameWidth / 2

		title := "GAME RULES"
		tb := text.BoundString(gameFont, title)
		text.Draw(screen, title, gameFont, centerX-(tb.Max.X-tb.Min.X)/2, 50, color.White)

		lines := strings.Split(rulesText, "\n")
		startY := 100
		for i, line := range lines {
			lineBounds := text.BoundString(gameFont, line)
			lineW := lineBounds.Max.X - lineBounds.Min.X
			text.Draw(screen, line, gameFont, centerX-(lineW/2), startY+(i*25), color.White)
		}

		drawButton(screen, centerX-100, gameHeight-100, 200, 50, "MENU", color.RGBA{200, 70, 70, 255})
		return
	}

	// board
	screen.Fill(color.RGBA{40, 44, 52, 255})
	statsText := fmt.Sprintf("Bombs: %d    Flags: %d   Questions: %d   Total: %d",
		g.board.mines, g.board.flagCount, g.board.questionCount, g.board.flagCount+g.board.questionCount)
	text.Draw(screen, statsText, gameFont, 20, 35, color.White)
	drawButton(screen, gameWidth-360, 10, 100, 40, "HINT (H)", color.RGBA{150, 100, 200, 255})
	drawButton(screen, gameWidth-250, 10, 130, 40, "RESTART (R)", color.RGBA{70, 130, 180, 255})
	drawButton(screen, gameWidth-110, 10, 100, 40, "MENU (M)", color.RGBA{200, 70, 70, 255})

	ts := float32(g.tileSize)
	tsp := float32(tileSpacing)

	for r := 0; r < g.board.rows; r++ {
		for c := 0; c < g.board.cols; c++ {
			cell := g.board.cells[r][c]
			x := float32(g.offsetX) + float32(c)*(ts+tsp)
			y := float32(g.offsetY) + float32(r)*(ts+tsp)

			var rectColor color.Color
			isHintMine := false

			if g.hintActive && cell.mine && !cell.revealed {
				isHintMine = true
			}

			if cell.revealed {
				if cell.mine {
					rectColor = color.RGBA{180, 0, 0, 255}
				} else {
					rectColor = color.RGBA{200, 200, 200, 255}
				}
			} else {
				if isHintMine {
					rectColor = color.RGBA{150, 50, 150, 255}
				} else if cell.flagged {
					rectColor = color.RGBA{50, 180, 50, 255}
				} else if cell.question {
					rectColor = color.RGBA{220, 220, 0, 255}
				} else {
					rectColor = color.RGBA{100, 100, 100, 255}
				}
			}

			vector.DrawFilledRect(screen, x, y, ts, ts, rectColor, false)

			if g.tileSize > 10 {
				textX := int(x) + g.tileSize/2 - 4
				textY := int(y) + g.tileSize/2 + 4
				centerX := float32(x) + ts/2
				centerY := float32(y) + ts/2

				if cell.revealed && !cell.mine && cell.touching > 0 {
					text.Draw(screen, strconv.Itoa(cell.touching), smallFont, textX, textY, color.Black)
				}

				if (cell.revealed && cell.mine) || (isHintMine) { // display bombs
					if mineImage != nil {
						op := &ebiten.DrawImageOptions{}
						scaleX := float64(ts) / float64(mineImage.Bounds().Dx())
						scaleY := float64(ts) / float64(mineImage.Bounds().Dy())
						op.GeoM.Scale(scaleX, scaleY)
						op.GeoM.Translate(float64(x), float64(y))
						screen.DrawImage(mineImage, op)
					} else { // image not found
						radius := ts / 3.5
						vector.DrawFilledCircle(screen, centerX, centerY, radius, color.Black, true)
					}
				}

				if !cell.revealed && !isHintMine {
					if cell.flagged {
						poleW := ts / 8
						poleH := ts * 0.6
						poleX := centerX - poleW
						poleY := centerY - poleH/2 + (ts * 0.1)
						vector.DrawFilledRect(screen, poleX, poleY, poleW, poleH, color.Black, false)
						flagW := ts * 0.4
						flagH := ts * 0.3
						vector.DrawFilledRect(screen, poleX+poleW, poleY, flagW, flagH, color.RGBA{200, 50, 50, 255}, false)
					} else if cell.question {
						text.Draw(screen, "?", smallFont, textX, textY, color.Black)
					}
				}
			}
		}
	}

	// game over
	if g.board.gameOver || g.board.won {
		var endMsg string
		var endColor color.Color

		if g.board.won {
			endMsg = "YOU WIN!"
			endColor = color.RGBA{50, 255, 50, 255}
		} else {
			endMsg = "GAME OVER!"
			endColor = color.RGBA{255, 50, 50, 255}
		}

		vector.DrawFilledRect(screen, 0, float32(gameHeight/2)-60, float32(gameWidth), 120, color.RGBA{0, 0, 0, 180}, false)

		bounds := text.BoundString(hugeFont, endMsg)
		textW := bounds.Max.X - bounds.Min.X
		textH := bounds.Max.Y - bounds.Min.Y
		textX := gameWidth/2 - textW/2
		textY := gameHeight/2 + textH/3

		text.Draw(screen, endMsg, hugeFont, textX, textY, endColor)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	gameWidth = outsideWidth
	gameHeight = outsideHeight
	return outsideWidth, outsideHeight
}

func main() {
	game := &Game{
		state:     StateMenu,
		menuRows:  10,
		menuCols:  10,
		menuMines: 14,
		tileSize:  24,
	}

	ebiten.SetFullscreen(true)
	ebiten.SetWindowTitle("Minesweeper")

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}