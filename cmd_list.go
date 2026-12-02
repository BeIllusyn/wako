package main

import (
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"golang.org/x/term"
)

func cmdList(args []string) error {
	all := false
	for _, arg := range args {
		switch arg {
		case "-a", "--all":
			all = true
		default:
			return fmt.Errorf("unknown flag %q (usage: wako list [-a])", arg)
		}
	}

	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	names := cfg.Names()
	if len(names) == 0 {
		fmt.Println("no services registered yet (add one with 'wako add <name> <command>')")
		return nil
	}

	if !all {
		for _, name := range names {
			fmt.Println(name)
		}
		return nil
	}

	width := stdoutWidth()
	for i, name := range names {
		if i > 0 {
			fmt.Println()
		}
		svc := cfg.Services[name]
		fmt.Println(name)
		printDetail("command", svc.Command, width)
		printDetail("dir", abbreviateHome(svc.Dir), width)
	}
	return nil
}

const (
	detailIndent     = "   "
	detailLabelWidth = len("command") + 2
)

// printDetail prints one "label value" line with the value aligned under a
// fixed column. Values longer than the terminal are wrapped there instead of
// stretching the whole output to the width of the longest command.
func printDetail(label, value string, width int) {
	contentWidth := 0 // 0 disables wrapping when stdout has no known width
	if width > 0 {
		contentWidth = width - len(detailIndent) - detailLabelWidth
		if contentWidth < 1 {
			contentWidth = 1
		}
	}

	lines := wrapText(value, contentWidth)
	fmt.Printf("%s%-*s%s\n", detailIndent, detailLabelWidth, label, lines[0])
	for _, line := range lines[1:] {
		fmt.Println(strings.Repeat(" ", len(detailIndent)+detailLabelWidth) + line)
	}
}

// wrapText splits s into lines of at most width runes, breaking at spaces
// where possible. width <= 0 returns s unchanged.
func wrapText(s string, width int) []string {
	if width <= 0 || utf8.RuneCountInString(s) <= width {
		return []string{s}
	}

	lines := []string{}
	for utf8.RuneCountInString(s) > width {
		runes := []rune(s)
		cut := width
		for i := width; i > 0; i-- {
			if runes[i] == ' ' {
				cut = i
				break
			}
		}
		lines = append(lines, string(runes[:cut]))
		s = strings.TrimLeft(string(runes[cut:]), " ")
	}
	return append(lines, s)
}

// abbreviateHome replaces the home directory prefix with ~ so absolute paths
// take less room.
func abbreviateHome(dir string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return dir
	}
	if dir == home {
		return "~"
	}
	if strings.HasPrefix(dir, home+string(os.PathSeparator)) {
		return "~" + dir[len(home):]
	}
	return dir
}

// stdoutWidth reports the terminal width of stdout, or 0 when stdout is not a
// terminal (piped output keeps its lines unwrapped).
func stdoutWidth() int {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return 0
	}
	return width
}
