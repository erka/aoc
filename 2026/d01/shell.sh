#!/bin/sh
echo part1:
sort input.txt | uniq -c | sort -rn | head -3 | awk '{p = (p == 0 ? 1 : p) * $2} END {print p}'
# 289762200

echo part2:
sort input.txt | uniq -c | sort -n | head -3 | awk '{p = (p == 0 ? 1 : p) * $2} END {print p}'
#67156852
