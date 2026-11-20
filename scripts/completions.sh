#!/bin/sh
# Generates shell completion files into completions/ for the release archives.
# Run by GoReleaser as a before hook.
set -e

rm -rf completions
mkdir completions
for sh in bash zsh fish; do
	go run . completion "$sh" >"completions/waroomctl.$sh"
done
