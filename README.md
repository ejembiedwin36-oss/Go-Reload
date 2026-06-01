#  Go Reloaded

A modular **text processing engine in Go** that reads input from a file, applies transformation rules embedded in the text, and writes a clean, formatted output.

---

##  Features

###  Number Conversion

* `(hex)` → Converts hexadecimal to decimal
* `(bin)` → Converts binary to decimal

**Examples:**

```
"1E (hex)"  →  "30"
"101 (bin)" →  "5"
```

---

###  Case Transformation

* `(up)` → Uppercase previous word
* `(low)` → Lowercase previous word
* `(cap)` → Capitalize previous word
* `(up, N)` → Uppercase last **N words**
* `(low, N)` → Lowercase last **N words**
* `(cap, N)` → Capitalize last **N words**

**Examples:**

```
"hello (up)"           → "HELLO"
"this is nice (up,2)"  → "this IS NICE"
```

---

###  Article Correction

Automatically fixes **a/an** based on pronunciation:

```
"a apple" → "an apple"
"a car"   → "a car"
```

**Handles:**

* Uppercase (`A → An`)
* Words with punctuation (`"apple"`, `'apple'`)
* Edge cases using character analysis

---

### ✒️ Punctuation Formatting

Fixes spacing issues:

```
"Hello , world !" → "Hello, world!"
```

* Removes space before punctuation
* Ensures proper spacing after punctuation

---

###  Quote Formatting

```
"' hello world '" → "'hello world'"
```

---

##  Project Structure

```
goreloaded/
│── main.go          # Handles file input/output
│── base.go          # Number conversions (hex, bin)
│── case.go          # Case transformations
│── article.go       # Article correction logic
│── punctuation.go   # Punctuation formatting
│── quote.go         # Quote formatting
│── sample.txt       # Input file
│── result.txt       # Output file
```

---

##  Program Flow

```
Read input file
      ↓
Split into words
      ↓
Apply transformations
      ↓
Fix articles (a/an)
      ↓
Fix punctuation
      ↓
Fix quotes
      ↓
Write output file
```

---

##  Usage

```bash
go run . sample.txt result.txt
```

---

## Example

### Input (`sample.txt`)

```
1E (hex) is cool , hello (up)
a apple is here
```

### Output (`result.txt`)

```
30 is cool, HELLO
an apple is here
```

---

##  Implementation Highlights

* Uses **slice manipulation** for dynamic word processing
* Applies transformations using **index-based iteration**
* Safely handles edge cases:

  * Avoids index out-of-range errors
  * Handles punctuation before analysis
  * Preserves original casing where needed
* Modular design: each feature is separated into its own file

---

##  Limitations

* Assumes valid command syntax
* Does not support nested commands
* Complex punctuation cases may require further refinement

---

##  Future Improvements

* Add support for chained/nested transformations
* Improve punctuation parsing engine
* Add unit tests
* Optimize performance for large files

---

##  Author
- EJEMBI EDWIN

Built as part of a Go learning journey focused on:

* String manipulation
* File handling
* Clean code structure
* Problem-solving


