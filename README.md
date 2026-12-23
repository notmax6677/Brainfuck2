# Brainfuck. Reimagined.

I welcome you to Brainfuck 2.

It's been far too long since the Brainfuck programming language has been updated, so I've decided to take matters into my own hands and create a new language, based on the very experience that Brainfuck offered, but with a different sort of syntax.

### Good old Brainfuckery

- Incredibly difficult to print anything
- Numbers can only be integers
- No variables

### Same Brain, New Fuck

- Every command takes half a second to run, keeping you at the edge of your desk, hooked until the very end of printing your tiny ass string! 
- Syntax like you've never seen before (and will never want to see again)
- Requires knowledge of binary

Anyways, let's skip to the good part and start learning this amazing language

## Building

You'll need [Go](https://go.dev/dl/) installed.

```bash
git clone https://github.com/notmax6677/Brainfuck2
cd Brainfuck2
go build
```

## How to use

A script is a list of commands, and every command looks like this:

`[token][input];`

| Token | What it does | Example | Output |
| --- | --- | --- | --- |
| `!` | prints a character, which you have to write in binary | `!01001000;` | `H` |
| `!` + `l` | same thing but lowercase, so you don't have to look up another byte | `!01001000l;` | `h` |
| `!-` | prints a space | `!-;` | |
| `"` | prints an integer in binary, sorry lol (quote key for even more Brainfuckery) | `"100;` | `1100100` |
| `+` | addition, with a `%` between the numbers for some reason | `+10%5;` | `15` |
| `-` | subtraction, same deal | `-10%8;` | `2` |

Thankfully the interpreter was feeling nice and has decided to output the results of math equations in normal form, rather than binary :)

### Running Brainfuck2

Once you've built it, simply Brainfuck(2) your script:

```bash
./bf2 example.bf2
```

`example.bf2` is a good template for your own Brainfuck2 project. If you get lost, `./bf2 help` is now surprisingly helpful.

Can't be bothered to write binary? [Brainfuck2-encrypt](https://github.com/notmax6677/Brainfuck2-encrypt) turns normal text into Brainfuck2 code for you.

Anyway, enjoy your new Brainfuckery :)

*(this is a joke programming language, I do not own Brainfuck or any rights to it, nor do I claim to do so)*
