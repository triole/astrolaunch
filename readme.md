# Astrolaunch ![build](https://github.com/triole/astrolaunch/actions/workflows/build.yaml/badge.svg) ![test](https://github.com/triole/astrolaunch/actions/workflows/test.yaml/badge.svg)

## Synopsis

Astrolaunch runs commands based on the position of the sun (and moon). It compares the current time with the astro events calculated for a location supplied on the command line. When the current time falls within an event window, the command is executed.

The astro data currently available is listed below.

```go mdox-exec="r calc -l 52.5200066:13.404954 -d 20240601"
{
  "time": {
    "time": "2024-06-01T00:00:00Z"
  },
  "location": {
    "lat": 52.5200066,
    "lon": 13.404954
  },
  "sun": {
    "blue_hour": "2024-06-01T21:48:11.963660729+02:00",
    "blue_hour_end": "2024-06-01T04:21:47.735145104+02:00",
    "dawn": "2024-06-01T04:03:10.163053568+02:00",
    "dusk": "2024-06-01T22:08:15.888291328+02:00",
    "golden_hour": "2024-06-01T20:26:13.681104128+02:00",
    "golden_hour_end": "2024-06-01T05:45:12.370240768+02:00",
    "nadir": "2024-06-01T01:05:43.025672448+02:00",
    "nautical_dawn": "2024-06-01T02:49:58.605823488+02:00",
    "nautical_dusk": "2024-06-01T23:21:27.445521152+02:00",
    "rise": "2024-06-01T04:50:47.40565248+02:00",
    "rise_end": "2024-06-01T04:55:18.451255552+02:00",
    "set": "2024-06-01T21:20:38.64569216+02:00",
    "set_start": "2024-06-01T21:16:07.600089344+02:00",
    "solar_noon": "2024-06-01T13:05:43.025672448+02:00"
  },
  "moon": {
    "nadir": "2024-06-01T20:58:43.986360462+02:00",
    "rise": "2024-06-01T02:33:58.911536519+02:00",
    "set": "2024-06-01T15:06:45.558685216+02:00",
    "transit": "2024-06-01T08:46:24.127240105+02:00"
  },
  "season": {
    "aphelion": "2024-07-05T06:54:27.757320784+02:00",
    "autumn_equinox": "2024-09-22T14:44:47.145996093+02:00",
    "cross_quarter_autumn": "2024-11-07T00:21:02.438964843+02:00",
    "cross_quarter_spring": "2025-05-05T07:58:28.044433593+02:00",
    "cross_quarter_summer": "2024-08-07T02:10:18.640136718+02:00",
    "cross_quarter_winter": "2025-02-03T16:11:35.324707031+02:00",
    "equinox": "2024-09-22T14:44:47.145996093+02:00",
    "perihelion": "2025-01-04T15:47:04.533236625+02:00",
    "solstice": "2024-06-20T22:52:02.424316406+02:00",
    "spring_equinox": "2025-03-20T11:02:37.214355468+02:00",
    "summer_solstice": "2024-06-20T22:52:02.424316406+02:00",
    "winter_solstice": "2024-12-21T11:21:36.276855468+02:00"
  },
  "day": {
    "length": 59391240039680,
    "length_hr": "16h 29m"
  }
}
```

## How to

Astrolaunch does not use configuration files. Everything a run needs is supplied on the command line. A location is set with `-l lat:lon`; when it is omitted, astrolaunch derives a location from the system timezone using the system zone tables, falling back to latitude 0 and the standard UTC offset; that fallback is logged as a warning.

### Events

An event selector points into the astro data above; the source must be `sun`, `moon`, or `season`. Examples: `sun.dawn`, `sun.rise`, `sun.rise_end`, `sun.set`, `sun.set_start`, `sun.blue_hour`, `sun.blue_hour_end`, `sun.golden_hour`, `sun.nadir`, `moon.rise`, `moon.set`, `moon.transit`, `moon.nadir`, `season.equinox`, `season.solstice`, `season.spring_equinox`, `season.summer_solstice`, `season.autumn_equinox`, `season.winter_solstice`, `season.perihelion`, `season.aphelion`, `season.cross_quarter_spring`, `season.cross_quarter_summer`, `season.cross_quarter_autumn`, `season.cross_quarter_winter`.

Blue hour is the interval between -4 and -6 degrees of solar altitude. `sun.blue_hour` is its evening start (the sun falls through -4 degrees) and `sun.blue_hour_end` its morning end (the sun rises through -4 degrees); the other edges are `sun.dusk` and `sun.dawn`. `moon.transit` is the moon's highest altitude of the date and `moon.nadir` its lowest; unlike moonrise and moonset they also exist when the moon stays above or below the horizon all day.

The season selectors always report the next upcoming instance relative to the calculation time. `season.equinox` and `season.solstice` are the next of either kind; `season.spring_equinox`, `season.summer_solstice`, `season.autumn_equinox` and `season.winter_solstice` are the next specific cardinal point (northern-hemisphere naming, so the summer solstice is the June one). `season.cross_quarter_spring`, `season.cross_quarter_summer`, `season.cross_quarter_autumn` and `season.cross_quarter_winter` are the astronomical midpoints between them, at 45-degree steps, which fall a few days after the traditional fixed dates. `season.perihelion` and `season.aphelion` are Earth's closest and farthest points from the sun. All season events are global instants, independent of the date being calculated and of the location, and are therefore present in every calculation. With `-r`, each day reports the instance upcoming from that day.

Season instants are derived from a truncated VSOP87 solar model. Cardinal points and cross-quarters match published times to within a couple of minutes. Perihelion and aphelion can differ by up to a couple of hours, because the truncated radius series cannot fully resolve the very flat distance extremum; treat those two as close calendar markers rather than precise ephemerides.

A sun or moon event that does not happen on a given date and location (an astronomical night in midsummer, a sunrise in polar night) has no time: it is omitted from `calc` output, and `astrolaunch list` prints only the keys that are available for the current date and location. The season keys are always present.

`calc` takes the same `-e/--event` selectors as `exec`; repeat the flag for multiple events. Only the selected events are printed. Without `-e`, every available event is printed.

`-g/--graph` prints an ASCII timeline instead of JSON: every event gets one row on a shared 00:00-24:00 axis, so the times of the whole day can be compared at a glance. Combine it with `-e` to graph only some events and with `-r` to print one diagram per day. Events that have no time for the date or location, such as an astronomical night in summer, are not drawn; they are listed as `unavailable on this date` below the axis when the full catalog or an explicit `-e` requests them. The next upcoming season events are printed under the diagram as `next season.<event>` (one line per available selector), regardless of the diagram's date.

`-t/--table` prints the calculation as a text table sorted by occurrence instead of JSON. Sun, moon, and season events share one table, so upcoming season instants appear after the daily events. It respects `-e`; with `-r` each day gets its own table. `--graph` and `--table` are mutually exclusive.

### Range

`-p/--pre` is how long before the event a command may run, and `-q/--post` is how long after it may still run. Values are duration strings such as `1h`, `30m`, or `120s`. Defaults are `2m` and `5m`.

If astrolaunch starts two minutes before `sun.dusk`, a command for `sun.dusk` runs only when `pre` is at least two minutes. With `post` set, it also runs during that time after the event.

### Exec

`exec` takes one or more events with `-e/--event`. Repeat the flag for multiple events. The command runs once when any of the event windows matches. If an event has no time for the current date and location, it is ignored when another selector resolves. If none resolve, `exec` exits nonzero without `-w`; with `-w` it waits until one becomes available or `--max` expires.

Commands are given with `--cmd`. Repeat `--cmd` to run multiple commands as separate operations at the same events. Each value is split into argv as follows: single and double quotes group arguments; outside quotes a backslash escapes whitespace, a quote, or another backslash; inside double quotes it escapes `\"` and `\\`; other backslashes are literal. Astrolaunch does not expand variables or globs and does not run a shell, so `;`, `|`, and `&&` are ordinary arguments. Use `--cmd 'sh -c "..."'` when you need shell features. Quote the whole command so its arguments are not parsed as astrolaunch flags.

`-w/--wait` waits until an event window is reached; `--max` (default `6h`) limits the wait. While waiting, astro data is recalculated as time advances, so a wait can continue across midnight. Without `-w`, `exec` exits without running commands when no window matches. `-f/--force` runs the commands unconditionally, even when no window matches or the event has no time for the date; with `-w` a forced run starts immediately. Forced runs are logged as `exec operation forced` with `forced=true`. Each child command is limited by `--exec-timeout` (default `120s`). A command that exceeds it is killed at once, together with the processes it started where the system has POSIX process groups; a process that detaches into its own session is not followed. On `SIGINT` or `SIGTERM` astrolaunch stops waiting and forwards the signal to that process group, and once the interrupted command exits, anything it left behind in the group is killed as well. If the command is still running two seconds later it is force-killed; a second signal force-kills it at once. It exits with 130 or 143 unless the command handled the signal and exited with its own status. Because every command runs in its own process group, `Ctrl-Z` suspends only astrolaunch and the command keeps running.

### Location

`-l lat:lon` supplies the location for `calc`, `exec`, and `list`. If it is omitted, the system timezone is used. Coordinates are validated before use.

Live calculations derive their calendar date from the configured longitude (`lon/15`); this is a solar approximation, not a civil timezone. Use `calc -d` when an exact calendar date is required.

## Usage examples

```bash
# calc diff and print, optionally for N consecutive days (default 1, at most 3660)
astrolaunch calc -l 52.5200066:13.404954 -d 20241112
astrolaunch calc -l 52.5200066:13.404954 -d 20241112 -r 3
astrolaunch calc -l 52.5200066:13.404954 -d 20241112 -e sun.dawn -e sun.dusk
astrolaunch calc -l 52.5200066:13.404954 -d 20241112 -g
astrolaunch calc -l 52.5200066:13.404954 -d 20241112 -r 3 -g -e sun.rise -e sun.set
astrolaunch calc -l 52.5200066:13.404954 -d 20240601 -e season.summer_solstice
astrolaunch calc -l 52.5200066:13.404954 -d 20240601 -t -e sun.rise -e sun.set

# execute commands given as cli args; repeat --cmd for multiple operations
astrolaunch exec -l 52.5200066:13.404954 -e sun.dawn -p 1m -q 2h --cmd 'ls -la /tmp'
astrolaunch exec --log-level debug --log-json -w --max 2h -l 52.5200066:13.404954 -e sun.dawn -p 1m -q 1m --cmd 'ls -la /tmp'
astrolaunch exec -l 52.5200066:13.404954 -e sun.dawn -p 1m -q 2h --cmd 'date' --cmd 'echo "this is dawn"'
astrolaunch exec -l 52.5200066:13.404954 -e sun.dawn -e sun.dusk -p 1m -q 2h --cmd 'echo "dawn or dusk"'
astrolaunch exec -f -l 52.5200066:13.404954 -e sun.dawn -p 1m -q 2h --cmd 'echo "forced"'

# list available astro event keys
astrolaunch list -l 52.5200066:13.404954
```

`--log-json` applies to astrolaunch's own log records only. Output produced by the child command is not converted to JSON. When JSON records go to stdout, child output is written to stderr instead, so every line on stdout stays valid JSON.

For `calc` and `list`, stdout is reserved for command output. When the default stdout log destination is in effect, their log records are written to stderr instead; an explicit `--log-file` is still honored.

Log levels are severity thresholds: `--log-level info` (the default) shows info, warnings, and errors; `warn` drops info records; `error` shows only errors and fatals; `fatal` shows only fatal records. `trace` adds trace records below `debug`.
Notices about the logger's own failures (write and close) always go to stderr, even with `--log-file`, and are not filtered by `--log-level`.

Text colors default to `auto`: enabled only for terminals, disabled for files and pipes or when `NO_COLOR` is set. Use `--log-color=always` or `--log-color=never` to override.

## Help

```text
Usage: astrolaunch <command> [flags]

launch commands at sun rise, sun dawn or other astro related times

Flags:
  -h, --help                   Show context-sensitive help.
      --log-file=LOG-FILE      log file, defaults to /dev/stdout
      --log-level="info"       log level
      --log-color="auto"       when to use colors: auto, always, never
      --log-json               enable json log, instead of text one
  -n, --dry-run                dry run, do not execute child commands

Commands:
  calc       print astro calculation for a certain date
  exec       execute given commands, if event trigger matches, exit if not
  list       list available astro events
  version    display version

Run "astrolaunch <command> --help" for more information on a command.
```
