package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"astrolaunch/src/launch"

	"github.com/alecthomas/kong"
)

var (
	BUILDTAGS      string
	appName        = "astrolaunch"
	appDescription = "launch commands at sun rise, sun dawn or other astro related times"
	appMainversion = "0.1"
)

// defaultLogFile is the log destination used when --log-file is not supplied.
const defaultLogFile = "/dev/stdout"

// cliOptions holds the parsed command line. LogFile is a pointer so an absent
// flag stays nil instead of being filled with a default: the logger and the log
// routing need to tell "user asked for this destination" from "nothing given".
// kong applies default tags to pointers as well, which is why the default lives
// in defaultLogFile instead of a tag.
type cliOptions struct {
	Action   string  `kong:"-"`
	LogFile  *string `help:"log file, defaults to /dev/stdout"`
	LogLevel string  `help:"log level" default:"info" enum:"trace,debug,info,warn,error,fatal"`
	LogColor string  `help:"when to use colors: auto, always, never" default:"auto" enum:"auto,always,never"`
	LogJSON  bool    `help:"enable json log, instead of text one"`
	DryRun   bool    `help:"dry run, do not execute child commands" short:"n"`
	Calc     struct {
		Date     string   `help:"print astro calculation for a certain date, format: YYYYMMDD" short:"d"`
		Range    int      `help:"range of days, astro calculation for multiple days" short:"r"`
		Event    []string `help:"astro event or source to print, repeatable (default: all available events)" short:"e"`
		Location string   `help:"location as lat:lon; defaults to the system timezone" short:"l"`
		Graph    bool     `help:"print a graph of the event times over each day" short:"g" xor:"output"`
		Table    bool     `help:"print a table of events sorted by time" short:"t" xor:"output"`
	} `cmd:"" help:"print astro calculation for a certain date"`

	Exec struct {
		Cmd         []string `help:"command line to run; quote the whole command and repeat --cmd for multiple operations" short:"x" sep:"none"`
		Event       []string `help:"astro event or source at which exec should trigger, repeat for multiple events (required)" short:"e"`
		Location    string   `help:"location as lat:lon; defaults to the system timezone" short:"l"`
		Pre         string   `help:"pre range" short:"p" default:"2m"`
		Post        string   `help:"post range" short:"q" default:"5m"`
		Wait        bool     `help:"wait until the astro event window is reached" short:"w"`
		Max         string   `help:"maximum time to wait with -w" default:"6h"`
		ExecTimeout string   `help:"timeout for each executed command" short:"t" default:"${execTimeout}"`
		Force       bool     `help:"run commands even if the event condition does not match" short:"f"`
	} `cmd:"" help:"execute given commands, if event trigger matches, exit if not"`

	List struct {
		Location string `help:"location as lat:lon; defaults to the system timezone" short:"l"`
	} `cmd:"" help:"list available astro events"`

	Version struct{} `cmd:"" help:"display version"`
}

var cli cliOptions

// logFile returns the effective log destination.
func (c cliOptions) logFile() string {
	if c.LogFile == nil {
		return defaultLogFile
	}
	return *c.LogFile
}

// kongOptions returns the parser configuration shared by the CLI and its
// tests, including the interpolated value for the exec timeout default.
func kongOptions() []kong.Option {
	return []kong.Option{
		kong.Name(appName),
		kong.Description(appDescription),
		kong.UsageOnError(),
		kong.Vars{"execTimeout": launch.DefaultExecTimeout.String()},
		kong.ConfigureHelp(kong.HelpOptions{
			Compact: true,
			Summary: true,
		}),
	}
}

func parseArgs() {
	ctx := kong.Parse(&cli, kongOptions()...)
	cli.Action = strings.Split(ctx.Command(), " ")[0]
	if cli.Action == "version" {
		printBuildTags(BUILDTAGS)
		os.Exit(0)
	}
}

func printBuildTags(buildtags string) {
	regexp, _ := regexp.Compile(`({|}|,)`)
	s := regexp.ReplaceAllString(buildtags, "\n")
	s = strings.Replace(s, "_subversion: ", "Version: "+appMainversion+".", -1)
	fmt.Printf("%s\n", s)
}
