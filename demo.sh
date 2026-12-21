#!/bin/sh
# Record the renderer during the deterministic input replay. Cut long walks
# and slow down dialogue and decisive turns without changing the game state.
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
PHLAN_FRAMES="$tmp" go test -count=1 -run '^TestJourney$' -v
awk 'function shot(n,d) {printf "file %04d.png\nduration %.2f\n",n,d}
function sequence(a,b,d) {for(i=a;i<=b;i++) shot(i,d)}
BEGIN {
 shot(0,2); sequence(52,55,.32); shot(58,3); shot(59,3)
 sequence(65,69,.24); shot(71,4); sequence(72,78,.28); shot(79,2.5)
 shot(80,2); sequence(81,87,.16); shot(88,.4); shot(89,1.2)
 sequence(90,106,.12); shot(207,1); shot(208,2); shot(209,1.6)
 sequence(210,243,.08); sequence(244,251,.2); shot(251,1)
 sequence(289,297,.24); sequence(298,300,1); sequence(301,338,.08)
 shot(339,1.5); sequence(340,361,.15); shot(404,1)
 sequence(1037,1041,.24); sequence(1042,1043,1); shot(1044,3)
 sequence(1048,1058,.24); shot(1075,2); shot(1077,4); sequence(1078,1082,.28)
 shot(1083,1.6); shot(1084,2); shot(1086,4); sequence(1087,1092,.24)
 shot(1095,2.5); shot(1096,2); sequence(1097,1108,.16); shot(1119,1.6)
 sequence(1120,1147,.09); shot(1148,1); sequence(1150,1162,.2)
 sequence(1365,1370,.24); sequence(1371,1372,1); shot(1373,2)
 sequence(1375,1379,.32); sequence(1380,1381,1); sequence(1382,1385,1.6)
 sequence(1386,1391,2); shot(1392,3); shot(1394,1.6)
 print "file 1394.png"
}' >"$tmp/cuts"
ffmpeg -v error -nostdin -f concat -i "$tmp/cuts" -vf 'fps=25,scale=1280:960:flags=neighbor' \
  -c:v libx264 -crf 15 -pix_fmt yuv420p -movflags +faststart -n "${1:-phlan.mp4}"
