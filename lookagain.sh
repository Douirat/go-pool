#!/bin/bash

# Using find command to locate files ending with .sh
# -type f: restricts the search to regular files only
# -name "*.sh": searches for files ending with .sh
# -exec basename {} .sh \;: executes basename command on each found file to remove .sh extension
# | sort -r: sorts the output in reverse order (descending)
find . -type f -name "*.sh" -exec basename {} .sh \; | sort -r