package main

import (
	"fmt"
	"iter"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"
)

type OptArg int
const (
	NoArg OptArg = iota
	RequiredArg
	OptionalArg
)


func Getopt(
	progname string,
	argv []string,
	shortOptstring string,
	longOptstring string,
	positional *[]string,
) iter.Seq2[any, string] {
	short := map[rune]OptArg{}
	long := map[string]OptArg{}


	parseShortOptString(shortOptstring, short)
	parseLongOptString(longOptstring, long)

	return func(yield func(any, string) bool) {
		*positional = []string{}

		for len(argv) > 0 {

			// End of options
			if argv[0] == "--" {
				*positional = append(*positional, argv[1:]...)
				return
			}

			switch {
			// Parse long option
			case strings.HasPrefix(argv[0], "--"):
				name := argv[0][2:]
				var arg string

				// Get value passed using equal sign
				hasValue := false
				if i := strings.IndexRune(name, '='); i >= 0 {
					hasValue = true
					arg = name[i+1:]
					name = name[:i]
				}

				// Find number of argument and check if option even exists
				args, ok := long[name]
				if !ok {
					fmt.Printf("%s: unrecognized option '--%s'\n",
						progname, name)
					os.Exit(1)
				}

				switch args {
				case NoArg:
					if hasValue {
						fmt.Printf("%s: option '--%s' doesn't allow an argument\n",
							progname, name)
						os.Exit(1)
					}

					argv = argv[1:]
					if !yield(name, "") { return }
				case OptionalArg:
					argv = argv[1:]
					if !yield(name, arg) { return }
				case RequiredArg:
					argv = argv[1:]
					if !hasValue {
						if len(argv) == 0 {
							fmt.Printf("%s: option '--%s' requires an argument\n",
								progname, name)
							os.Exit(1)
						}

						arg = argv[0]
						argv = argv[1:]
					}
					if !yield(name, arg) { return }
				}

			// Parse short option
			case strings.HasPrefix(argv[0], "-"):

				rest := argv[0][1:]
				argv = argv[1:]

				short_loop:
				for len(rest) > 0 {
					// Take first rune
					name, w := utf8.DecodeRune([]byte(rest))
					rest = rest[w:]

					// Find number of arguments and check if option even exists
					args, ok := short[name]
					if !ok {
						fmt.Printf("%s: unrecognized option '-%c'",
							progname, name)
						os.Exit(1)
					}

					switch args {
					case NoArg:
						if !yield(name, "") { return }
					case OptionalArg:
						if !yield(name, rest) { return }
						break short_loop
					case RequiredArg:
						if rest != "" {
							if !yield(name, rest) { return }
							break short_loop
						}

						if len(argv) == 0 {
							fmt.Printf("%s: option '-%c' requires an argument",
								progname, name)
							os.Exit(1)
						}

						arg := argv[0]
						argv = argv[1:]

						if !yield(name, arg) { return }
						break short_loop
					}
				}
			default:
				// Parse positional
				*positional = append(*positional, argv[0])
				argv = argv[1:]
			}
		}
	}
}

func parseShortOptString(short string, optmap map[rune]OptArg) {
	var w int
	for i := 0; i < len(short); {
		var name rune
		name, w = utf8.DecodeRune([]byte(short[i:]))
		i += w
		if !unicode.IsLetter(name) {
			panic("Not a letter")
		}

		arg := NoArg
		switch {
		case strings.HasPrefix(short[i:], "::"):
			i += 2
			arg = OptionalArg
		case strings.HasPrefix(short[i:], ":"):
			i += 1
			arg = RequiredArg
		}

		optmap[name] = arg
	}
}

func parseLongOptString(long string, optmap map[string]OptArg) {
	start := 0
	pos := 0
	for pos < len(long) {
		// Parse name
		c, w := utf8.DecodeRune([]byte(long[pos:]))
		pos += w
		if isLongoptName(c) {
			continue
		}

		pos -= w // Backup
		name := long[start:pos]

		// Check if option takes an argument
		arg := NoArg
		switch {
		case strings.HasPrefix(long[pos:], "::"):
			arg = OptionalArg
			pos += 2
		case strings.HasPrefix(long[pos:], ":")	:
			arg = RequiredArg
			pos += 1
		}

		// All long options except the last end with a comma
		if !strings.HasPrefix(long[pos:], ",") && pos < len(long) {
			panic(fmt.Sprintf("Failed to parse long optstring. " + 
				"Unexpected character at offset %d",
				pos))
		}

		pos += 1
		start = pos
		optmap[name] = arg
	}

	if start < len(long) {
		name := long[start:]
		optmap[name] = NoArg
	}
}

func isLongoptName(c rune) bool {
	return unicode.IsLetter(c) || c == '-' || c == '_'
}
