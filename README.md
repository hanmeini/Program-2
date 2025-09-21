# Smart Character Counter

A powerful CLI tool written in Go that intelligently analyzes character frequency in text files. This tool provides detailed statistics for individual files and comprehensive global analysis across multiple files or entire directories.

## 🚀 Features

### Intelligent Input Processing
- **Multi-format Support**: Process single files, multiple files, or entire directories
- **Smart File Detection**: Automatically detects and processes only `.txt` files
- **Recursive Directory Scanning**: Deep scans folders to find all `.txt` files
- **Case-Sensitive Analysis**: Distinguishes between uppercase and lowercase characters
- **Unicode Support**: Handles international characters and special symbols

### Advanced Statistics
- **Individual File Analysis**: Detailed character frequency for each file
- **Global Statistics**: Combined analysis across all processed files
- **Complete Character Listing**: Shows all characters with their frequencies
- **Alphabetical Sorting**: Characters sorted by numbers, uppercase letters, then lowercase letters
- **Simple Format**: Clean "Character: Count" format for easy reading
- **Comprehensive Reporting**: Total character counts, unique character counts, and complete frequency lists

### Error Handling & Robustness
- **Graceful Error Handling**: Continues processing even if some files fail
- **File Validation**: Skips non-text files with appropriate warnings
- **Path Validation**: Handles missing files and directories gracefully
- **Memory Efficient**: Processes files individually to minimize memory usage

## 📁 Project Structure

```
count-txt/
├── main.go              # Main CLI application
├── logic.go             # Core character counting logic
├── logic_test.go        # Unit tests for counting functions
├── go.mod               # Go module dependencies
├── input/               # Sample input files directory
│   ├── kalimat_pendek.txt
│   ├── kode_contoh.txt
│   └── lorem.txt
└── README.md            # This documentation
```

### File Descriptions
- **`main.go`**: Contains the CLI interface, file processing logic, and output formatting
- **`logic.go`**: Implements the core `CountCharacters()` function for character frequency analysis
- **`logic_test.go`**: Comprehensive unit tests covering various input scenarios
- **`input/`**: Directory containing sample text files for testing

## 💻 Usage

### Prerequisites
- Go 1.19 or higher installed on your system
- Access to the command line/terminal

### Basic Usage

#### Scenario 1: Process Single File
```bash
go run main.go input/kalimat_pendek.txt
```

#### Scenario 2: Process Multiple Files
```bash
go run main.go input/kalimat_pendek.txt input/lorem.txt input/kode_contoh.txt
```

#### Scenario 3: Process Entire Directory
```bash
go run main.go input/
```

#### Scenario 4: Mixed Input (Files and Directories)
```bash
go run main.go input/ input/kalimat_pendek.txt
```

### Command Line Arguments
- **File Path**: Process a specific `.txt` file
- **Directory Path**: Process all `.txt` files in the directory (recursive)
- **Multiple Arguments**: Combine files and directories as needed

## 📊 Example Output

### Individual File Analysis
```
🔍 Memproses argumen 1: input/kalimat_pendek.txt
==================================================

📄 File: input/kalimat_pendek.txt
📊 Total karakter: 25
🔢 Jumlah karakter unik: 12

📈 Frekuensi karakter:
0: 1
1: 2
A: 1
B: 1
SPACE: 4
a: 3
d: 2
e: 2
i: 2
l: 2
m: 2
n: 3
```

### Global Statistics
```
🌍 STATISTIK GLOBAL - SEMUA FILE
============================================================
📁 Total file diproses: 3
📊 Total karakter: 1,247
🔢 Total karakter unik: 45

📈 Frekuensi karakter:
0: 15
1: 23
2: 18
A: 45
B: 12
C: 8
SPACE: 156
a: 76
b: 34
c: 28
d: 42
e: 89
f: 15
g: 12
h: 25
i: 58
j: 3
k: 8
l: 48
m: 22
n: 64
o: 65
p: 18
q: 2
r: 52
s: 55
t: 78
u: 25
v: 8
w: 12
x: 3
y: 15
z: 2
```

## 🔨 Building the Program

### Development Build
```bash
# Run directly with go run
go run main.go input/

# Run with verbose output
go run main.go -v input/
```

### Production Build
```bash
# Build executable for current platform
go build -o smart-counter main.go

# Build for Windows
GOOS=windows GOARCH=amd64 go build -o smart-counter.exe main.go

# Build for Linux
GOOS=linux GOARCH=amd64 go build -o smart-counter main.go

# Build for macOS
GOOS=darwin GOARCH=amd64 go build -o smart-counter main.go
```

### Running Tests
```bash
# Run all tests
go test

# Run tests with verbose output
go test -v

# Run tests with coverage
go test -cover
```

### Installation
```bash
# Install globally (requires Go 1.19+)
go install github.com/yourusername/smart-character-counter@latest

# Or clone and build locally
git clone https://github.com/yourusername/smart-character-counter.git
cd smart-character-counter
go build -o smart-counter main.go
```

## 🧪 Testing

The project includes comprehensive unit tests covering:
- Simple string processing
- Mixed case and special characters
- Empty string handling
- Case-sensitive behavior
- Unicode character support
- Repeated character scenarios

Run tests with:
```bash
go test -v
```

## 📝 License

This project is open source and available under the [MIT License](LICENSE).

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request. For major changes, please open an issue first to discuss what you would like to change.

## 📞 Support

If you encounter any issues or have questions, please open an issue on the GitHub repository.

---

**Smart Character Counter** - Making text analysis simple and powerful! 🚀
