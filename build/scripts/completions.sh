#!/bin/sh
set -e

BINARY=${1:-eosctl}

rm -rf completions
mkdir completions

go build -o "$BINARY" .

for sh in bash zsh fish; do
	./"$BINARY" completion "$sh" > "completions/$BINARY.$sh"
done

rm "$BINARY"
