package cpu

func (c *CPU) lda(addr uint16) {
	c.AC = c.Bus.Read(addr)
	c.updateZN(c.AC)
}

func (c *CPU) ldx(addr uint16) {
	c.X = c.Bus.Read(addr)
	c.updateZN(c.X)
}

func (c *CPU) ldy(addr uint16) {
	c.Y = c.Bus.Read(addr)
	c.updateZN(c.Y)
}

func (c *CPU) sta(addr uint16) {
	panic("todo")
}

func (c *CPU) stx(addr uint16) {
	panic("todo")
}

func (c *CPU) sty(addr uint16) {
	panic("todo")
}
