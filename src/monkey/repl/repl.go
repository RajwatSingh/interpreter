package repl

import (
	"fmt"
	"io"
	"monkey/token"
	"bufio"
	"monkey/lexer"
)

const PROMPT = ">> "
func Start(in io.Reader, out io.Writer) {
	scanner := bufio.NewScanner(in)

	for {
		fmt.Fprintf(out, PROMPT)

		scanned := scanner.Scan()

		if !scanned {
			return
		}

		code := scanner.Text()

		l := lexer.New(code)

		for tok := l.NextToken() ; tok.Type != token.EOF ; tok = l.NextToken() {
			fmt.Fprintf(out, "%+v \n", tok)
		}
	}
}

