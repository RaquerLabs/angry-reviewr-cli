---
name: angrev
description: Check academic or scientific text for style problems with the angrev CLI. Use when the user asks to review, lint, or check a paper, abstract, LaTeX file, or plain text for wordy, informal, or unclear writing.
---

`angrev` checks academic and scientific text for style problems.
It prints one message for each rule that hits.

## Install

If `angrev` is not on your `PATH`, install it:

```sh
go install github.com/RaquerLabs/angry-reviewr-cli/cmd/angrev@latest
```

## Run

Pass text or a file path:

```sh
angrev "The data is very clear."
angrev paper.tex
```

If the input is the path of an existing file, `angrev` reads the file.
Otherwise, `angrev` uses the input as text.

Use `--english british` to check British spelling.
The default is `american`.
Use `--json` to get the results as a JSON array.

If no rule hits, `angrev` prints nothing.
If the file is LaTeX, `angrev` also checks the title, the abstract, and the
citations when the file contains `\documentclass` or `\begin{document}`.

## Use the results

Each message starts with `Line N.` when it refers to one line of the input.
Read each message and change the text to follow the advice.
`angrev` does not change the text for you.
