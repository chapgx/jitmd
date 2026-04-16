// Package lexer does the lexical analysis for jitmd
package lexer

type Lexer struct {
	input    string
	position int
	read_pos int
	char     byte
}

func NewLexer(input string) *Lexer {
	l := &Lexer{input: input}

	l.readnext()

	return l
}

// readnext reads the next character in input stream
func (l *Lexer) readnext() {
	if l.read_pos >= len(l.input) {
		l.char = 0
	} else {
		l.char = l.input[l.read_pos]
	}

	l.position = l.read_pos
	l.read_pos += 1
}
