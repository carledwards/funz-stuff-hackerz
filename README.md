# Hackerz

A desk, a computer and a ticking clock. Find the clues on the screen and around
the desk, get into the right machine, do the job and get out.

It's all make-believe: the game never touches real files, machines or networks.

**[Play it in your browser](https://carledwards.github.io/funz-stuff-hackerz/)**, or in a terminal as below.

![Title screen](docs/screenshots/title.png)

| | | |
|---|---|---|
| ![Searching for a photo with grep](docs/screenshots/shell.png) | ![A clue in the photo frame](docs/screenshots/clue.png) | ![The phone rings](docs/screenshots/phone.png) |

## Play

Needs Go 1.22 or later.

    go run .            # random jobs
    go run . -practice  # learn the ropes: guided, no clock (or press P)
    go run . -time 240  # four minutes for every job
    go run . -time off  # no clock at all
    go run . -seed 42   # the same jobs every time

| Key | |
|---|---|
| typing | use the computer |
| left / right, then Enter | look at something on the desk (or click it) |
| Tab | complete a command, host or file |
| up / down | previous commands |
| Ctrl-C | cancel the line; twice on an empty one quits |
| Ctrl-D, L, U, W | exit, clear, erase line, erase word |

The computer speaks `nmap`, `ssh`, `ls`, `cat`, `grep`, `scp`, `rm`, `history -c`
and `exit`, with `*` and `?` wildcards and pipes into `grep`. They're pretend
versions that only see the game. Plain words like `open`, `delete` and `wipe` work
too. The cheat sheet pinned to the wall explains them.

- Wrong passwords, deleting the wrong file and `hydra` raise the **alert**. The
  higher it is, the faster the clock runs. At 100 you're traced.
- `history -c` on each machine before you leave it for a bonus.
- If the **phone** rings, pick it up.

Needs a true-colour terminal of at least 80x24.

New jobs go in `jobs.go`. `go test` plays 500 shuffles of each one and fails if
any can't be solved from its clues.

## Browser version

The same game compiled to WebAssembly, drawn on a canvas instead of a terminal.
It needs a real keyboard. Options go in the address, such as `?time=240`,
`?time=off` or `?practice`.

    make        # build it and serve it at http://localhost:8765

`start_web.go` and `screen_web.go` stand in for the terminal, and `web/` is the
page. Every push to `main` is tested and published to GitHub Pages.

## License

MIT — see [LICENSE](LICENSE).
