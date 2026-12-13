package textpos

import (
	"errors"
	"sort"
	"unicode/utf8"
)

type Position struct {
	Line   int `json:"line"`
	Column int `json:"column"`
}

// Index stores one-based UTF-16 positions for immutable UTF-8 input.
type Index struct {
	text      []byte
	positions []positionCheckpoint
}

// New borrows text. Do not modify it while the index is in use.
func New(text []byte) *Index {
	doc := &Index{text: text}
	doc.indexPositions()
	return doc
}

type positionCheckpoint struct {
	offset   int
	position Position
}

func advancePosition(position Position, value rune) Position {
	if value == '\n' {
		return Position{position.Line + 1, 1}
	}
	position.Column++
	if value > 0xffff {
		position.Column++
	}
	return position
}

func (doc *Index) indexPositions() {
	doc.positions = []positionCheckpoint{{0, Position{1, 1}}}
	position := Position{1, 1}
	last := 0
	for offset := 0; offset < len(doc.text); {
		value, size := utf8.DecodeRune(doc.text[offset:])
		offset += size
		position = advancePosition(position, value)
		if offset-last >= 256 || value == '\n' {
			doc.positions = append(doc.positions, positionCheckpoint{offset, position})
			last = offset
		}
	}
}

func (doc *Index) Position(offset int) Position {
	offset = max(0, min(len(doc.text), offset))
	index := sort.Search(len(doc.positions), func(index int) bool { return doc.positions[index].offset > offset }) - 1
	checkpoint := doc.positions[max(0, index)]
	position := checkpoint.position
	for index := checkpoint.offset; index < offset; {
		value, size := utf8.DecodeRune(doc.text[index:])
		if index+size > offset {
			break
		}
		index += size
		position = advancePosition(position, value)
	}
	return position
}

func afterPosition(left, right Position) bool {
	return left.Line > right.Line || (left.Line == right.Line && left.Column > right.Column)
}

func (doc *Index) Offset(target Position) (int, error) {
	if target.Line < 1 || target.Column < 1 {
		return 0, errors.New("invalid_position")
	}
	index := sort.Search(len(doc.positions), func(index int) bool { return afterPosition(doc.positions[index].position, target) }) - 1
	checkpoint := doc.positions[max(0, index)]
	position := checkpoint.position
	for offset := checkpoint.offset; offset <= len(doc.text); {
		if position == target {
			return offset, nil
		}
		if offset == len(doc.text) || afterPosition(position, target) {
			break
		}
		value, size := utf8.DecodeRune(doc.text[offset:])
		offset += size
		position = advancePosition(position, value)
	}
	return 0, errors.New("invalid_position")
}
