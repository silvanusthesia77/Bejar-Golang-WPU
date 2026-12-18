package subfolder

import "fmt"

func Number() {
	var i8 = "-128 to 127"
	var i16 = "-32.768 s/d 32.767"
	var i32 = "-2.147.483.648 s/d 2.147.483.647"
	var i64 = "-9.223.372.036.854.775.808 s/d 9.223.372.036.854.775.807"
	fmt.Printf("int8 : %v\n", i8)
	fmt.Printf("int16 : %v\n", i16)
	fmt.Printf("int32 : %v\n", i32)
	fmt.Printf("int64 : %v\n", i64)
}
