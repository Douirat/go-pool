#!/bin/bash

# Create a variable to hold the files count
files_count=$(find . -type f | wc -l)

# Create a variable to hold the folders count
folders_count=$(find . -type d | wc -l)

# Calculate the total count of files and folders
total=$((files_count + folders_count))

# Output the total count
echo "$total"
