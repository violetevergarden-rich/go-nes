package cpu

type AddressingMode int

const(
	Immediate AddressingMode = iota
	Absolute
	ZeroPage
	AbsoluteX
	AbsoluteY
	ZeroPageX
	ZeroPageY
	Indirect
	PreIndexed
	PostIndexed
	Relative
	Accumulator
	Implied
)


func (c *CPU) getOperandAddress(mode AddressingMode) uint16 {
	switch mode {
	case Implied:
		return 0
		
	case Immediate:
		addr := c.PC
		c.PC++
		return addr

	case Absolute:
		low := uint16(c.Bus.Read(c.PC))
		high := uint16(c.Bus.Read(c.PC + 1))
		c.PC += 2
		return (high << 8) | low

	case ZeroPage:
		addr := uint16(c.Bus.Read(c.PC))
		c.PC++
		return addr

	case AbsoluteX:
		low := uint16(c.Bus.Read(c.PC))
		high := uint16(c.Bus.Read(c.PC + 1))
		base := (high << 8) | low
		c.PC += 2
		return base + uint16(c.X)

	case AbsoluteY:
		low := uint16(c.Bus.Read(c.PC))
		high := uint16(c.Bus.Read(c.PC + 1))
		base := (high << 8) | low
		c.PC += 2
		return base + uint16(c.Y)

	case ZeroPageX:
		base := c.Bus.Read(c.PC)
		c.PC++
		return uint16(byte(base + c.X))

	case ZeroPageY:
		base := c.Bus.Read(c.PC)
		c.PC++
		return uint16(byte(base + c.Y))
	
	case Indirect:
		low := uint16(c.Bus.Read(c.PC))
		high := uint16(c.Bus.Read(c.PC + 1))
		ptr := (high << 8) | low
		
		finalLow := uint16(c.Bus.Read(ptr))
		// 处理 6502 的 JMP Indirect Bug
		// 不能跳出零页，需要循环
		nextPtr := (ptr & 0xFF00) | uint16(byte(ptr)+1)
		finalHigh := uint16(c.Bus.Read(nextPtr))

		c.PC += 2
		return (finalHigh<<8) | finalLow
	
	case PreIndexed:
		// 8位强制回环
		base := c.Bus.Read(c.PC)
		ptr := base + c.X

		low := uint16(c.Bus.Read(uint16(ptr)))
    	high := uint16(c.Bus.Read(uint16(byte(ptr + 1))))
		
		c.PC++
		return (high<<8) | low
	
	case PostIndexed:

		fatherbase := c.Bus.Read(c.PC)
		c.PC++

		low := uint16(c.Bus.Read(uint16(fatherbase)))
    	high := uint16(c.Bus.Read(uint16(byte(fatherbase + 1))))
		base := (high<<8) | low

		return base + uint16(c.Y)

	case Relative:
		offset := c.Bus.Read(c.PC)
		c.PC++

		jump := int8(offset)

		return uint16(int32(c.PC) + int32(jump))

	default:
		// 如果传入了未实现的模式，直接报错，方便调试
		panic("Unsupported addressing mode")
	}
}