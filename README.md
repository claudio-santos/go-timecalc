# Time Calculator

A simple command-line time calculator written in Go. Add or subtract hours, minutes, and seconds interactively.

## Features

- ➕ Add time (hours, minutes, seconds)
- ➖ Subtract time (with clamping to zero)
- 📊 Display running total in HH MM SS format
- 🎯 Simple interactive interface

### Commands

- `+ H M S` - Add hours, minutes, and seconds to the total
- `- H M S` - Subtract hours, minutes, and seconds from the total
- `q` or `quit` - Exit the program

### Example

```
Time Calculator (+ H M S / - H M S / q)

Total:   0  0  0 | Enter: + 1 30 45
Total:   1 30 45 | Enter: + 0 15 20
Total:   1 46  5 | Enter: - 0 30 0
Total:   1 16  5 | Enter: q
Goodbye!
```

## How It Works

- **`formatTime(s int64)`** - Converts seconds to HH MM SS format, clamping negative values to zero
- **`parseHMS(parts []string)`** - Parses H, M, S strings and returns total seconds
- **`main()`** - Interactive loop that reads user commands and updates the running total

---

*Confession: My time calculator exists because I forgot spreadsheets do math *and* time.* 💀