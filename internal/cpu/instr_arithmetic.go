package cpu

func (c *CPU) addWithCarry(value uint8) {
	carry := c.getFlag(Carry)

	sum := uint16(c.AC) + uint16(value) + uint16(carry)

	c.setFlag(Carry, sum > 0xFF)

	result := uint8(sum & 0xFF)

	isOverFlow := ((uint16(c.AC) ^ sum) & (uint16(value) ^ sum) & 0x80) != 0
	c.setFlag(Overflow, isOverFlow)

	c.AC = result
	c.updateZN(c.AC)
}



func (c *CPU) adc(addr uint16) {
	value := c.Bus.Read(addr)
	c.addWithCarry(value)
}

func (c *CPU) sbc(addr uint16) {
	value := c.Bus.Read(addr)
	c.addWithCarry(^value)
}

func (c *CPU) inc(addr uint16) {
	panic("todo")
}

func (c *CPU) inx(_ uint16) {
	panic("todo")
}

func (c *CPU) iny(_ uint16) {
	panic("todo")
}

func (c *CPU) dec(addr uint16) {
	panic("todo")
}

func (c *CPU) dex(_ uint16) {
	panic("todo")
}

func (c *CPU) dey(_ uint16) {
	panic("todo")
}
