package main

import (
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

//go:embed templates/main.go.tmpl
var generatedMain []byte

//go:embed templates/go.mod.tmpl
var generatedGoMod []byte

func main() {
	defaultOut := "merged"
	if runtime.GOOS == "windows" {
		defaultOut = "merged.exe"
	}

	printUsage := func() {
		fmt.Fprintf(os.Stderr, "Usage: %s <first_file> <second_file> [-o output]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  -o string\n    \toutput compiled binary path (default %q)\n", defaultOut)
	}

	firstPath, secondPath, outPath, err := parseArgs(os.Args[1:], defaultOut)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printUsage()
			return
		}
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		printUsage()
		os.Exit(1)
	}

	if err := buildMergedBinary(firstPath, secondPath, outPath); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Compiled merged binary: %s\n", outPath)
}

// parseArgs parses positional file arguments and -o regardless of argument order.
func parseArgs(args []string, defaultOut string) (firstPath, secondPath, outPath string, err error) {
	outPath = defaultOut
	var positional []string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}
		if arg == "-h" || arg == "--help" || arg == "-help" {
			return "", "", "", flag.ErrHelp
		}
		if arg == "-o" || arg == "--o" {
			if i+1 >= len(args) {
				return "", "", "", fmt.Errorf("flag needs an argument: %s", arg)
			}
			outPath = args[i+1]
			i++
			continue
		}
		if val, ok := strings.CutPrefix(arg, "-o="); ok {
			outPath = val
			continue
		}
		if val, ok := strings.CutPrefix(arg, "--o="); ok {
			outPath = val
			continue
		}
		if strings.HasPrefix(arg, "-") && len(arg) > 1 {
			return "", "", "", fmt.Errorf("unknown flag: %s", arg)
		}
		positional = append(positional, arg)
	}

	if len(positional) != 2 {
		return "", "", "", fmt.Errorf("expected 2 file paths, got %d", len(positional))
	}
	return positional[0], positional[1], outPath, nil
}

// buildMergedBinary embeds firstPath then secondPath into a generated Go program
// using the embed package and compiles it into outPath.
func buildMergedBinary(firstPath, secondPath, outPath string) error {
	if err := validateFile(firstPath); err != nil {
		return fmt.Errorf("first file: %w", err)
	}
	if err := validateFile(secondPath); err != nil {
		return fmt.Errorf("second file: %w", err)
	}

	absOut, err := filepath.Abs(outPath)
	if err != nil {
		return fmt.Errorf("resolve output path: %w", err)
	}

	tmpDir, err := os.MkdirTemp("", "merge-embed-*")
	if err != nil {
		return fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	if err := copyFile(firstPath, filepath.Join(tmpDir, "first.bin")); err != nil {
		return fmt.Errorf("copy first file: %w", err)
	}
	if err := copyFile(secondPath, filepath.Join(tmpDir, "second.bin")); err != nil {
		return fmt.Errorf("copy second file: %w", err)
	}

	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), generatedGoMod, 0644); err != nil {
		return fmt.Errorf("write go.mod: %w", err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "main.go"), generatedMain, 0644); err != nil {
		return fmt.Errorf("write main.go: %w", err)
	}

	cmd := exec.Command("go", "build", "-o", absOut, ".")
	cmd.Dir = tmpDir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("go build failed: %w\n%s", err, string(out))
	}

	return nil
}

func validateFile(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("%s is a directory", path)
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}
