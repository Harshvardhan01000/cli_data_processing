#!/bin/bash

set -e  # exit if any command fails

# Go to parent directory
cd ..

# Build Go binary
echo "Building Go binary..."
go build -o cli_data

# Ensure destination folder exists
mkdir -p tool_history

# Move binary into folder
mv cli_data tool_history/

# Go into folder
cd tool_history

echo "Build complete. Binary is in tool_history/"
echo "Run it using: ./cli_data"
