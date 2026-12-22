#!/bin/sh
# Record the renderer during the deterministic input replay. Cut long walks
# and slow down dialogue and decisive turns without changing the game state.
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
PHLAN_FRAMES="$(realpath "$tmp")" go test ./internal/engine -count=1 -run '^TestJourney$' -v
awk 'function shot(n,d) {printf "file %04d.png\nduration %.2f\n",n,d}
function sequence(a,b,d) {for(i=a;i<=b;i++) shot(i,d)}
BEGIN {
 shot(0,2); sequence(52,55,.32); shot(58,3); shot(59,3)
 sequence(65,69,.24); shot(71,4); sequence(72,78,.28); shot(80,2.5)
 # The ambush, Carry and Tarry casting Sleep, and the last goblin.
 shot(81,2); sequence(82,109,.12); shot(192,2); sequence(193,197,.3)
 sequence(287,289,1.5); sequence(290,336,.08); shot(337,2)
 sequence(346,350,1); sequence(351,380,.08); shot(381,2)
 sequence(910,917,.3); shot(918,3)
 # Sail for Sokal Keep and turn the undead.
 sequence(922,949,.18); shot(950,4); sequence(951,955,.3)
 sequence(956,957,2); sequence(958,960,.35); shot(963,3)
 shot(964,2); sequence(965,976,.28); shot(977,2); sequence(978,1009,.14)
 sequence(1125,1130,.3); shot(1131,3)
 # Camp, interrupted rest, and spell preparation after the second patrol.
 sequence(1133,1137,.3); sequence(1138,1145,1); shot(1146,2); shot(1149,2)
 sequence(1542,1548,.3); shot(1549,2); sequence(1557,1564,1.7)
 print "file 1564.png"
}' >"$tmp/cuts"
ffmpeg -v error -nostdin -f concat -i "$tmp/cuts" -vf 'fps=25,scale=1280:960:flags=neighbor' \
  -c:v libx264 -crf 15 -pix_fmt yuv420p -movflags +faststart -n "${1:-phlan.mp4}"
