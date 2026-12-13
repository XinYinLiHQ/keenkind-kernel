// Command textpos converts a byte offset in UTF-8 standard input to a UTF-16 position.
package main

import (
	"encoding/json"
	"flag"
	"io"
	"log"
	"os"
	"unicode/utf8"

	"github.com/XinYinLiHQ/keenkind-kernel/textpos"
)

func main() {
	log.SetFlags(0)
	offset := flag.Int("offset", 0, "zero-based byte offset at a UTF-8 character boundary")
	flag.Parse()
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}
	if !utf8.Valid(data) || *offset < 0 || *offset > len(data) || (*offset < len(data) && !utf8.RuneStart(data[*offset])) {
		log.Fatal("expected UTF-8 input and a valid byte offset")
	}
	if err := json.NewEncoder(os.Stdout).Encode(textpos.New(data).Position(*offset)); err != nil {
		log.Fatal(err)
	}
}
