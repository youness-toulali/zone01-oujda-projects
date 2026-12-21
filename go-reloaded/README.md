# Go-Reloaded:

A fast, platform-independent text processing tool written in **Go** that automates formatting, handles number base conversions, and corrects common grammatical and punctuation errors from raw text files.

## Features

- **Number Base Conversion:** Converts hexadecimal `(hex)` and binary `(bin)` numbers into their corresponding decimal versions instantly.
- **Case Modifications:** Transforms specific words into `(up)`, `(low)`, or `(cap)` versions, supporting bulk modifications via lookback integers like `(up, 2)`.
- **Punctuation Correction:** Fixes spacing around punctuation marks (`.`, `,`, `!`, `?`, `:`, `;`) and neatly groups string intervals like ellipses (`...`).
- **Quote Formatting:** Symmetrically strips unnecessary whitespace within pairs of single quotes (`' word '` ➜ `'word'`).
- **Grammar Correction:** Automatically switches indefinite articles (`a` ➜ `an`) when the subsequent word initiates with a vowel or the letter `h`.

## Usage

The application accepts two command-line arguments: the input raw text file and the path where the parsed text output should be written.

```bash
go run . inputFileName.txt outputFileName.txt
```

### Example Input (`inputFileName.txt`)
```text
1E (hex) files were added
It has been 10 (bin) years
Ready, set, go (up) !
This is so exciting (up, 2)
I am exactly how they describe me: ' awesome '
There it was. A amazing rock!
```

### Example Output (`outputFileName.txt`)
```text
30 files were added
It has been 2 years
Ready, set, GO!
This is SO EXCITING
I am exactly how they describe me: 'awesome'
There it was. An amazing rock!
```