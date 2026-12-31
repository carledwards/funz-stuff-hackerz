package main

import (
	"fmt"
	"path"
	"sort"
	"strings"
)

// The pretend shell. It borrows the names and habits of real tools, but only
// ever looks at the Hosts and Files of the current Job.

var commands = []string{"nmap", "ssh", "ls", "cat", "grep", "scp", "rm", "history", "exit", "hydra", "look", "job", "help", "clear"}

// Other names people will reach for, including plain English ones.
var aliases = map[string]string{
	"scan": "nmap", "connect": "ssh", "telnet": "ssh",
	"dir": "ls", "list": "ls", "ll": "ls", "la": "ls",
	"open": "cat", "read": "cat", "type": "cat", "less": "cat", "more": "cat", "head": "cat", "tail": "cat", "bat": "cat",
	"rg": "grep", "find": "grep", "search": "grep",
	"copy": "scp", "cp": "scp", "rsync": "scp",
	"delete": "rm", "del": "rm", "unlink": "rm", "shred": "rm",
	"disconnect": "exit", "quit": "exit", "logout": "exit",
	"crack": "hydra", "john": "hydra",
	"?": "help", "man": "help", "inspect": "look", "goal": "job", "cls": "clear",
}

var jokes = map[string]string{
	"sudo":   "you are not in the sudoers file. this incident will be reported",
	"su":     "you are not in the sudoers file. this incident will be reported",
	"whoami": "nobody suspicious",
	"pwd":    "/home/you/trouble",
	"cd":     "there's only one folder, and you're in it",
	"uname":  "DeskOS 3.1",
	"vim":    "you'd never get out in time", "vi": "you'd never get out in time", "emacs": "you'd never get out in time", "nano": "no time for editing",
	"top": "you, mostly", "ping": "pong",
}

func (g *Game) Prompt() string {
	switch {
	case g.Asking != nil:
		return g.Asking.Name + "'s password: "
	case g.Conn != nil:
		return "you@" + g.Conn.Name + ":~$ "
	}
	return "you@desk:~$ "
}

func (g *Game) run(line string) {
	left, right, piped := strings.Cut(strings.ToLower(line), "|")
	if !piped {
		g.exec(strings.Fields(left))
		return
	}
	// The only useful pipe here is into grep, so that is the only one.
	first, filter := strings.Fields(left), strings.Fields(right)
	if len(first) == 0 || len(filter) == 0 || resolve(filter[0]) != "grep" || (resolve(first[0]) != "cat" && resolve(first[0]) != "ls") {
		g.print(Bad, "you can only pipe cat or ls into grep")
		return
	}
	_, words := split(filter[1:])
	if len(words) != 1 {
		g.print(Bad, "usage: cat FILE | grep WORD")
		return
	}
	from := len(g.Lines)
	g.exec(first)
	out := append([]Line{}, g.Lines[from:]...)
	g.Lines = g.Lines[:from]
	for _, l := range out {
		if l.Kind == Bad || l.Kind == Plain && strings.Contains(strings.ToLower(l.Text), words[0]) {
			g.Lines = append(g.Lines, l)
		}
	}
}

func resolve(cmd string) string {
	if full, ok := aliases[cmd]; ok {
		return full
	}
	return cmd
}

// split separates -flags from everything else, and drops quotes.
func split(args []string) (flags, rest []string) {
	for _, a := range args {
		if a = strings.Trim(a, `"'`); a == "" {
			continue
		}
		if len(a) > 1 && a[0] == '-' {
			flags = append(flags, a)
		} else {
			rest = append(rest, a)
		}
	}
	return
}

func (g *Game) exec(args []string) {
	if len(args) == 0 {
		return
	}
	if args[0] == "wipe" {
		args = []string{"history", "-c"}
	}
	cmd := resolve(args[0])
	flags, rest := split(args[1:])

	need := map[string]string{"ssh": "HOST", "hydra": "HOST", "cat": "FILE", "scp": "FILE", "rm": "FILE", "grep": "WORD *", "look": "THING"}
	if what, ok := need[cmd]; ok && len(rest) == 0 {
		g.print(Bad, "usage: "+cmd+" "+what)
		return
	}
	switch cmd {
	case "help":
		g.print(Plain, "nmap  ssh  ls  cat  grep  scp  rm", "history -c  exit  hydra  look  job  clear")
		g.print(Dim, "the cheat sheet on the wall explains them")
	case "job":
		g.print(Plain, g.Job.Goal)
	case "clear":
		g.Lines = nil
	case "echo":
		g.print(Plain, strings.Join(rest, " "))
	case "look":
		for i, n := range thingNames {
			if strings.HasPrefix(n, rest[0]) {
				g.Inspect(i)
				return
			}
		}
		g.print(Bad, "you don't see that. try the arrow keys")
	case "nmap":
		g.nmap()
	case "ssh", "hydra":
		name := rest[len(rest)-1]
		name = name[strings.LastIndex(name, "@")+1:]
		g.reach(cmd, name)
	case "history":
		g.history(len(flags) > 0 && flags[0] == "-c")
	case "exit":
		if g.Conn == nil {
			g.print(Dim, "not logged in anywhere. Ctrl-C twice quits the game")
			return
		}
		g.print(Dim, "Connection to "+g.Conn.Name+" closed.")
		if g.Conn = nil; g.Done {
			g.win()
		}
	case "ls", "cat", "grep", "scp", "rm":
		if g.Conn == nil {
			g.print(Bad, cmd+": nothing here. ssh into a machine first")
			return
		}
		g.files(cmd, rest)
	default:
		if joke, ok := jokes[cmd]; ok {
			g.print(Dim, joke)
			return
		}
		g.print(Bad, cmd+": command not found. try help")
	}
}

func (g *Game) nmap() {
	g.Scanned = true
	g.print(Plain, fmt.Sprintf("%d hosts up", len(g.Job.Hosts)))
	for _, h := range g.Job.Hosts {
		lock := "no password"
		if h.Password != "" {
			lock = "password"
		}
		g.print(Plain, fmt.Sprintf("  %-15s 22/ssh  %s", h.Name, lock))
	}
}

func (g *Game) reach(cmd, name string) {
	h := g.host(name)
	switch {
	case h == nil && !g.Scanned:
		g.print(Bad, cmd+": unknown host "+name+". try nmap first")
	case h == nil:
		g.print(Bad, cmd+": unknown host "+name)
	case cmd == "hydra" && h.Password == "":
		g.print(Dim, h.Name+" has no password")
	case cmd == "hydra":
		g.Crack, g.CrackT = h, 0
	case h == g.Conn:
		g.print(Dim, "already logged in to "+h.Name)
	case h.Password == "":
		g.enterHost(h)
	default:
		g.Asking = h
	}
}

func (g *Game) history(clear bool) {
	switch {
	case !clear:
		for i, l := range g.History {
			g.print(Plain, fmt.Sprintf("%4d  %s", i+1, l))
		}
	case g.Conn == nil:
		g.print(Dim, "nobody checks this machine. do it where you broke in")
	default:
		g.Conn.Logged = false
		g.print(Good, "history cleared. you were never here")
	}
}

// expand turns names and wildcards into files, complaining about any that
// match nothing.
func (g *Game) expand(cmd string, patterns []string) (out []*File) {
	seen := map[*File]bool{}
	for _, p := range patterns {
		p = strings.TrimPrefix(p, "./")
		found := false
		for _, f := range g.Conn.Files {
			if ok, _ := path.Match(p, f.Name); ok || p == f.Name {
				found = true
				if !seen[f] {
					seen[f] = true
					out = append(out, f)
				}
			}
		}
		if !found {
			g.print(Bad, cmd+": "+p+": No such file")
		}
	}
	return out
}

// read remembers what the player has seen, for the practice hints.
func (g *Game) read(f *File) {
	if g.Opened == nil || !g.Opened.Target {
		g.Opened = f
	}
}

func (g *Game) files(cmd string, args []string) {
	h := g.Conn
	switch cmd {
	case "ls":
		if len(args) == 0 {
			args = []string{"*"}
		}
		if g.Listed = true; len(h.Files) == 0 {
			g.print(Dim, "(empty)")
			return
		}
		for _, f := range g.expand(cmd, args) {
			g.print(Plain, "  "+f.Name)
		}
	case "cat":
		for _, f := range g.expand(cmd, args) {
			g.read(f)
			g.print(Dim, "--- "+f.Name+" ---")
			g.print(Plain, f.Text...)
		}
	case "grep":
		word, where := args[0], args[1:]
		if len(where) == 0 {
			where = []string{"*"}
		}
		hits := 0
		for _, f := range g.expand(cmd, where) {
			for _, l := range f.Text {
				if strings.Contains(strings.ToLower(l), word) {
					g.read(f)
					g.print(Plain, f.Name+": "+l)
					hits++
				}
			}
		}
		if hits == 0 {
			g.print(Dim, "no matches")
		}
	case "scp":
		// A destination is allowed, as habit demands, and ignored.
		if last := args[len(args)-1]; len(args) > 1 && (strings.ContainsAny(last, ":~") || last == ".") {
			args = args[:len(args)-1]
		}
		for _, f := range g.expand(cmd, args) {
			switch {
			case !f.Target:
				g.print(Dim, f.Name+" copied, but it's not what you came for")
			case g.Job.Verb == "copy":
				g.got()
			default:
				g.print(Bad, "careful! you're here to delete that")
			}
		}
	case "rm":
		for _, f := range g.expand(cmd, args) {
			if f.Target && g.Job.Verb != "delete" {
				g.print(Bad, "careful! you're here to copy that")
				continue
			}
			for i := range h.Files {
				if h.Files[i] == f {
					h.Files = append(h.Files[:i:i], h.Files[i+1:]...)
					break
				}
			}
			if f.Target {
				g.got()
				continue
			}
			g.print(Bad, fmt.Sprintf("%s was the WRONG file  +%d alert", f.Name, wrongDelete))
			if g.raise(wrongDelete); g.Mode != Playing {
				return
			}
		}
	}
}

func (g *Game) got() {
	g.Done = true
	g.print(Good, "GOT IT! now history -c, then exit")
}

func (g *Game) host(name string) *Host {
	if g.Scanned {
		for _, h := range g.Job.Hosts {
			if h.Name == name {
				return h
			}
		}
	}
	return nil
}

// Interrupt is Ctrl-C: it abandons the current line, and only a second press
// on an empty one leaves the game.
func (g *Game) Interrupt() (quit bool) {
	g.Gaze, g.View = nowhere, nowhere
	if g.Input != "" || g.Asking != nil || g.Crack != nil {
		g.print(Echo, g.Prompt()+g.Input+"^C")
		g.Input, g.Asking, g.Crack = "", nil, nil
		return false
	}
	if g.Time < g.quitBy {
		return true
	}
	g.quitBy = g.Time + 2
	g.print(Dim, "press Ctrl-C again to quit the game")
	return false
}

// EraseWord is Ctrl-W.
func (g *Game) EraseWord() {
	t := strings.TrimRight(g.Input, " ")
	g.Input = t[:strings.LastIndex(t, " ")+1]
}

// Complete finishes the word being typed, as far as it is unambiguous.
func (g *Game) Complete() {
	if g.Asking != nil || g.Crack != nil {
		return
	}
	g.Gaze, g.View = nowhere, nowhere
	line := strings.ToLower(g.Input)
	cut := strings.LastIndex(line, " ") + 1
	head, word := line[:cut], line[cut:]
	var from []string
	if before := strings.Fields(head); len(before) == 0 {
		from = commands
	} else {
		switch resolve(before[0]) {
		case "ssh", "hydra":
			if at := strings.LastIndex(word, "@") + 1; at > 0 {
				head, word = head+word[:at], word[at:]
			}
			if g.Scanned {
				for _, h := range g.Job.Hosts {
					from = append(from, h.Name)
				}
			}
		case "ls", "cat", "grep", "scp", "rm":
			if g.Conn != nil {
				for _, f := range g.Conn.Files {
					from = append(from, f.Name)
				}
			}
		case "look":
			from = thingNames[:]
		}
	}
	var hits []string
	for _, f := range from {
		if strings.HasPrefix(f, word) {
			hits = append(hits, f)
		}
	}
	if len(hits) == 0 {
		return
	}
	sort.Strings(hits)
	first, last := hits[0], hits[len(hits)-1]
	n := 0
	for n < len(first) && n < len(last) && first[n] == last[n] {
		n++
	}
	g.Input = head + first[:n]
	if len(hits) == 1 {
		g.Input += " "
	} else if n == len(word) {
		g.print(Dim, strings.Join(hits, "  "))
	}
}
