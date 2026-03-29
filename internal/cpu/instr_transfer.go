package cpu

func (c *CPU) tax(_ uint16) {
	c.X = c.AC
	c.updateZN(c.X)
}

func (c *CPU) tay(_ uint16) {
	c.Y = c.AC
	c.updateZN(c.Y)
}

func (c *CPU) tsx(_ uint16) {
	c.X = c.SP
	c.updateZN(c.X)
}

func (c *CPU) txa(_ uint16) {
	c.AC = c.X
	c.updateZN(c.AC)
}

func (c *CPU) txs(_ uint16) {
	c.SP = c.X
	c.updateZN(c.SP)
}

func (c *CPU) tya(_ uint16) {
	c.AC = c.Y
	c.updateZN(c.AC)
}
