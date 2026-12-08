# Astrolaunch ![build](https://github.com/triole/astrolaunch/actions/workflows/build.yaml/badge.svg) ![test](https://github.com/triole/astrolaunch/actions/workflows/test.yaml/badge.svg)

## Synopsis

Astrolaunch runs commands based on the position of the sun (and moon). It compares the current time with the astro events calculated for the configured location. When the current time falls within an event's configured range, the operation's commands are executed.

The astro data currently available is listed below.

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
    "rise": "2024-06-01T00:33:58.911536519Z",
    "set": "2024-06-01T13:06:45.558685216Z"
  },
  "day": {
    "length": 59391240039680,
    "length_hr": "16h 29m"
  }
}
```

## How to

Besides your `location`, the operations to run are configured in a configuration file. An operation has four attributes.

| entry | explanation                                                     |
|-------|-----------------------------------------------------------------|
| name  | operation name used in the logs                                 |
| at    | astro event that triggers the operation                         |
| range | window around the event: the `pre` and `post` durations         |
| exec  | list of commands to execute                                     |

In the configuration file, `exec` and `at` are required. An operation whose `at` selector is invalid, or whose event is unavailable for the current date and location, does not run and makes the invocation exit nonzero. Invalid `pre`/`post` duration strings are also configuration errors and exit nonzero. If `pre` or `post` is omitted for an operation, the corresponding value from `default_range` is used.

### At

`at` is a selector into the astro data above; the source must be `sun` or `moon`. Run `astrolaunch list` to print the available event keys. Examples: `sun.dawn`, `sun.rise`, `sun.rise_end`, `sun.set`, `sun.set_start`, `sun.nadir`, `moon.rise`, `moon.set`.

### Range

`range` has two durations: `pre` is how long before the event an operation may run, `post` is how long after it may still run. If astrolaunch starts two minutes before `sun.dusk`, an operation at `sun.dusk` runs only when `pre` is at least two minutes. With `post` set, the operation also runs during that time after the event. Values are duration strings such as `1h`, `30m`, or `120s`.

For `exec`, `-p/--pre` and `-q/--post` set the window (defaults: `2m` and `5m`) and `-w/--wait` waits until the event window is reached instead of exiting immediately. Repeat `-e/--event` to give several events; the command runs once when any of those event windows matches.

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

`operations_dir` is the directory scanned for operation files. It may be omitted when operations are defined inline in the main config. Config files are expanded as Go templates first; `{{.SELFDIR}}` (or `{{.CONFDIR}}`) is the directory containing the main config file. `default_range` supplies `pre` and `post` for operations that omit them.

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

`astrolaunch ops -f test` limits the run to operation files whose names match the regex filter. Each entry in `exec` is one argv list and is run without a shell. `ops` exits nonzero when no operations are loaded after applying the filter.

Operations can also be defined inline in the main config under `operations:`. When `operations_dir` is empty, `ops` runs only those inline operations.

## Usage examples

```go mdox-exec="tail -n+3 example/usage.sh"
# calc diff and print
astrolaunch calc -d 20241112
astrolaunch calc -d 20241112 -r 3

# execute commands given as cli args; repeat --cmd for multiple operations
astrolaunch exec -e sun.dawn -p 1m -q 2h --cmd 'ls -la /tmp'
astrolaunch exec --log-level debug --log-json -w --max 2h -e sun.dawn -p 1m -q 1m --cmd 'ls -la /tmp'
astrolaunch exec -e sun.dawn -p 1m -q 2h --cmd 'date' --cmd 'echo "this is dawn"'
astrolaunch exec -e sun.dawn -e sun.dusk -p 1m -q 2h --cmd 'echo "dawn or dusk"'

# override the config location for one run (skips config loading)
astrolaunch exec -l 55.520006:13.404954 -e sun.dawn -p 1m -q 2h --cmd 'date'

# process config file and run operations defined in there
astrolaunch ops -f test

# list available astro event keys
astrolaunch list
```

`-w` makes `exec` wait until the event window is reached; `--max` (default `6h`) limits the wait. While waiting, astro data is recalculated as time advances, so a wait can continue across midnight; make sure `--max` covers the full wait. Without `-w`, `exec` exits without running the commands when the window does not match. Each child command is limited by `--exec-timeout` (default `120s`).

`exec` takes commands as `--cmd` values. Repeat `--cmd` to run multiple commands as separate operations at the same events. Each value is split into argv as follows: single and double quotes group arguments; outside quotes a backslash escapes whitespace, a quote, or another backslash; inside double quotes it escapes `\"` and `\\`; other backslashes are literal. Astrolaunch does not expand variables or globs and does not run a shell, so `;`, `|`, and `&&` are ordinary arguments. Use `--cmd 'sh -c "..."'` when you need shell features. Quote the whole command so its arguments are not parsed as astrolaunch flags.

Repeating `--cmd` creates separate operations. To run several commands inside one operation, use an operations file with an `exec` list. `exec` runs only the commands given with `--cmd`; use `ops` for configured operations. `exec` no longer accepts a positional command: `astrolaunch exec ... date` becomes `astrolaunch exec ... --cmd date`.

`-l lat:lon` supplies the location and makes `exec` skip config loading, so `exec` can run without a config file. `-e/--event` is required; repeat it for multiple events. Events that have no time for the current date and location are ignored when another selector resolves. If none resolve, `exec` exits nonzero without `-w`; with `-w` it keeps waiting until one becomes available or `--max` expires.

`--log-json` applies to astrolaunch's own log records only. Output produced by the child command is not converted to JSON. When JSON records go to stdout, child output is written to stderr instead, so every line on stdout stays valid JSON.

For `calc` and `list`, stdout is reserved for command output. When the default stdout log destination is in effect, their log records are written to stderr instead; an explicit `--log-file` other than stdout is still honored.

Log levels are severity thresholds: `--log-level info` (the default) shows info, warnings, and errors; `warn` drops info records; `error` shows only errors and fatals; `fatal` shows only fatal records. `trace` adds trace records below `debug`.
Notices about the logger's own failures (write and close) always go to stderr, even with `--log-file`, and are not filtered by `--log-level`.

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
      --log-level="info"          log level
      --log-color="auto"          when to use colors: auto, always, never
      --log-json                  enable json log, instead of text one
  -n, --dry-run                   dry run, just print operations that would run
  -t, --exec-timeout="120s"       timeout for each executed command

Commands:
  calc       print astro calculation for a certain date
  exec       execute given commands, if event trigger matches, exit if not
  ops        load operations specified in config file and execute them or not
  list       list available astro events
  version    display version

Run "astrolaunch <command> --help" for more information on a command.
```
