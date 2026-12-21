# ASCII Art Color

A Go CLI (Command Line Interface) application that generates ASCII art text from banners and applies custom terminal colors using ANSI true-color configurations.

## Features

- **Dynamic Coloring:** Supports customized coloring of specific letters or matching sub-strings.
- **RGB Engine:** Parses exact standard 24-bit TrueColor arguments seamlessly from the command line.
- **Standard Library Only:** Built with pure Go code using zero external external dependencies.

## Usage

Run the program by passing a `--color=` flag, your target text string, and the letter/sub-string you want to colorize.

### Supported Color Formats:
* **Color Name:** Explicit keyword matching (e.g., `--color=red`)
* **RGB:** 24-bit TrueColor channel mix (e.g., `--color=rgb(200, 255, 0)`)
* **Hex String:** 6-character hexadecimal color hash (e.g., `--color=#eecc00`)

### Examples

**Using an RGB string (Wrap in single/double quotes to bypass Shell/Zsh parentheses parsing):**
```bash
go run . "--color=rgb(222, 22, 2)" "this" "color this"
```

**Using a Hex color profile:**
```bash
go run . "--color=#eecc00" "this" "color this"
```

**Using Color Name:**
```bash
go run . "--color=red" "this" "color this"
```

## Testing

To run the test suite with custom inputs, pass your target substring and main string after the `-args` flag:

```bash
go test -args "this" "color this"
```

> **Note:** Both arguments (substring and main string) are required for the test suite to execute.