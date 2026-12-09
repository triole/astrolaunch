#!/bin/bash

# calc diff and print
astrolaunch calc -l 52.5200066:13.404954 -d 20241112
astrolaunch calc -l 52.5200066:13.404954 -d 20241112 -r 3
astrolaunch calc -l 52.5200066:13.404954 -d 20241112 -e sun.dawn -e sun.dusk
astrolaunch calc -l 52.5200066:13.404954 -d 20241112 -e sun
astrolaunch calc -l 52.5200066:13.404954 -d 20241112 -g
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
