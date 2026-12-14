#!/bin/bash
set -eu
export GOMAXPROCS=1
dir=${1:?output directory}
mkdir -p "$dir"
go build -o "$dir/bench" .
"$dir/bench" short 500 > "$dir/short.csv"
"$dir/bench" train 100 0 > "$dir/train.csv"
"$dir/bench" oracle 2000 0 > "$dir/oracle.csv"
"$dir/bench" test 2000 0 > "$dir/width.csv"
"$dir/bench" test 2000 3 > "$dir/time.csv"
"$dir/bench" possible 500 0 > "$dir/possible.csv"
"$dir/bench" possible 500 3 > "$dir/possible_time.csv"
python3 -B report.py "$dir" > "$dir/summary.md"
