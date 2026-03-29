package cpu

func (c *CPU) clc(_ uint16) {
	c.setFlag(Carry,false)
}

func (c *CPU) cld(_ uint16) {
	c.setFlag(Decimal,false)
}

func (c *CPU) cli(_ uint16) {
	c.setFlag(Interrupt,false)
}

func (c *CPU) clv(_ uint16) {
	c.setFlag(Overflow,false)
}

func (c *CPU) sec(_ uint16) {
	c.setFlag(Carry,true)
}

func (c *CPU) sed(_ uint16) {
	c.setFlag(Decimal,true)
}

func (c *CPU) sei(_ uint16) {
	c.setFlag(Interrupt,true)
}
