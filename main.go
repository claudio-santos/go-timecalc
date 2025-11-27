package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func formatTime(s int64) string {
	if s < 0 {
		s = 0
	}
	h, s := s/3600, s%3600
	m, s := s/60, s%60
	return fmt.Sprintf("%2d %2d %2d", h, m, s)
}

func parseHMS(parts []string) (int64, error) {
	if len(parts) < 3 {
		return 0, fmt.Errorf("need H M S")
	}
	h, _ := strconv.Atoi(parts[0])
	m, _ := strconv.Atoi(parts[1])
	s, _ := strconv.Atoi(parts[2])
	return int64(h*3600 + m*60 + s), nil
}

func main() {
	var total int64
	s := bufio.NewScanner(os.Stdin)

	fmt.Println("Time Calculator (+ H M S / - H M S / q)")
	fmt.Println()

	for {
		fmt.Printf("Total: %s | Enter: ", formatTime(total))
		if !s.Scan() {
			break
		}

		f := strings.Fields(strings.TrimSpace(s.Text()))
		if len(f) == 0 {
			continue
		}
		if f[0] == "q" || f[0] == "quit" {
			break
		}

		if f[0] != "+" && f[0] != "-" || len(f) < 4 {
			fmt.Println("⚠️  Use: + H M S  or  - H M S")
			continue
		}

		d, err := parseHMS(f[1:])
		if err != nil {
			fmt.Printf("⚠️  Invalid: %v\n", err)
			continue
		}

		if f[0] == "+" {
			total += d
		} else {
			total -= d
			if total < 0 {
				fmt.Println("⚠️  Clamped to 00 00 00")
				total = 0
			}
		}
	}
	fmt.Println("Goodbye!")
}
