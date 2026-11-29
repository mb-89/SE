package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"kern/v4/cli"
	sestart "se/components/start"
	"se/components/template"
)

// componentVerb is `se component add <name>`: an ad hoc component scaffolded under the ignored
// .se/components/ of a checkout (sestart.AddComponent, docs/applications.md "Ad hoc components").
var componentVerb = cli.Verb{
	Name: "component",
	Args: "add <name> [--root DIR] [--se DIR]",
	Doc:  "scaffold an ad hoc component under the checkout's ignored .se/components/ and place it in the overlay wiring",
	Lead: true,
	Exit: "0 scaffolded, 1 refused (the reason on stderr), 2 a usage error",
	Flags: func(fs *flag.FlagSet) {
		componentFlags(fs, new(string), new(string))
	},
	Run: func(c *cli.Call) int {
		if c.Lead != "add" {
			fmt.Fprintf(c.Stderr, "%s component: the command is add, not %q\n", c.Name, c.Lead)
			return 2
		}
		root, se := c.String("root"), c.String("se")
		name, err := oneName(c.Args(), &root, &se)
		if err != nil {
			fmt.Fprintf(c.Stderr, "%s component add: %v (usage: %s component %s)\n", c.Name, err, c.Name, c.Lead+" <name> [--root DIR] [--se DIR]")
			return 2
		}
		if root == "" {
			root = checkoutOf(".")
		}
		if root, err = filepath.Abs(root); err != nil {
			fmt.Fprintf(c.Stderr, "%s component add: %v\n", c.Name, err)
			return 2
		}
		if se == "" {
			se = ownSE(root)
		}
		if se == "" {
			fmt.Fprintf(c.Stderr, "se component add: %s is no SE checkout and places no se component: name SE's checkout with --se <se>\n", root)
			return 1
		}
		lines, err := sestart.AddComponent(context.Background(), se, root, name)
		if err != nil {
			fmt.Fprintf(c.Stderr, "se component add: %v\n", err)
			return 1
		}
		for _, line := range lines {
			fmt.Fprintln(c.Stdout, line)
		}
		return 0
	},
}

func componentFlags(fs *flag.FlagSet, root, se *string) {
	fs.StringVar(root, "root", "", "the checkout it is added to; default: the one holding the working directory")
	fs.StringVar(se, "se", "", "SE's checkout, whose code template it renders; default: the root where it is SE's, else its placed se component")
}

// oneName reads the one name after the lead, with the flags that may follow it.
func oneName(args []string, root, se *string) (string, error) {
	if len(args) == 0 {
		return "", fmt.Errorf("the name is missing")
	}
	name := args[0]
	fs := flag.NewFlagSet("component add", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	componentFlags(fs, new(string), new(string))
	if err := fs.Parse(args[1:]); err != nil {
		return "", err
	}
	if fs.NArg() > 0 {
		return "", fmt.Errorf("unexpected arguments %q", fs.Args())
	}
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "root":
			*root = f.Value.String()
		case "se":
			*se = f.Value.String()
		}
	})
	return name, nil
}

// checkoutOf is the checkout start is in: the nearest folder up that holds .git, else start itself.
func checkoutOf(start string) string {
	abs, err := filepath.Abs(start)
	if err != nil {
		return start
	}
	for dir := abs; ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return dir
		}
		if filepath.Dir(dir) == dir {
			return abs
		}
	}
}

// ownSE is the SE whose code template a scaffold in root renders: root itself where it holds SE's
// template, else the se component root places, "" for none.
func ownSE(root string) string {
	if _, err := os.Stat(filepath.Join(root, template.TemplatesFolder, sestart.AdhocTemplate+".md")); err == nil {
		return root
	}
	if dir, ok, err := template.ComponentDir(root, "se"); err == nil && ok {
		return dir
	}
	return ""
}
