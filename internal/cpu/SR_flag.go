package cpu


const (
	Negative = 1<<7
	Overflow = 1<<6
	ignored = 1<<5
	Break = 1<<4
	Decimal = 1<<3
	Interrupt = 1<<2
	Zero = 1<<1
	Carry = 1<<0
)



func (c *CPU) setFlag(flag byte, condition bool) {
    if condition {
        c.SR |= flag
    } else {
        c.SR &= ^flag
    }
}

func (c *CPU) getFlag(flag byte) uint8 {
    if c.SR & flag != 0 {
        return 1
    }
    return 0
}

func (c *CPU) updateZN(result byte){
	c.setFlag(Zero, result == 0)
    c.setFlag(Negative, (result & 0x80) != 0)
}