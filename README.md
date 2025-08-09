# 🎯 Number Guessing Game (Go CLI)

A simple CLI-based **Number Guessing Game** built in Go. The computer picks a random number between 1 and 100, and you have to guess it within a limited number of chances based on the difficulty you choose.

Inspired by [roadmap.sh](https://roadmap.sh/projects/number-guessing-game)

## ✨ Features
- Three difficulty levels:
    - **Easy** → 10 chances
    - **Medium** → 5 chances
    - **Hard** → 3 chances
- Hint system (costs 1 chance)
- Tracks **high scores** (fewest attempts) for each difficulty
- Timer showing how long you take to guess the number
- Option to play multiple rounds

## 📦 Installation
1. Clone the repository:
```bash
git clone https://github.com/yourusername/number-guessing-game-go.git
cd number-guessing-game-go
```
2. Build the executable:
```bash
go build -o guess number-guessing-game.go
```

## ▶️ How to Play
Run the game:
```bash
./guess
```
Select a difficulty level by typing **1**, **2**, or **3**. Then start guessing numbers!

**Special commands:**
- `hint` → get a clue (costs 1 chance)
- `quit` → end the current round

Example:
```
Welcome to the Number Guessing Game!
I'm thinking of a number between 1 and 100.

Please select the difficulty level:
1. Easy (10 chances)
2. Medium (5 chances)
3. Hard (3 chances)
Enter your choice: 2

Great! You have selected the Medium difficulty level.
Let's start the game!
```

## 🧪 Running Tests
Run unit tests with:
```bash
go test -v
```
Tests include:
- Difficulty selection logic
- Hint system outputs
- High score persistence

## 📂 Data Storage
High scores are stored in:
```
~/.number-guess/highscores.json
```

## 📜 License
MIT License - see [LICENSE](LICENSE) for details.
