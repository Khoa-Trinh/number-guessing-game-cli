package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Difficulty struct {
	Name    string
	Chances int
}

var difficulties = map[string]Difficulty{
	"1": {Name: "Easy", Chances: 10},
	"2": {Name: "Medium", Chances: 5},
	"3": {Name: "Hard", Chances: 3},
}

type HighScore struct {
	Scores map[string]int `json:"scores"`
}

func highScoresPath() (string, error) {
	h, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	d := filepath.Join(h, ".number-guess")
	if err := os.MkdirAll(d, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(d, "high-scores.json"), nil
}

func loadHighScores() *HighScore {
	p, err := highScoresPath()
	if err != nil {
		return &HighScore{Scores: make(map[string]int)}
	}
	f, err := os.Open(p)
	if err != nil {
		return &HighScore{Scores: make(map[string]int)}
	}
	defer func(f *os.File) {
		err := f.Close()
		if err != nil {
			_, err := fmt.Fprintf(os.Stderr, "Error closing file %s: %v\n", p, err)
			if err != nil {
				return
			}
		}
	}(f)
	var hs HighScore
	if err := json.NewDecoder(f).Decode(&hs); err != nil {
		return &HighScore{Scores: make(map[string]int)}
	}
	if hs.Scores == nil {
		hs.Scores = make(map[string]int)
	}
	return &hs
}

func (hs *HighScore) save() {
	p, err := highScoresPath()
	if err != nil {
		return
	}
	tmp := p + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return
	}
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	_ = enc.Encode(hs)
	_ = f.Close()
	_ = os.Rename(tmp, p)
}

func selectDifficulty(reader *bufio.Reader) Difficulty {
	for {
		fmt.Println("Please select the difficulty level:")
		fmt.Println("1. Easy (10 chances)")
		fmt.Println("2. Medium (5 chances)")
		fmt.Println("3. Hard (3 chances)")
		fmt.Print("\nEnter your choice: ")
		ch, _ := reader.ReadString('\n')
		ch = strings.TrimSpace(ch)
		if d, ok := difficulties[ch]; ok {
			fmt.Printf("\nYou have %d chances to guess the correct number.\n", d.Chances)
			return d
		}
		fmt.Println("Invalid choice. Please enter 1, 2, or 3.")
	}
}

func hint(secret int, attempts int) string {
	switch attempts % 3 {
	case 0:
		low := secret - 10
		high := secret + 10
		if low < 1 {
			low = 1
		}
		if high > 100 {
			high = 100
		}
		return fmt.Sprintf("Hint: It's between %d and %d.", low, high)
	case 1:
		if secret%2 == 0 {
			return "Hint: It's an even number."
		}
		return "Hint: It's an odd number."
	default:
		for _, d := range []int{3, 5, 7, 9} {
			if secret%d == 0 {
				return fmt.Sprintf("Hint: It's divisible by %d.", d)
			}
		}
		if secret%4 == 0 {
			return "Hint: It's divisible by 4."
		}
		return "Hint: It has no small divisors (3,5,7,9)."
	}
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Welcome to the Number Guessing Game!")
	fmt.Println("I'm thinking of a number between 1 and 100.")
	fmt.Println()

	hs := loadHighScores()

	for {
		diff := selectDifficulty(reader)
		fmt.Printf("\nGreat! You have selected the %s difficulty level.\n", diff.Name)
		fmt.Println("Type a number to guess, or type 'hint' to get a clue (costs 1 chance).")
		fmt.Println("Type 'quit' to exit the current round.")
		fmt.Println("Let's start the game!")
		fmt.Println()

		secret := rand.IntN(100) + 1 // 1..100
		attempts := 0
		remaining := diff.Chances
		start := time.Now()

		for remaining > 0 {
			fmt.Printf("Chances left: %d\n", remaining)
			fmt.Print("Enter your guess: ")
			line, _ := reader.ReadString('\n')
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			low := strings.ToLower(line)
			if low == "quit" {
				fmt.Println("You quit the round. The number was:", secret)
				break
			}
			if low == "hint" {
				if remaining <= 1 {
					fmt.Println("No chances to spend on a hint. Try guessing!")
					continue
				}
				remaining--
				fmt.Println(hint(secret, attempts))
				continue
			}

			var guess int
			_, err := fmt.Sscanf(line, "%d", &guess)
			if err != nil || guess < 1 || guess > 100 {
				fmt.Println("Please enter a whole number between 1 and 100, or type 'hint'.")
				continue
			}
			attempts++
			if guess == secret {
				elapsed := time.Since(start)
				fmt.Printf("Congratulations! You guessed the correct number in %d attempt(s).\n", attempts)
				fmt.Printf("Time taken: %s\n", elapsed.Truncate(time.Millisecond))
				if best, ok := hs.Scores[diff.Name]; !ok || attempts < best {
					hs.Scores[diff.Name] = attempts
					hs.save()
					fmt.Printf("🎉 New %s high score: %d attempt(s)!\n", diff.Name, attempts)
				} else {
					fmt.Printf("Best %s score: %d attempt(s).\n", diff.Name, best)
				}
				break
			} else if guess < secret {
				fmt.Printf("Incorrect! The number is greater than %d.\n\n", guess)
			} else {
				fmt.Printf("Incorrect! The number is less than %d.\n\n", guess)
			}
			remaining--
		}

		if remaining == 0 {
			fmt.Printf("Out of chances! The number was %d.\n", secret)
		}

		fmt.Print("\nPlay again? (y/n): ")
		ans, _ := reader.ReadString('\n')
		ans = strings.TrimSpace(strings.ToLower(ans))
		if ans != "y" && ans != "yes" {
			fmt.Println("Thanks for playing! Goodbye.")
			return
		}
		fmt.Println()
	}
}
