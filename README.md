# angrev

`angrev` checks academic and scientific text for style problems.
You give it text or a file,
and it prints each rule that hits.

## Install

```sh
go install github.com/RaquerLabs/angry-reviewr-cli/cmd/angrev@latest
```

## Use

```sh
angrev "Despite the fact that the data is very clear, it is novel ."
angrev paper.tex
angrev --english british "The color of vapor."
angrev --json "It is very clear."
```

If the input is the path of an existing file,
`angrev` reads the text from that file.
If the input is not a file,
`angrev` uses the input as text.

If no rule hits, `angrev` prints nothing.

Flags:

- `--english american|british` selects the spelling standard.
  The default is `american`.
- `--json` prints the results as a JSON array.

## Agent skill

The repository contains an agent skill.
To install it,
copy the folder your global skills directory:

```sh
mkdir -p ~/.agents/skills
cp -r .agents/skills/angrev ~/.agents/skills/
```

## Development

```sh
mise run test
mise run build
mise run install
```

## Acknowledgments

The rules in `angrev` come from
[Angry Reviewer](https://github.com/anufrievroman/angry-reviewer)
by Roman Anufriev.
