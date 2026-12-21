package main

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
)

const appVersion = "0.2.0"

func usage(w *os.File) {
	fmt.Fprintf(w, `dt — DocxTerminal %s

  dt                 TUI
  dt list            list docs
  dt show  NAME      print markdown
  dt add   NAME      create + open editor
  dt edit  NAME      open editor
  dt delete NAME     delete

  dt version         print version
  dt help            show this help

Storage: ~/.docxterminal/*.md
Editor:  $EDITOR, else vim/nano
`, appVersion)
}

func main() {
	args := os.Args[1:]

	if len(args) > 0 {
		switch args[0] {
		case "-h", "--help", "help":
			usage(os.Stdout)
			return
		case "-v", "--version", "version":
			fmt.Println("dt", appVersion)
			return
		}
	}

	s, err := OpenStore()
	if err != nil {
		die(err)
	}

	if len(args) == 0 {
		if err := runTUI(s); err != nil {
			die(err)
		}
		return
	}

	switch args[0] {
	case "list", "ls":
		if err := listDocs(s); err != nil {
			die(err)
		}
	case "show", "cat":
		need(args, 1)
		body, err := s.Read(args[1])
		if err != nil {
			die(err)
		}
		fmt.Print(body)
		if !strings.HasSuffix(body, "\n") {
			fmt.Println()
		}
	case "add":
		need(args, 1)
		if err := s.Create(args[1]); err != nil {
			die(err)
		}
		p, _ := s.FilePath(args[1])
		if err := runEditor(p); err != nil {
			die(err)
		}
	case "edit":
		need(args, 1)
		if !s.Exists(args[1]) {
			die(fmt.Errorf("%s: not found", args[1]))
		}
		p, _ := s.FilePath(args[1])
		if err := runEditor(p); err != nil {
			die(err)
		}
	case "delete", "rm":
		need(args, 1)
		if err := s.Delete(args[1]); err != nil {
			die(err)
		}
		fmt.Println("deleted", args[1])
	default:
		usage(os.Stderr)
		os.Exit(2)
	}
}

func listDocs(s *Store) error {
	names, err := s.List()
	if err != nil {
		return err
	}
	if len(names) == 0 {
		fmt.Println("no documents yet — dt add NAME")
		return nil
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	for _, n := range names {
		in, err := s.Info(n)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%s\t%s\t%s\n", in.Name, humanSize(in.Size), emptyDash(in.Title))
	}
	return w.Flush()
}

func humanSize(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%dB", n)
	}
	return fmt.Sprintf("%.1fK", float64(n)/1024)
}

func emptyDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func need(args []string, n int) {
	if len(args) < n+1 {
		usage(os.Stderr)
		os.Exit(2)
	}
}

func die(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
