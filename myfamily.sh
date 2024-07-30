#!/bin/bash

# Use curl to fetch the JSON and jq to filter based on the variable
curl  https://learn.zone01oujda.ma/assets/superhero/all.json | jq --arg HERO_ID "$HERO_ID"  '.[] | select(.id == ($HERO_ID | tonumber)) | .connections.relatives' | tr -d '"'
