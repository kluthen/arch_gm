package fixture

import "unsafe"

func size() uintptr { return unsafe.Sizeof(int64(0)) }
