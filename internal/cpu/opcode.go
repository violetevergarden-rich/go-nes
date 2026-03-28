package cpu

type Opcode struct{
	Code byte
	Name string
	Len byte
	Cycles byte
	Mode AddressingMode
	Handler func(*CPU, uint16)
}

// 直接定义为数组，nil 表示未实现的指令
var OpCodesTable [256]Opcode

func init() {
    // 假设生成的 OpCodes 依然是一个切片
    for _, op := range OpCodes {
        OpCodesTable[op.Code] = op
    }
}