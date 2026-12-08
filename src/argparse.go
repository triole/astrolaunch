package main

import (
	"fmt"
	"os"
	"os/user"
	"path"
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
	Conf            string `help:"path to config file" short:"c" default:"${configFile}"`
	LogFile         string `help:"log file" default:"/dev/stdout"`
	LogLevel        string `help:"log level" default:"info" enum:"trace,debug,info,warn,error,fatal"`
	LogColor        string `help:"when to use colors: auto, always, never" default:"auto" enum:"auto,always,never"`
	LogJSON         bool   `help:"enable json log, instead of text one"`
	DryRun          bool   `help:"dry run, just print operations that would run" short:"n"`
	ExecTimeout     string `help:"timeout for each executed command" short:"t" default:"120s"`

	Calc struct {
		Date  string `help:"print astro calculation for a certain date, format: YYYYMMDD" short:"d"`
		Range int    `help:"range of days, astro calculation for multiple days" short:"r"`
	} `cmd:"" help:"print astro calculation for a certain date"`

	Exec struct {
		Cmd      []string `help:"command line to run; quote the whole command and repeat --cmd for multiple operations" short:"x" sep:"none"`
		Event    []string `help:"astro event at which exec should trigger, repeat for multiple events (required)" short:"e"`
		Location string   `help:"location as lat:lon; when set, exec skips the config file; otherwise use the config location or the system timezone" short:"l"`
		Pre      string   `help:"pre range" short:"p" default:"2m"`
		Post     string   `help:"post range" short:"q" default:"5m"`
		Wait     bool     `help:"wait until the astro event window is reached" short:"w"`
		Max      string   `help:"maximum time to wait with -w" default:"6h"`
	} `cmd:"" help:"execute given commands, if event trigger matches, exit if not"`

	Ops struct {
		Filter string `help:"only execute operations whose conf files match the regex filter" short:"f" default:".*"`
	} `cmd:"" help:"load operations specified in config file and execute them or not"`

	List struct {
	} `cmd:"" help:"list available astro events"`

	Version struct{} `cmd:"" help:"display version"`
}

func parseArgs() {
	userdata := getUserdataMap()
	defaultConfigFolder := path.Join(userdata["home"], ".conf", appName)

	ctx := kong.Parse(&cli,
		kong.Name(appName),
		kong.Description(appDescription),
		kong.UsageOnError(),
		kong.ConfigureHelp(kong.HelpOptions{
			Compact: true,
			Summary: true,
		}),
		kong.Vars{
			"configFile": defaultConfigFolder + "/conf.yaml",
		},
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

var currentUser = user.Current

func getUserdataMap() map[string]string {
	m := make(map[string]string)
	if home := os.Getenv("HOME"); home != "" {
		m["home"] = home + "/"
	}
	current, err := currentUser()
	if err != nil || current == nil {
		return m
	}
	home := current.HomeDir
	if home == "" {
		home = os.Getenv("HOME")
	}
	if home != "" {
		m["home"] = home + "/"
	}
	m["user_id"] = current.Uid
	m["group_id"] = current.Gid
	m["username"] = current.Username
	m["name"] = current.Name
	return m
}
