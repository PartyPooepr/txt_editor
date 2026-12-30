package main

// traditional way of creating a new gapbuffer
type GapBuffer struct {
	buf      []rune
	gapStart int
	gapEnd   int
}

// initialize a gapbuffer with default gap size
func NewGapBuffer(initialGap int) *GapBuffer {
	if initialGap <= 0 {
		initialGap = 16
	}
	return &GapBuffer{
		buf:      make([]rune, initialGap), // makes buffer of length and capacity equal to initialGap
		gapStart: 0,
		gapEnd:   initialGap,
	}
}

// receiver function
// return length of the gap
func (gb *GapBuffer) gapLen() int {
	return gb.gapEnd - gb.gapStart
}

// return length of actual characters stored
func (gb *GapBuffer) charLen() int {
	return len(gb.buf) - gb.gapLen()
}

func (gb *GapBuffer) grow(minAdd int) {
	newCapacity := len(gb.buf) * 2 // new capacity of buffer
	// the added characters may still exceed the new gap
	if newCapacity-len(gb.buf) < minAdd {
		newCapacity = newCapacity + minAdd
	}

	newBuf := make([]rune, newCapacity)
	// copy text up to the gap
	copy(newBuf, gb.buf[:gb.gapStart])

	// copy text after gap ends to the end of the buffer
	afterLen := len(gb.buf) - gb.gapEnd // length of chars after the gap to the end of the buffer
	newGapEnd := newCapacity - afterLen
	copy(newBuf[newGapEnd:], gb.buf[gb.gapEnd:])

	gb.buf = newBuf
	gb.gapEnd = newGapEnd // end of gap of the increased capacity buffer
}

// shift the gap to the required logical index
func (gb *GapBuffer) MoveCursor(pos int) {
	// guard clause to prevent out of bounds error? my understanding
	if pos < 0 {
		pos = 0
	} else if pos > gb.charLen() { // shouldn't pos be compared against the whole buffer(gap included) and not just the characters?
		pos = gb.charLen()
	}

	if pos < gb.gapStart {
		// shift text that was before the gap to after the gap
		shift := gb.gapStart - pos
		copy(gb.buf[gb.gapEnd-shift:gb.gapEnd], gb.buf[pos:gb.gapStart])
		gb.gapStart -= shift
		gb.gapEnd -= shift
	} else if pos > gb.gapStart { // shift text that was after the gap to before the gap
		shift := pos - gb.gapStart // gb.gapEnd or gb.gapStart? it was gb.gapStart lets goooo
		copy(gb.buf[gb.gapStart:gb.gapStart+shift], gb.buf[gb.gapEnd:gb.gapEnd+shift])
		gb.gapStart += shift
		gb.gapEnd += shift
	}
}

// Insert adds text at the current cursor (gapStart) position
func (gb *GapBuffer) Insert(text string) {
	runes := []rune(text)
	if gb.gapLen() < len(runes) {
		gb.grow(len(runes))
	}
	copy(gb.buf[gb.gapStart:], runes)
	gb.gapStart += len(runes)
}

// Backspace immediately deletes the rune before the cursor
func (gb *GapBuffer) Backspace() { // how does it know when to stop reducing?
	if gb.gapStart > 0 {
		gb.gapStart--
	}
}

// Delete immediately deletes the rune after the cursor
func (gb *GapBuffer) Delete() { // again, how does it know when to stop reducing?
	if gb.gapEnd < len(gb.buf) {
		gb.gapEnd++
	}
}

// Reconstruct the full text without the gap
func (gb *GapBuffer) String() string {
	res := make([]rune, 0, gb.charLen())
	res = append(res, gb.buf[:gb.gapStart]...)
	res = append(res, gb.buf[gb.gapEnd:]...)
	return string(res)
}

// func main() {
// 	gb := NewGapBuffer(16)
// 	gb.Insert("This is some progress!")
// 	gb.MoveCursor(5)
// 	gb.Insert("TOTOT")
// 	fmt.Pri2ntln(gb.String())
// }
