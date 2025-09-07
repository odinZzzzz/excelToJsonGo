package tool

import (
	"fmt"
	"syscall"
)

func LoadXlsbByDll() {
	dll := syscall.MustLoadDLL("../lib/libxl.dll")
	proc := dll.MustFindProc("ExampleFunction")

	ret, _, err := proc.Call()
	if err != nil {
		fmt.Println("Call error:", err)
		return
	}

	fmt.Println("Function return:", ret)
}
