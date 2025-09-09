package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	var positional []string
	separator := ":"

	for opt, arg := range Getopt("cleanpath", os.Args[1:],
		"vhs:",
		"version,help,separator:",
		&positional,
	) {
		switch opt {
		case 'h', "help":
			usage()
			os.Exit(0)
		case 'v', "version":
			fmt.Println("0.0.1")
			os.Exit(0)
		case 's', "separator":
			separator = arg	
		}
	}

	output := bufio.NewWriter(os.Stdout)
	covered := map[string]unit{}

	parts := []string{}
	for _, part := range positional {
		if len(part) > 0 {
			parts = append(parts, strings.Split(part, separator)...)
		}
	}

	for _, part := range parts {
		if _, ok := covered[part]; !ok {
			if len(covered) != 0 {
				fmt.Fprint(output, separator)
			}
			fmt.Fprint(output, part)
			covered[part] = unit{}
		}
	}
	fmt.Fprint(output, "\n")
	output.Flush()
}

type unit struct {}

func wrongUsage() {
	usage()
	os.Exit(1)
}

func usage() {
	fmt.Fprintln(os.Stdout, `Usage:
	cleanpath OPTIONS [--] PATH

Description:
	cleanpath removes duplicates from a colon separated list. Sourcing files
	like .bashrc, .zshrc, .profle is something you should be able to do
	multiple times, but it often creates duplicate path elements, not only in
	the PATH variable, but also in GOPATH,LUA_PATH,LD_LIBRARY_PATH, and other
	lists of paths

Options:
	-s, --separator SEPARATOR  Separator to use. Default: ':'
	-h, --help                 Show this help and exit
	-v, --version              Show version and exit

Shellscript Example:
	# Clean normal path and library path
	PATH="$(cleanpath -- "$PATH")"
	LD_LIBRARY_PATH="$(cleanpath -- "$LD_LIBRARY_PATH")"

	# Lua path is ';'-separated
	LUA_PATH="$(cleanpath -s';' -- "$LUA_PATH")"
	LUA_CPATH="$(cleanpath -s';' -- "$LUA_PATH")"

	# Prepend to path
	PATH="$(cleanpath -- ~/Scripts ~/.local/bin "$PATH")"`)
}
