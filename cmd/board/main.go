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
	if len(os.Args) >= 2 && os.Args[1] == "skills" {
		if err := runSkills(os.Args[2:]); err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(os.Args) >= 2 && os.Args[1] == "version" {
		fmt.Println(versionLine())
		return
	}
	// Sync reads .agent-board in the caller's directory. Do not forward it
	// into a running desktop process, which has a different working directory.
	if len(os.Args) >= 2 && os.Args[1] == "sync" {
		if err := command.Run(os.Args[1:], nil, os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := app.RunCLI(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func versionLine() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			if s.Key == "vcs.revision" && len(s.Value) >= 7 {
				return fmt.Sprintf("board %s (%s)", info.Main.Version, s.Value[:7])
			}
		}
		if info.Main.Version != "" && info.Main.Version != "(devel)" {
			return "board " + info.Main.Version
		}
	}
	return "board (devel)"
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
	case len(args) == 0 || args[0] == "list":
		if len(args) > 1 {
			return fmt.Errorf("usage: board skills [list|get <name>|get reference]")
		}
		list, err := loadSkills()
		if err != nil {
			return err
		}
		fmt.Printf("%s guides for agents. Print one with: board skills get <name>\n", versionLine())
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
		return fmt.Errorf("usage: board skills [list|get <name>|get reference]")
	}
}