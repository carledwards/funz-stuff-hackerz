package main

import (
	"fmt"
	"math/rand"
	"strings"
)

// Things on and around the desk, in the order the arrow keys visit them.
const (
	Calendar = iota
	Photo
	Mug
	Drawer
	Phone
	Note
	CheatSheet
	numThings
)

var thingNames = [numThings]string{"calendar", "photo", "mug", "drawer", "phone", "note", "cheatsheet"}

type File struct {
	Name   string
	Text   []string
	Target bool
}

// Host is a pretend computer. Nothing in this game touches a real one.
type Host struct {
	Name     string
	Password string // empty means anyone can connect
	Files    []*File
	Logged   bool // we have left traces here
}

type Job struct {
	Title  string
	Brief  []string
	Goal   string // one line, always on screen
	Verb   string // what to do to the target file: "delete" or "copy"
	Time   float64
	Hosts  []*Host
	Things [numThings][]string
	Shot   string   // what the framed photo shows; a key of photos
	Marked bool     // whether a day is circled on the calendar
	Tip    []string // what the caller tells you if you pick up the phone

	// For tests: a full walkthrough, and the pieces of the main password,
	// each of which must have been shown to the player before it is needed.
	Solution []string
	Clues    []string
}

var makers = []func(*rand.Rand) *Job{photoJob, recipeJob, emailJob}

func pick[T any](r *rand.Rand, from []T) T { return from[r.Intn(len(from))] }

func shuffled[T any](r *rand.Rand, in ...T) []T {
	out := append([]T{}, in...)
	r.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

var people = []string{"rizzo", "mabel", "dexter", "olive", "gus", "trixie", "bruno", "winnie"}

func title(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

// dressDesk fills the desk with harmless clutter; jobs then add their clues.
func dressDesk(r *rand.Rand, j *Job) {
	j.Things = [numThings][]string{
		Calendar: pick(r, [][]string{
			{"A calendar of lighthouses.", "", "Nothing is marked this month."},
			{"Still showing last year.", "", "Somebody liked the otter photo."},
		}),
		Mug: pick(r, [][]string{
			{"The mug says:", "", "I'D RATHER BE DEFRAGGING"},
			{"Cold coffee.", "", "Something is growing in it."},
		}),
		Drawer: pick(r, [][]string{
			{"In the drawer:", "", "14 dead pens", "1 live pen", "a single sock"},
			{"In the drawer:", "", "soy sauce packets", "a rubber duck"},
		}),
		Phone: {"The line is quiet."},
		Note: pick(r, [][]string{
			{"\"Buy milk.\""},
			{"\"Who keeps taking my stapler?\""},
		}),
		CheatSheet: {
			"nmap         find machines",
			"ssh HOST     log in to one",
			"ls           list its files",
			"cat FILE     read a file",
			"grep WORD *  search them all",
			"scp FILE     steal a copy",
			"rm FILE      get rid of it",
			"history -c   erase your traces",
			"exit         get out",
			"",
			"hydra HOST   force the password",
			"             (noisy! +40 alert)",
			"",
			"Wildcards work, and so does TAB.",
		},
	}
	if j.Shot = "sandwich"; r.Intn(2) == 0 {
		j.Shot = "team"
	}
	j.Things[Photo] = map[string][]string{
		"sandwich": {"A framed photo of a sandwich.", "", "It looks like a good sandwich."},
		"team":     {"The office bowling team.", "", "They came ninth. Out of nine."},
	}[j.Shot]
}

func photoJob(r *rand.Rand) *Job {
	who := shuffled(r, people...)
	owner, host := title(who[0]), who[0]+"-pc"
	pet := pick(r, []struct {
		kind string
		art  []string
	}{
		{"dog", []string{" / \\__ ", "(    @\\___", " /         O", "/   (_____/", "/_____/  U"}},
		{"cat", []string{" /\\_/\\ ", "( o.o )", " > ^ < "}},
		{"parrot", []string{"  __ ", " /o \\_", " \\  _/", " /|||", "--\"-\"--"}},
	})
	name := pick(r, []string{"biscuit", "waffles", "pickle", "noodle", "gizmo", "turnip", "bandit", "mochi"})
	scene := shuffled(r,
		[2]string{"karaoke", "KARAOKE: you, singing on a table."},
		[2]string{"costume", "COSTUME: you, dressed as a shrimp."},
		[2]string{"dancing", "DANCING: you, doing the worm. Badly."},
		[2]string{"nap", "NAP: you, asleep in a meeting."})

	j := &Job{
		Title: "THE PHOTO",
		Verb:  "delete",
		Time:  100,
		Goal:  fmt.Sprintf("delete the %s photo from %s", scene[0][0], host),
		Brief: []string{
			owner + " has a photo of you.",
			fmt.Sprintf("It's the %s one. It must not get out.", scene[0][0]),
			"",
			"You're at " + owner + "'s desk. Lunch is nearly over.",
			"Find the right photo and delete it.",
		},
		Tip: []string{"\"" + owner + " uses the pet's name for", "everything. Everything!\""},
	}
	dressDesk(r, j)
	j.Shot = pet.kind
	j.Things[Note] = []string{fmt.Sprintf("\"New password! Same as the %s.\"", pet.kind)}
	j.Things[Photo] = append(append([]string{}, pet.art...), "", "The name tag says "+strings.ToUpper(name)+".")

	var files []*File
	num := 1000 + r.Intn(8000)
	nums := shuffled(r, num, num+1+r.Intn(4), num+5+r.Intn(4))
	for i, s := range scene[:3] {
		files = append(files, &File{
			Name:   fmt.Sprintf("img_%d.jpg", nums[i]),
			Text:   []string{s[1]},
			Target: i == 0,
		})
	}
	target := files[0].Name
	files = append(files, &File{Name: "todo.txt", Text: []string{"1. feed " + pet.kind, "2. show everyone the photo"}})
	j.Hosts = shuffled(r,
		&Host{Name: host, Password: name, Files: shuffled(r, files...)},
		&Host{Name: who[1] + "-pc", Password: "swordfish9", Files: []*File{{Name: "secret.txt", Text: []string{"nice try"}}}},
		&Host{Name: "printer", Files: []*File{{Name: "status.txt", Text: []string{"PC LOAD LETTER"}}}})
	j.Clues = []string{name}
	j.Solution = []string{"look note", "look photo", "nmap", "ssh " + host, name, "ls", "cat " + target, "rm " + target, "history -c", "exit"}
	return j
}

func recipeJob(r *rand.Rand) *Job {
	who := shuffled(r, people...)
	chef := title(who[0])
	food := pick(r, []string{"chili", "gumbo", "salsa", "ramen", "curry"})
	event := pick(r, []string{"picnic", "bingo", "disco", "yoga", "karate"})
	day := 10 + r.Intn(19)
	pass := fmt.Sprintf("%s%d", event, day)
	lobby, vault := pick(r, []string{"lobby-pc", "front-desk", "kiosk"}), pick(r, []string{"vault", "kitchen-server", "safe-box"})

	j := &Job{
		Title: "THE RECIPE",
		Verb:  "copy",
		Time:  115,
		Goal:  fmt.Sprintf("copy the real %s recipe from %s", food, vault),
		Brief: []string{
			fmt.Sprintf("%s wins the %s cook-off every year.", chef, food),
			"This year, you want the recipe.",
			"",
			"It's somewhere on " + vault + ".",
			"Copy the real one, not a fake.",
		},
		Tip: []string{"\"Check the mail on " + lobby + ".", "Nobody ever locks that thing.\""},
	}
	dressDesk(r, j)
	j.Marked = true
	j.Things[Calendar] = []string{"One day is circled in red:", "", fmt.Sprintf("%s NIGHT, the %dth", strings.ToUpper(event), day)}
	if day%10 == 1 && day != 11 {
		j.Things[Calendar][2] = fmt.Sprintf("%s NIGHT, the %dst", strings.ToUpper(event), day)
	} else if day%10 == 2 && day != 12 {
		j.Things[Calendar][2] = fmt.Sprintf("%s NIGHT, the %dnd", strings.ToUpper(event), day)
	} else if day%10 == 3 && day != 13 {
		j.Things[Calendar][2] = fmt.Sprintf("%s NIGHT, the %drd", strings.ToUpper(event), day)
	}
	j.Things[Note] = []string{"\"If I forget the " + vault + " password,", "I mailed it to " + lobby + ".\""}

	vers := shuffled(r, "v1", "v2", "v3")
	target := food + "_" + vers[0] + ".txt"
	j.Hosts = shuffled(r,
		&Host{Name: lobby, Files: shuffled(r,
			&File{Name: "mail.txt", Text: []string{
				"To: self", "The " + vault + " password is the", "event circled on my calendar plus", "the day. No space. Like: party07"}},
			&File{Name: "visitors.txt", Text: []string{"9:15  a pigeon", "9:40  the same pigeon"}})},
		&Host{Name: vault, Password: pass, Files: shuffled(r,
			&File{Name: target, Target: true, Text: []string{"The REAL one. Secret ingredient:", "a square of dark chocolate."}},
			&File{Name: food + "_" + vers[1] + ".txt", Text: []string{"FAKE one, for snoops. Step one:", "add a cup of toothpaste."}},
			&File{Name: food + "_" + vers[2] + ".txt", Text: []string{"FAKE one, for snoops. Serve frozen,", "with a side of gravel."}})},
		&Host{Name: who[1] + "-pc", Password: "hunter2000", Files: nil})
	j.Clues = []string{event, fmt.Sprint(day)}
	j.Solution = []string{"look note", "nmap", "ssh " + lobby, "ls", "cat mail.txt", "history -c", "look calendar",
		"ssh " + vault, pass, "ls", "cat " + target, "scp " + target, "history -c", "exit"}
	return j
}

func emailJob(r *rand.Rand) *Job {
	who := shuffled(r, people...)
	boss := title(who[0])
	a, b := 10+r.Intn(90), 10+r.Intn(90)
	pin := fmt.Sprintf("%d%d", a, b)
	server := pick(r, []string{"mail-server", "postbox", "outbox"})
	oops := pick(r, []string{"My boss smells like soup.", "I have never read a memo.", "I broke the copier. Twice."})

	j := &Job{
		Title: "THE EMAIL",
		Verb:  "delete",
		Time:  120,
		Goal:  "delete your email to everyone from " + server,
		Brief: []string{
			"You just hit \"reply all\".",
			"Your email is stuck in the queue, for now.",
			"",
			boss + " runs " + server + ", and this is " + boss + "'s desk.",
			"Delete your email before it goes out.",
		},
		Tip: []string{"\"The PIN's four numbers. The cup has", "the first two, the drawer the rest.\""},
	}
	dressDesk(r, j)
	j.Things[Note] = []string{"\"" + server + " PIN: first half on my mug,", "second half in the drawer.\""}
	j.Things[Mug] = []string{"The mug says:", "", fmt.Sprintf("WORLD'S No. %d BOSS", a)}
	j.Things[Drawer] = []string{"In the drawer:", "", "a stale cracker", fmt.Sprintf("a raffle ticket, number %d", b), "11 paper clips"}

	num := 100 + r.Intn(800)
	ids := shuffled(r, num, num+1, num+2, num+3)
	msg := func(i int, from, to, text string, target bool) *File {
		return &File{Name: fmt.Sprintf("msg_%d.eml", ids[i]), Target: target, Text: []string{"From: " + from, "To:   " + to, text}}
	}
	target := fmt.Sprintf("msg_%d.eml", ids[0])
	j.Hosts = shuffled(r,
		&Host{Name: server, Password: pin, Files: shuffled(r,
			msg(0, "you", "EVERYONE", oops, true),
			msg(1, "you", who[1], "Lunch at noon?", false),
			msg(2, who[1], "EVERYONE", "There is cake in the kitchen.", false),
			msg(3, who[2], who[1], "The cake is gone.", false))},
		&Host{Name: "thermostat", Files: []*File{{Name: "temp.txt", Text: []string{"Set to: argue about it"}}}},
		&Host{Name: who[2] + "-pc", Password: "letmein77", Files: nil})
	j.Clues = []string{fmt.Sprint(a), fmt.Sprint(b)}
	j.Solution = []string{"look note", "look mug", "look drawer", "nmap", "ssh " + server, pin, "ls", "cat " + target, "rm " + target, "history -c", "exit"}
	return j
}
