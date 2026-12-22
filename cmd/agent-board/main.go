package main

import (
	"bufio"
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"os"
	"runtime/debug"
	"sort"
	"strings"

	"github.com/IrishBruse/agent-board/internal/app"
	"github.com/IrishBruse/agent-board/internal/command"
)

//go:embed skills
var skillFS embed.FS

//go:embed referencedoc/cli.md
var cliReference []byte

func main() {
	args := os.Args[1:]
	if len(args) >= 1 && args[0] == "skills" {
		if err := runSkills(args[1:]); err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(args) >= 1 && args[0] == "version" {
		fmt.Println(versionLine())
		return
	}
	// Sync resolves the git project from the caller directory and uses the
	// per-project XDG sync dir. Do not forward it into a running desktop process.
	if len(args) >= 1 && args[0] == "sync" {
		if err := command.Run(args, nil, os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(args) >= 1 && args[0] == "tickets" {
		if err := app.RunTickets(args[1:]); err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(args) > 0 {
		if err := app.RunCLI(args); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func versionLine() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			if s.Key == "vcs.revision" && len(s.Value) >= 7 {
				return fmt.Sprintf("agent-board %s (%s)", info.Main.Version, s.Value[:7])
			}
		}
		if info.Main.Version != "" && info.Main.Version != "(devel)" {
			return "agent-board " + info.Main.Version
		}
	}
	return "agent-board (devel)"
}

type skill struct {
	name, description string
	text              []byte
}

func loadSkills() ([]skill, error) {
	dirs, err := fs.ReadDir(skillFS, "skills")
	if err != nil {
		return nil, err
	}
	var list []skill
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		text, err := skillFS.ReadFile("skills/" + d.Name() + "/SKILL.md")
		if err != nil {
			return nil, err
		}
		list = append(list, skill{
			name:        d.Name(),
			description: frontMatter(text, "description"),
			text:        text,
		})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].name < list[j].name })
	return list, nil
}

func frontMatter(text []byte, key string) string {
	s := bufio.NewScanner(bytes.NewReader(text))
	if !s.Scan() || s.Text() != "---" {
		return ""
	}
	for s.Scan() && s.Text() != "---" {
		if k, v, ok := strings.Cut(s.Text(), ":"); ok && strings.TrimSpace(k) == key {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func runSkills(args []string) error {
	switch {
	case len(args) > 0 && args[0] == "install":
		return runInstallSkills(args[1:])
	case len(args) == 0 || args[0] == "list":
		if len(args) > 1 {
			return fmt.Errorf("usage: agent-board skills [list|get <name>|get reference|install]")
		}
		list, err := loadSkills()
		if err != nil {
			return err
		}
		fmt.Printf("%s guides for agents. Print one with: agent-board skills get <name>\n", versionLine())
		for _, s := range list {
			fmt.Printf("\n%s\n  %s\n", s.name, s.description)
		}
		fmt.Printf("\nreference\n  Command reference from docs/cli.md in the repository\n")
		return nil
	case args[0] == "get" && len(args) == 2 && args[1] == "reference":
		_, err := os.Stdout.Write(cliReference)
		return err
	case args[0] == "get" && len(args) == 2:
		list, err := loadSkills()
		if err != nil {
			return err
		}
		for _, s := range list {
			if s.name == args[1] {
				_, err := os.Stdout.Write(s.text)
				return err
			}
		}
		names := []string{"reference"}
		for _, s := range list {
			names = append(names, s.name)
		}
		return fmt.Errorf("no guide %q: there are %s", args[1], strings.Join(names, ", "))
	default:
		return fmt.Errorf("usage: agent-board skills [list|get <name>|get reference|install]")
	}
}
