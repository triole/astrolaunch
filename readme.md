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
    "blue_hour": "2024-06-01T21:48:11.50244625+02:00",
    "blue_hour_end": "2024-06-01T04:21:47.71338375+02:00",
    "dawn": "2024-06-01T04:02:26.97119625+02:00",
    "dusk": "2024-06-01T22:07:39.27588375+02:00",
    "eclipse_central_end": "2024-10-02T22:41:09.332154599+02:00",
    "eclipse_central_start": "2024-10-02T18:51:42.144654599+02:00",
    "eclipse_maximum": "2024-10-02T20:46:09.800904599+02:00",
    "eclipse_partial_end": "2024-10-02T23:49:09.332154599+02:00",
    "eclipse_partial_start": "2024-10-02T17:44:02.769654599+02:00",
    "golden_hour": "2024-06-01T20:25:23.92432125+02:00",
    "golden_hour_end": "2024-06-01T05:44:17.71338375+02:00",
    "nadir": "2024-06-01T01:05:43.025672448+02:00",
    "nautical_dawn": "2024-06-01T02:49:39.97900875+02:00",
    "nautical_dusk": "2024-06-01T23:21:15.48682125+02:00",
    "night": "2024-07-26T01:08:50.17432125+02:00",
    "night_end": "2024-07-26T01:18:11.50244625+02:00",
    "rise": "2024-06-01T04:49:57.55713375+02:00",
    "rise_end": "2024-06-01T04:54:27.67432125+02:00",
    "set": "2024-06-01T21:19:54.62744625+02:00",
    "set_start": "2024-06-01T21:15:22.75244625+02:00",
    "solar_noon": "2024-06-01T13:05:43.025672448+02:00"
  },
  "moon": {
    "apogee": "2024-06-14T15:35:59.521656941+02:00",
    "declination_max": "2024-06-07T18:36:03.258106527+02:00",
    "declination_min": "2024-06-22T04:38:45.402686391+02:00",
    "eclipse_maximum": "2024-09-18T04:45:33.527385651+02:00",
    "eclipse_penumbral_end": "2024-09-18T06:50:33.234416901+02:00",
    "eclipse_penumbral_start": "2024-09-18T02:43:48.937541901+02:00",
    "eclipse_total_end": "2025-03-14T08:34:49.957905275+01:00",
    "eclipse_total_start": "2025-03-14T07:29:04.840717775+01:00",
    "eclipse_umbral_end": "2024-09-18T05:15:33.234416901+02:00",
    "eclipse_umbral_start": "2024-09-18T04:18:09.093791901+02:00",
    "first_quarter": "2024-06-14T07:19:35.207519531+02:00",
    "full": "2024-06-22T03:08:59.318847656+02:00",
    "last_quarter": "2024-06-28T23:54:33.815917968+02:00",
    "libration_latitude_max": "2024-06-22T22:28:42.608049306+02:00",
    "libration_latitude_min": "2024-06-08T14:50:42.629496387+02:00",
    "libration_longitude_max": "2024-06-08T15:40:19.157469048+02:00",
    "libration_longitude_min": "2024-06-20T21:02:38.752042714+02:00",
    "nadir": "2024-06-01T20:58:43.986360462+02:00",
    "new": "2024-06-06T14:38:52.507324218+02:00",
    "node_north": "2024-06-02T05:08:56.242675781+02:00",
    "node_south": "2024-06-15T22:19:24.660644531+02:00",
    "perigee": "2024-06-02T09:20:13.0612917+02:00",
    "rise": "2024-06-01T02:33:58.911536519+02:00",
    "set": "2024-06-01T15:06:45.558685216+02:00",
    "transit": "2024-06-01T08:46:24.127240105+02:00"
  },
  "season": {
    "aphelion": "2024-07-05T06:54:27.757320784+02:00",
    "autumn_equinox": "2024-09-22T14:44:47.145996093+02:00",
    "cross_quarter_autumn": "2024-11-06T23:21:02.438964843+01:00",
    "cross_quarter_spring": "2025-05-05T07:58:28.044433593+02:00",
    "cross_quarter_summer": "2024-08-07T02:10:18.640136718+02:00",
    "cross_quarter_winter": "2025-02-03T15:11:35.324707031+01:00",
    "equinox": "2024-09-22T14:44:47.145996093+02:00",
    "perihelion": "2025-01-04T14:47:04.533236625+01:00",
    "spring_equinox": "2025-03-20T10:02:37.214355468+01:00",
    "summer_solstice": "2024-06-20T22:52:02.424316406+02:00",
    "winter_solstice": "2024-12-21T10:21:36.276855468+01:00"
  },
  "day": {
    "length": 59397070312500,
    "length_hr": "16h 29m"
  }
}
```

## How to

Astrolaunch does not use configuration files. Everything a run needs is supplied on the command line. A location is set with `-l lat:lon`; when it is omitted, astrolaunch derives a location from the system timezone using the system zone tables, falling back to latitude 0 and the standard UTC offset; that fallback is logged as a warning.

### Events

An event selector points into the astro data above; the source must be `sun`, `moon`, or `season`. A bare source (`sun`, `moon`, `season`) selects every event of that source, so `-e sun` is shorthand for all `sun.*` keys. Examples: `sun.dawn`, `sun.rise`, `sun.rise_end`, `sun.set`, `sun.set_start`, `sun.blue_hour`, `sun.blue_hour_end`, `sun.golden_hour`, `sun.nadir`, `moon.rise`, `moon.set`, `moon.transit`, `moon.nadir`, `moon.new`, `moon.first_quarter`, `moon.full`, `moon.last_quarter`, `moon.perigee`, `moon.apogee`, `moon.eclipse_*`, `moon.libration_*`, `moon.node_north`, `moon.node_south`, `moon.declination_max`, `moon.declination_min`, `sun.eclipse_*`, `season.equinox`, `season.spring_equinox`, `season.summer_solstice`, `season.autumn_equinox`, `season.winter_solstice`, `season.perihelion`, `season.aphelion`, `season.cross_quarter_spring`, `season.cross_quarter_summer`, `season.cross_quarter_autumn`, `season.cross_quarter_winter`.

Lunar phases (`moon.new`, `moon.first_quarter`, `moon.full`, `moon.last_quarter`), apsides (`moon.perigee`, `moon.apogee`), node crossings (`moon.node_north` is the ascending crossing from south to north, `moon.node_south` the descending one), declination extrema (`moon.declination_max`, `moon.declination_min`), eclipse contacts and libration extrema follow the same rule as every other event: the value is the occurrence on the calculated day, or the next occurrence when the event does not happen that day. Lunar eclipse contacts are geocentric and therefore the same instant everywhere; `moon.eclipse_maximum` plus the penumbral, umbral and total start/end keys describe the eclipse, and visibility at the observer is not filtered. Solar eclipse contacts are also global: `sun.eclipse_partial_start`/`end` are first and last penumbral contact, `sun.eclipse_central_start`/`end` are first and last central contact (total or annular), and `sun.eclipse_maximum` is greatest eclipse. Local visibility and eclipse magnitude at the observer are not modelled. Libration keys are geocentric optical extrema; diurnal topocentric libration is not modelled. Lunar occultations of stars or planets are not included because they require a target catalog.

Blue hour is the interval between -4 and -6 degrees of solar altitude. `sun.blue_hour` is its evening start (the sun falls through -4 degrees) and `sun.blue_hour_end` its morning end (the sun rises through -4 degrees); the other edges are `sun.dusk` and `sun.dawn`. `moon.transit` is the moon's highest altitude of the date and `moon.nadir` its lowest; unlike moonrise and moonset they also exist when the moon stays above or below the horizon all day.

The season selectors always report the next upcoming instance relative to the calculation time. `season.equinox` is the next March or September equinox; `season.spring_equinox`, `season.summer_solstice`, `season.autumn_equinox` and `season.winter_solstice` are the next specific cardinal point (northern-hemisphere naming, so the summer solstice is the June one). `season.cross_quarter_spring`, `season.cross_quarter_summer`, `season.cross_quarter_autumn` and `season.cross_quarter_winter` are the astronomical midpoints between them, at 45-degree steps, which fall a few days after the traditional fixed dates. `season.perihelion` and `season.aphelion` are Earth's closest and farthest points from the sun. All season events are global instants, independent of the date being calculated and of the location, and are therefore present in every calculation. With `-r`, each day reports the instance upcoming from that day.

Season instants are derived from a truncated VSOP87 solar model. Cardinal points and cross-quarters match published times to within a couple of minutes. Perihelion and aphelion can differ by up to a couple of hours, because the truncated radius series cannot fully resolve the very flat distance extremum; treat those two as close calendar markers rather than precise ephemerides.

Sun threshold events are located from solar-altitude crossings and refined to a second. The search samples at ten-minute intervals and rescans short near-tangent windows at ten-second resolution. Lunar extrema and node crossings are sampled at ten-minute intervals and likewise refined to a second. These sampling intervals are implementation limits, not rounding of the reported timestamps.

Every selector is always present in `calc` output. When an event does not happen on the calculated date and location (an astronomical night in midsummer, a sunrise in polar night), its value is the next occurrence after the calculation time; the date in the value tells you which day it belongs to. `astrolaunch list` therefore always prints the full catalog.

`calc` takes the same `-e/--event` selectors as `exec`; repeat the flag for multiple events or sources. Only the selected events are printed. Without `-e`, every event is printed.

`-g/--graph` prints an ASCII timeline instead of JSON: every event that occurs on the calculated day gets one row on a shared 00:00-24:00 axis, so the times of the whole day can be compared at a glance. Combine it with `-e` to graph only some events and with `-r` to print one diagram per day. The diagram covers one local calendar day: the local date of the calculation's day anchor, shown in the same local timezone as the rest of the output. Events whose local time falls on the previous or next date are listed in an `events not in graph` table above the diagram instead of being plotted on the wrong side of the axis. That table also holds later season instants. It is sorted by occurrence, with `EVENT` and `TIME` columns. The plot width follows the terminal width when stdout is a terminal (or `COLUMNS` is set), and falls back to 60 columns for pipes and files. A `CALC` row with an `@` marker shows the calculation timestamp on the timeline when it falls inside the displayed day.

`-t/--table` prints the calculation as a text table sorted by occurrence instead of JSON. Every event is listed, including next occurrences when an event is not on the calculated day. Sun, moon, and season events share one table. The header uses the calculation day, matching the graph. It respects `-e`; with `-r` each day gets its own table. `--graph` and `--table` are mutually exclusive.

### Range

`-p/--pre` is how long before the event a command may run, and `-q/--post` is how long after it may still run. Values are duration strings such as `1h`, `30m`, or `120s`. Defaults are `2m` and `5m`.

If astrolaunch starts two minutes before `sun.dusk`, a command for `sun.dusk` runs only when `pre` is at least two minutes. With `post` set, it also runs during that time after the event.

### Exec

`exec` takes one or more events with `-e/--event`. Repeat the flag for multiple events or sources. A bare source expands to every event of that source, and the command runs once when any of the windows matches. An event that does not occur today resolves to its next occurrence, so `-w` can wait for it as long as `--max` permits.

Commands are given with `--cmd`. Repeat `--cmd` to run multiple commands as separate operations at the same events. Commands that share the same event list and range are evaluated once per invocation: once the window matches, all of them run, even if an earlier command outlives the window. Each value is split into argv as follows: single and double quotes group arguments; outside quotes a backslash escapes whitespace, a quote, or another backslash; inside double quotes it escapes `\"` and `\\`; other backslashes are literal, including one at the end of the command. Astrolaunch does not expand variables or globs and does not run a shell, so `;`, `|`, and `&&` are ordinary arguments. Use `--cmd 'sh -c "..."'` when you need shell features. Quote the whole command so its arguments are not parsed as astrolaunch flags.

`-w/--wait` waits until an event window is reached; `--max` (default `6h`) limits the wait. While waiting, astro data is recalculated as time advances, so a wait can continue across midnight. Without `-w`, `exec` exits without running commands when no window matches. `-f/--force` runs the commands unconditionally, even when no window matches; with `-w` a forced run starts immediately. Forced runs are logged as `exec operation forced` with `forced=true`. Each child command is limited by `--exec-timeout` (default `5m`). A command that exceeds it is killed at once, together with the processes it started where the system has POSIX process groups; a process that detaches into its own session is not followed. On `SIGINT` or `SIGTERM` astrolaunch stops waiting and forwards the signal to that process group, and once the interrupted command exits, anything it left behind in the group is killed as well. If the command is still running two seconds later it is force-killed; a second signal force-kills it at once. It exits with 130 or 143 unless the command handled the signal and exited with its own status. Because every command runs in its own process group, `Ctrl-Z` suspends only astrolaunch and the command keeps running.

### Location

`-l lat:lon` supplies the location for `calc`, `exec`, and `list`. If it is omitted, the system timezone is used. Coordinates are validated before use.

Live calculations derive their calendar date from the configured longitude (`lon/15`); this is a solar approximation, not a civil timezone. Use `calc -d` when an exact calendar date is required.

Timestamps are rendered in the host's local timezone. `-l` changes the calculation location, not the display timezone, so for a location far from the host zone an individual row can carry a different local date than the calculation-day header used by the table and graph.

## Usage examples

```bash
# calc diff and print, optionally for N consecutive days (default 1, at most 3660)
astrolaunch calc -l 52.5200066:13.404954 -d 20241112
astrolaunch calc -l 52.5200066:13.404954 -d 20241112 -r 3
astrolaunch calc -l 52.5200066:13.404954 -d 20241112 -e sun.dawn -e sun.dusk
astrolaunch calc -l 52.5200066:13.404954 -d 20241112 -e sun
astrolaunch calc -l 52.5200066:13.404954 -d 20241112 -g
astrolaunch calc -l 52.5200066:13.404954 -d 20241112 -r 3 -g -e sun.rise -e sun.set
astrolaunch calc -l 52.5200066:13.404954 -d 20240601 -e season.summer_solstice
astrolaunch calc -l 52.5200066:13.404954 -d 20240601 -t -e sun.rise -e sun.set
astrolaunch calc -l 52.5200066:13.404954 -d 20250314 -t -e moon.eclipse_maximum -e moon.eclipse_umbral_start
astrolaunch calc -l 52.5200066:13.404954 -d 20240408 -t -e sun.eclipse_maximum -e sun.eclipse_partial_start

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
