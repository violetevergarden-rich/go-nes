package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type instructionJSON struct {
	Opcode string `json:"opcode"`
	Name   string `json:"name"`
	Bytes  string `json:"bytes"`
	Mode   string `json:"mode"`
}

type generatedOpcode struct {
	Code   byte
	Name   string
	Len    byte
	Cycles byte
	Mode   string
}

func main() {
	input := flag.String("input", "6502_instructions.json", "path to 6502 instruction json")
	output := flag.String("output", "internal/cpu/opcodes_gen.go", "path to generated go file")
	flag.Parse()

	if err := run(*input, *output); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(inputPath string, outputPath string) error {
	raw, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("read input json: %w", err)
	}

	var items []instructionJSON
	if err := json.Unmarshal(raw, &items); err != nil {
		return fmt.Errorf("parse input json: %w", err)
	}

	seen := make(map[byte]instructionJSON, len(items))
	ops := make([]generatedOpcode, 0, len(items))
	for _, item := range items {
		code, err := parseOpcode(item.Opcode)
		if err != nil {
			return fmt.Errorf("opcode %q (%s %s): %w", item.Opcode, item.Name, item.Mode, err)
		}

		if prev, ok := seen[code]; ok {
			return fmt.Errorf("duplicate opcode 0x%02X for %s/%s and %s/%s", code, prev.Name, prev.Mode, item.Name, item.Mode)
		}
		seen[code] = item

		length, err := parseLength(item.Bytes)
		if err != nil {
			return fmt.Errorf("bytes %q (%s %s): %w", item.Bytes, item.Name, item.Mode, err)
		}

		mode, err := mapMode(item.Mode)
		if err != nil {
			return fmt.Errorf("mode %q (%s 0x%02X): %w", item.Mode, item.Name, code, err)
		}

		cycles, ok := cycleFor(item.Name, mode)
		if !ok {
			return fmt.Errorf("missing cycle mapping for %s/%s (0x%02X)", item.Name, mode, code)
		}

		ops = append(ops, generatedOpcode{
			Code:   code,
			Name:   item.Name,
			Len:    length,
			Cycles: cycles,
			Mode:   mode,
		})
	}

	sort.Slice(ops, func(i int, j int) bool {
		return ops[i].Code < ops[j].Code
	})

	src, err := buildFile(ops)
	if err != nil {
		return err
	}

	formatted, err := format.Source(src)
	if err != nil {
		return fmt.Errorf("format generated code: %w", err)
	}

	if dir := filepath.Dir(outputPath); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create output dir: %w", err)
		}
	}

	if err := os.WriteFile(outputPath, formatted, 0o644); err != nil {
		return fmt.Errorf("write output file: %w", err)
	}

	return nil
}

func parseOpcode(op string) (byte, error) {
	clean := strings.TrimSpace(op)
	if clean == "" {
		return 0, fmt.Errorf("empty opcode")
	}
	clean = strings.TrimPrefix(clean, "$")
	v, err := strconv.ParseUint(clean, 16, 8)
	if err != nil {
		return 0, err
	}
	return byte(v), nil
}

func parseLength(v string) (byte, error) {
	clean := strings.TrimSpace(v)
	n, err := strconv.ParseUint(clean, 10, 8)
	if err != nil {
		return 0, err
	}
	return byte(n), nil
}

func mapMode(mode string) (string, error) {
	normalized := strings.TrimSpace(mode)
	switch normalized {
	case "Immediate":
		return "Immediate", nil
	case "Absolute":
		return "Absolute", nil
	case "ZeroPage":
		return "ZeroPage", nil
	case "Absolute,X":
		return "AbsoluteX", nil
	case "Absolute,Y":
		return "AbsoluteY", nil
	case "ZeroPage,X":
		return "ZeroPageX", nil
	case "ZeroPage,Y":
		return "ZeroPageY", nil
	case "(Indirect,X)":
		return "PreIndexed", nil
	case "(Indirect),Y":
		return "PostIndexed", nil
	case "Indirect":
		return "Indirect", nil
	case "Relative":
		return "Relative", nil
	case "Accumulator":
		return "Accumulator", nil
	case "Implied":
		return "Implied", nil
	default:
		return "", fmt.Errorf("unknown mode")
	}
}

func cycleFor(name string, mode string) (byte, bool) {
	switch name {
	case "ADC", "AND", "CMP", "EOR", "LDA", "ORA", "SBC":
		switch mode {
		case "Immediate":
			return 2, true
		case "ZeroPage":
			return 3, true
		case "ZeroPageX":
			return 4, true
		case "Absolute":
			return 4, true
		case "AbsoluteX", "AbsoluteY":
			return 4, true
		case "PreIndexed":
			return 6, true
		case "PostIndexed":
			return 5, true
		}
	case "ASL", "LSR", "ROL", "ROR":
		switch mode {
		case "Accumulator":
			return 2, true
		case "ZeroPage":
			return 5, true
		case "ZeroPageX":
			return 6, true
		case "Absolute":
			return 6, true
		case "AbsoluteX":
			return 7, true
		}
	case "BCC", "BCS", "BEQ", "BMI", "BNE", "BPL", "BVC", "BVS":
		if mode == "Relative" {
			return 2, true
		}
	case "BIT":
		switch mode {
		case "ZeroPage":
			return 3, true
		case "Absolute":
			return 4, true
		}
	case "BRK":
		if mode == "Implied" {
			return 7, true
		}
	case "CLC", "CLD", "CLI", "CLV", "DEX", "DEY", "INX", "INY", "NOP", "SEC", "SED", "SEI", "TAX", "TAY", "TSX", "TXA", "TXS", "TYA":
		if mode == "Implied" {
			return 2, true
		}
	case "CPX", "CPY":
		switch mode {
		case "Immediate":
			return 2, true
		case "ZeroPage":
			return 3, true
		case "Absolute":
			return 4, true
		}
	case "DEC", "INC":
		switch mode {
		case "ZeroPage":
			return 5, true
		case "ZeroPageX":
			return 6, true
		case "Absolute":
			return 6, true
		case "AbsoluteX":
			return 7, true
		}
	case "JMP":
		switch mode {
		case "Absolute":
			return 3, true
		case "Indirect":
			return 5, true
		}
	case "JSR":
		if mode == "Absolute" {
			return 6, true
		}
	case "LDX":
		switch mode {
		case "Immediate":
			return 2, true
		case "ZeroPage":
			return 3, true
		case "ZeroPageY":
			return 4, true
		case "Absolute":
			return 4, true
		case "AbsoluteY":
			return 4, true
		}
	case "LDY":
		switch mode {
		case "Immediate":
			return 2, true
		case "ZeroPage":
			return 3, true
		case "ZeroPageX":
			return 4, true
		case "Absolute":
			return 4, true
		case "AbsoluteX":
			return 4, true
		}
	case "PHA", "PHP":
		if mode == "Implied" {
			return 3, true
		}
	case "PLA", "PLP":
		if mode == "Implied" {
			return 4, true
		}
	case "RTI", "RTS":
		if mode == "Implied" {
			return 6, true
		}
	case "STA":
		switch mode {
		case "ZeroPage":
			return 3, true
		case "ZeroPageX":
			return 4, true
		case "Absolute":
			return 4, true
		case "AbsoluteX", "AbsoluteY":
			return 5, true
		case "PreIndexed", "PostIndexed":
			return 6, true
		}
	case "STX":
		switch mode {
		case "ZeroPage":
			return 3, true
		case "ZeroPageY":
			return 4, true
		case "Absolute":
			return 4, true
		}
	case "STY":
		switch mode {
		case "ZeroPage":
			return 3, true
		case "ZeroPageX":
			return 4, true
		case "Absolute":
			return 4, true
		}
	}
	return 0, false
}

func buildFile(ops []generatedOpcode) ([]byte, error) {
	var b strings.Builder
	b.WriteString("// Code generated by cmd/tools/gencodes; DO NOT EDIT.\n")
	b.WriteString("\n")
	b.WriteString("package cpu\n\n")
	b.WriteString("var OpCodes = []Opcode{\n")
	for _, op := range ops {
		handlerName := fmt.Sprintf("(*CPU).%s", strings.ToLower(op.Name))
		line := fmt.Sprintf("\t{0x%02X, %q, %d, %d, %s, %s},\n", op.Code, op.Name, op.Len, op.Cycles, op.Mode, handlerName)
		b.WriteString(line)
	}
	b.WriteString("}\n")
	return []byte(b.String()), nil
}
