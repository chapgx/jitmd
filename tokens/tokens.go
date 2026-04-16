package tokens

type Type string

type Token struct {
	Type    Type
	Literal string
}
