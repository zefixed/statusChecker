package flagsReader

import (
	"github.com/spf13/pflag"
)

type Flags struct {
	Verbose bool
	URLs    []string
}

func NewFlags() *Flags {
	return &Flags{}
}

func (f *Flags) Read() {
	pflag.BoolVarP(&f.Verbose, "verbose", "v", false, "verbose output")
	pflag.Parse()

	f.URLs = pflag.Args()
}
