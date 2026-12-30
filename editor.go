package main

type Editor struct {
	buffer    *GapBuffer
	cursorPos int
}

func NewEditor() *Editor {
	return &Editor{
		buffer:    NewGapBuffer(16),
		cursorPos: 0,
	}
}

func (e *Editor) Insert(text string) {
	e.buffer.MoveCursor(e.cursorPos)
	e.buffer.Insert(text)

	e.cursorPos += len([]rune(text))
}

func (e *Editor) MoveLeft() {
	if e.cursorPos > 0 {
		e.cursorPos--
	}

	e.buffer.MoveCursor(e.cursorPos)
}

func (e *Editor) MoveRight() {
	if e.cursorPos < e.buffer.charLen() {
		e.cursorPos++
	}

	e.buffer.MoveCursor(e.cursorPos)
}

// Backspace erases before the cursor
func (e *Editor) Backspace() {
	if e.cursorPos > 0 {
		e.buffer.MoveCursor(e.cursorPos)
		e.buffer.Backspace()

		e.cursorPos--
	}
}

// Delete erases after the cursor
func (e *Editor) Delete() {
	if e.cursorPos < e.buffer.charLen() {
		e.buffer.MoveCursor(e.cursorPos)
		e.buffer.Delete()
	}
}

func (e *Editor) String() string {
	return e.buffer.String()
}
