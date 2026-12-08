package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/alecthomas/kong"
)

var (
	BUILDTAGS      string
	appName        = "astrolaunch"
	appDescription = "launch commands at sun rise, sun dawn or other astro related times"
	appMainversion = "0.1"
)

var cli struct {
	Action          string `kong:"-"`
	LogFileExplicit bool   `kong:"-"`
	LogFile         string `help:"log file" default:"/dev/stdout"`
	LogLevel        string `help:"log level" default:"info" enum:"trace,debug,info,warn,error,fatal"`
	LogColor        string `help:"when to use colors: auto, always, never" default:"auto" enum:"auto,always,never"`
	LogJSON         bool   `help:"enable json log, instead of text one"`
	DryRun          bool   `help:"dry run, do not execute child commands" short:"n"`
	ExecTimeout     string `help:"timeout for each executed command" short:"t" default:"120s"`

	Calc struct {
		Date     string `help:"print astro calculation for a certain date, format: YYYYMMDD" short:"d"`
		Range    int    `help:"range of days, astro calculation for multiple days" short:"r"`
		Location string `help:"location as lat:lon; defaults to the system timezone" short:"l"`
	} `cmd:"" help:"print astro calculation for a certain date"`

	Exec struct {
		Cmd      []string `help:"command line to run; quote the whole command and repeat --cmd for multiple operations" short:"x" sep:"none"`
		Event    []string `help:"astro event at which exec should trigger, repeat for multiple events (required)" short:"e"`
		Location string   `help:"location as lat:lon; defaults to the system timezone" short:"l"`
		Pre      string   `help:"pre range" short:"p" default:"2m"`
		Post     string   `help:"post range" short:"q" default:"5m"`
		Wait     bool     `help:"wait until the astro event window is reached" short:"w"`
		Max      string   `help:"maximum time to wait with -w" default:"6h"`
	} `cmd:"" help:"execute given commands, if event trigger matches, exit if not"`

	List struct {
		Location string `help:"location as lat:lon; defaults to the system timezone" short:"l"`
	} `cmd:"" help:"list available astro events"`

	Version struct{} `cmd:"" help:"display version"`
}

func parseArgs() {
	ctx := kong.Parse(&cli,
		kong.Name(appName),
		kong.Description(appDescription),
		kong.UsageOnError(),
		kong.ConfigureHelp(kong.HelpOptions{
			Compact: true,
			Summary: true,
		}),
	)
	_ = ctx.Run()
	// ctx.FatalIfErrorf(err)
	cli.Action = strings.Split(ctx.Command(), " ")[0]
	cli.LogFileExplicit = hasLogFileFlag(ctx.Args)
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
