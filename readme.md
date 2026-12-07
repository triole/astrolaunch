# Astrolaunch ![build](https://github.com/triole/astrolaunch/actions/workflows/build.yaml/badge.svg) ![test](https://github.com/triole/astrolaunch/actions/workflows/test.yaml/badge.svg)

## Synopsis

Astrolaunch is able to run commands based on the position of the sun. It compares the time at which is is run with the events in the configured operations. If the run time equals the event considering the given range, the commands are run. It enables you to run stuff based on the sun's position so to say.

Astrolaunch may get other event data in the future. For data listed below are available.

```go mdox-exec="r calc -d 20240601"
{
  "time": {
    "time": "2024-06-01T00:00:00Z"
  },
  "location": {
    "lat": 52.5200066,
    "lon": 13.404954
  },
  "sun": {
    "dawn": "2024-06-01T04:03:10.163053568+02:00",
    "dusk": "2024-06-01T22:08:15.888291328+02:00",
    "golden_hour": "2024-06-01T20:26:13.681104128+02:00",
    "golden_hour_end": "2024-06-01T05:45:12.370240768+02:00",
    "nadir": "2024-06-01T01:05:43.025672448+02:00",
    "nautical_dawn": "2024-06-01T02:49:58.605823488+02:00",
    "nautical_dusk": "2024-06-01T23:21:27.445521152+02:00",
    "night": "0001-01-01T00:53:28+00:53",
    "night_end": "0001-01-01T00:53:28+00:53",
    "rise": "2024-06-01T04:50:47.40565248+02:00",
    "rise_end": "2024-06-01T04:55:18.451255552+02:00",
    "set": "2024-06-01T21:20:38.64569216+02:00",
    "set_start": "2024-06-01T21:16:07.600089344+02:00",
    "solar_noon": "2024-06-01T13:05:43.025672448+02:00"
  },
  "moon": {
    "rise": "2024-06-01T00:00:00Z",
    "set": "2024-06-01T13:00:00Z"
  },
  "day": {
    "length": 59391240039680,
    "length_hr": "16h 29m"
  }
}
```

## How to

Besides from your `location` the `operations` that you would like to run are configured in a configuration file. Every `operation` has four attributes.

| entry | explanation                                                |
|-------|------------------------------------------------------------|
| name  | operation name that will occur the logs                    |
| at    | event at which the operation should be run                 |
| range | time span in which the event is considered to be happening |
| exec  | list of commands to execute                                |

### At

Basically works like a JSON selector referring to the astro data available. See above or run `astrolaunch -a` to see this set of data. Examples: sun.dawn, sun.rise, sun.rise_end, sun.set, sun.set_start, sun.nadir etc.

### Range

Let's say astrolaunch is run two minutes before `sun.dusk`. Only if `range` is at least these two minutes, operations that should run at `sun.dusk` will be executed. Range only accounts to the time before. If an event is over, nothing will be run. Use a string to define a time range. Examples: 1h, 30m, 120s etc.

## Configurations

## Main config

```go mdox-exec="tail -n+2 example/conf.yaml"
operations_dir: "{{.SELFDIR}}/operations"

location:
  lat: 51.50808063275697
  lon: -0.12806528535354245

default_range:
  pre: 2m
  post: 10m
```

`location` is optional. If it is missing, or if both values are zero, astrolaunch derives a location from the system timezone using `/usr/share/zoneinfo/zone.tab`, falling back to the current UTC offset when no zone table is available.

## Operations config

```go mdox-exec="tail -n+2 example/operations/test1.yaml"
name: test
at: sun.dawn
range:
  pre: 2m
  post: 4h
exec:
  - ["date"]
  - ["echo", "this is dawn"]
```

## Usage examples

```go mdox-exec="tail -n+3 example/usage.sh"
# calc diff and print
astrolaunch calc -d 20241112
astrolaunch calc -d 20241112 -r 3

# execute command given as cli arg
astrolaunch exec -a sun.dawn -p 1m -q 2h ls -la /tmp
astrolaunch exec --log-level debug --log-json -w -a sun.dawn -p 1m -q 1m ls -la /tmp

# override the config location for one run
astrolaunch exec -l 55.520006:13.404954 -a sun.dawn -p 1m -q 2h date

# process config file and run operations defined in there
astrolaunch ops -f test
```

`--log-json` applies to astrolaunch's own log records only. For `exec`, place it before the child command; flags after the command are passed through. Output produced by the child command is not converted to JSON. When JSON records go to stdout, child output is written to stderr instead, so every line on stdout stays valid JSON.

Log levels are severity thresholds: `--log-level info` (the default) shows info, warnings, and errors; `warn` drops info records; `error` shows only errors and fatals; `fatal` shows only fatal records. `trace` adds trace records below `debug`. `--log-max-bytes` rotates a log file once to `<file>.1` when the next record would exceed that size; `0` (the default) leaves it unlimited. Standard streams are never rotated.

Text colors default to `auto`: enabled only for terminals, disabled for files and pipes or when `NO_COLOR` is set. Use `--log-color=always` or `--log-color=never` to override.

## Help

```go mdox-exec="r -h"
Usage: astrolaunch <command> [flags]

launch commands at sun rise, sun dawn or other astro related times

Flags:
  -h, --help                      Show context-sensitive help.
  -c, --conf="/home/ole/.conf/astrolaunch/conf.yaml"
                                  path to config file
      --log-file="/dev/stdout"    log file
      --log-max-bytes=0           rotate the log file at this size in bytes,
                                  0 disables rotation
      --log-level="info"          log level
      --log-color="auto"          when to use colors: auto, always, never
      --log-json                  enable json log, instead of text one
  -n, --dry-run                   dry run, just print operations that would run

Commands:
  calc       print astro calculation for a certain date
  exec       execute given command, if event trigger matches, exit if not
  ops        load operations specified in config file and execute them or not
  list       list available astro events
  version    display version

Run "astrolaunch <command> --help" for more information on a command.
```
