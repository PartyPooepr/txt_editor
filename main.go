package main

import (
	"fmt"
)

func main() {
	editor := NewEditor()

	editor.Insert("Hello, my name is Prashant Rana.")

	editor.MoveLeft()
	editor.MoveLeft()
	editor.MoveRight()

	editor.Insert("(Inserted)")

	fmt.Println(editor.String())
}
