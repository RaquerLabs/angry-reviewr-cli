# angry-reviewr-cli

## Go CLI

The `angrev` command is a Go port of the Python rules in `python/source/rules.py`.
It prints every rule that hits in the given text.

```sh
go build -o angrev .
./angrev "Despite the fact that the data is very clear, it is novel ."
./angrev -file paper.tex
./angrev -english british "The color of vapor."
./angrev -json "It is very clear."
```

Flags:

- `-file path` reads the text from a file instead of the command line.
- `-english american|british` selects the spelling standard (default `american`).
- `-json` prints the results as a JSON array.
