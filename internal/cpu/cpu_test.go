package cpu

import (
	"testing"
	"go-nes/internal/bus"
	
)

func TestLDAImmediate(t *testing.T) {
	b := bus.New()
	c := New(b)

	// 程序内容：LDA #$05
	// A9 是 LDA Immediate, 05 是数据
	b.Write(0x8000, 0xA9)
	b.Write(0x8001, 0x05)
	c.PC = 0x8000

	c.Step()

	if c.AC != 0x05 {
		t.Errorf("AC 应该是 0x05, 实际是 0x%02X", c.AC)
	}
    // 验证 Z 标志位应该是 0 (SR 第 1 位)
    if (c.SR & 0x02) != 0 {
        t.Errorf("Zero flag 应该是 0")
    }
}

func TestLDAZeroPage(t *testing.T) {
	b := bus.New()
	c := New(b)

	// 程序：LDA $10
	// 内存 $0010 存放数据 $42
	b.Write(0x0010, 0x42)
	b.Write(0x8000, 0xA5)
	b.Write(0x8001, 0x10)
	c.PC = 0x8000

	c.Step()

	if c.AC != 0x42 {
		t.Errorf("AC 应该是 0x42, 实际是 0x%02X", c.AC)
	}
}

func TestADCZeroPage(t *testing.T){
	b := bus.New()
	c := New(b)

	c.SR = 0xFF

	b.Write(0x0010, 0x42)

	b.Write(0x8000, 0xA9) // LDA Immediate
    b.Write(0x8001, 0x01)

	b.Write(0x8002, 0x65) // ADC ZeroPage 的 Opcode
    b.Write(0x8003, 0x10) // 指向零页地址 0x10

	c.PC = 0x8000

	c.Step()

	if c.AC != 0x01 {
        t.Errorf("Expected A to be 0x01, got 0x%02X", c.AC)
    }

	c.Step()

	expectedA := uint8(0x44)
    if c.AC != expectedA {
        t.Errorf("ADC result failed. Expected 0x%02X, got 0x%02X", expectedA, c.AC)
    }

    // 检查标志位 (Z 和 N 应该都是 0)
    if c.getFlag(Zero) != 0 {
        t.Error("Zero flag should be 0")
    }
    if c.getFlag(Negative) != 0 {
        t.Error("Negative flag should be 0")
    }
    // 检查进位 (没有进位，C 应为 0)
    if c.getFlag(Carry) != 0 {
        t.Error("Carry flag should be 0")
    }
	
}

func TestSBCZeroPage(t *testing.T){
	b := bus.New()
	c := New(b)

	c.AC = 0
	c.setFlag(Carry,true)

	b.Write(0x0010, 0x42)

	b.Write(0x8000, 0xE9) // SBC Immediate
    b.Write(0x8001, 0x01)

	b.Write(0x8002, 0xE5) // SBC ZeroPage 的 Opcode
    b.Write(0x8003, 0x10) // 指向零页地址 0x10

	c.PC = 0x8000

	c.Step()

	if c.AC != 0xFF {
        t.Errorf("Expected A to be 0xFF, got 0x%02X", c.AC)
    }

	// 检查标志位
    if c.getFlag(Zero) != 0 {
        t.Error("Zero flag should be 0")
    }
    if c.getFlag(Negative) != 1 {
        t.Error("Negative flag should be 1")
    }
    if c.getFlag(Carry) != 0 {
        t.Error("Carry flag should be 0")
    }

	c.Step()

	expectedA := uint8(0xBC)
    if c.AC != expectedA {
        t.Errorf("SBC result failed. Expected 0x%02X, got 0x%02X", expectedA, c.AC)
    }

    // 检查标志位
    if c.getFlag(Zero) != 0 {
        t.Error("Zero flag should be 0")
    }
    if c.getFlag(Negative) != 1 {
        t.Error("Negative flag should be 1")
    }
    // 检查进位 (进位，C 应为 1)
    if c.getFlag(Carry) != 1 {
        t.Error("Carry flag should be 0")
    }
	
}