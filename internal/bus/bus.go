package bus

type Bus struct {
	Memory [65536]byte // 64KB 内存空间
}

func New() *Bus {
	return &Bus{}
}

func (b *Bus) Read(addr uint16) byte {
	return b.Memory[addr]
}

func (b *Bus) Write(addr uint16, data byte) {
	b.Memory[addr] = data
}