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
 shot(81,2); sequence(82,87,.16); shot(88,.4); shot(89,1.2)
 sequence(90,109,.12); shot(194,1); shot(195,2); shot(196,1.6)
 sequence(197,230,.08); shot(231,1.5); shot(239,1)
 sequence(240,261,.15); sequence(767,772,.24); sequence(773,774,1); shot(775,3)
 sequence(779,789,.24); shot(806,2); shot(808,4); sequence(809,813,.28)
 shot(814,1.6); shot(815,2); shot(817,4)
 shot(820,2.5); shot(821,2); sequence(822,835,.16); shot(848,1.6)
 sequence(849,892,.09); shot(894,1); sequence(895,907,.2)
 sequence(1259,1264,.24); sequence(1265,1266,1); shot(1267,2)
 sequence(1269,1273,.32); sequence(1274,1275,1); sequence(1276,1279,1.6)
 sequence(1280,1285,2); shot(1286,3); shot(1288,1.6)
 print "file 1288.png"
}' >"$tmp/cuts"
ffmpeg -v error -nostdin -f concat -i "$tmp/cuts" -vf 'fps=25,scale=1280:960:flags=neighbor' \
  -c:v libx264 -crf 15 -pix_fmt yuv420p -movflags +faststart -n "${1:-phlan.mp4}"
