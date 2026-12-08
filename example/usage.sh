#!/bin/bash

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
