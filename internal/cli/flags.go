package cli

import "flag"

type Config struct {
	Pattern    string
	File       string
	IgnoreCase bool
}

func Parse() Config {
	ignoreCase := flag.Bool("i", false, "Ignore case")
	flag.Parse()
	args := flag.Args()
	return Config{
		Pattern:    args[0],
		File:       args[1],
		IgnoreCase: *ignoreCase,
	}
}
