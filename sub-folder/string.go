package subfolder

import (
	"fmt"
	"strings"
)

func Sting() {
	text := "Halo Dunia"
	fmt.Println(strings.ToUpper(text))
	fmt.Println(strings.ToLower(text))
	fmt.Println(strings.HasPrefix(text, "Halo"))
	fmt.Println(strings.Contains(text, "Dunia"))
	// fmt.Println(strings.Split(text, "Dunia"))
	fmt.Println(strings.ReplaceAll(text, "Dunia", "Golang"))
}
