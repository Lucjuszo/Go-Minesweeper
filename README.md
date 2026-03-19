# Go Minesweeper 💣

A classic Minesweeper game written in Go using the [Ebitengine](https://ebitengine.org/) library for 2D graphics.

## 🌟 Features
* **Main Menu:** Interactive menu allowing you to customize the board size (number of rows and columns) and the number of mines.
* **Classic Mechanics:** Revealing tiles, marking potential mines with flags and question marks.
* **Hint System:** Ability to temporarily highlight a hidden mine using an on-screen button or the `H` key.
* **Rules Screen:** Built-in instructions for new players.
* **Scalable Interface:** The board automatically adjusts the tile size to fit the window dimensions.

## 💻 Requirements
* [Go](https://golang.org/) (version 1.16 or newer)
* Ebitengine library dependencies (check the [official documentation](https://ebitengine.org/en/documents/install.html) for your operating system).

## 🚀 Getting Started

Below are all the commands needed to download, configure, and run the game. Copy and paste them into your terminal:

```bash
# 1. Clone the repository
git clone [https://github.com/your-username/go-minesweeper.git](https://github.com/your-username/go-minesweeper.git)

# 2. Navigate to the project directory
cd go-minesweeper

# 3. Initialize the Go module (if go.mod doesn't exist yet)
go mod init go-minesweeper

# 4. Download required dependencies (including Ebitengine)
go mod tidy

# 5. Run the game
go run main.go
