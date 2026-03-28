package cpu

//go:generate go run ../../cmd/tools/gencodes -input ../../6502_instructions.json -output opcodes_gen.go

import (
	"fmt"
	"go-nes/internal/bus"
)

type CPU struct {
	PC  uint16
	AC  byte
	X   byte
	Y   byte
	SR  byte
	SP  byte
	Bus *bus.Bus
}

func New(b *bus.Bus) *CPU {
	return &CPU{
		Bus: b,
		AC:  0,
		X:   0,
		Y:   0,
		SR:  0x24,
		SP:  0xFD,
	}
}

func (c *CPU) Step() {
	// 取指令码
	code := c.Bus.Read(c.PC)
	opcode := OpCodesTable[code]
	if opcode.Name == "" {
		panic(fmt.Sprintf("Opcode 0x%02X not implemented", code))
	}
	c.PC++

	// 寻址
	addr := c.getOperandAddress(opcode.Mode)

	// 执行
	opcode.Handler(c, addr)

}

