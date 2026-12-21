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
 sequence(90,106,.12); shot(165,1); shot(166,2); shot(167,1.6)
 sequence(168,201,.08); sequence(202,205,.2); shot(205,1)
 sequence(270,275,.24); sequence(295,297,.24); sequence(298,299,1)
 sequence(940,944,.24); sequence(945,946,1); shot(947,3)
 sequence(951,961,.24); shot(978,2); shot(980,4); sequence(981,985,.28)
 shot(986,1.6); shot(987,2); shot(989,4); sequence(990,992,.24)
 shot(993,2.5); shot(994,2); sequence(995,1006,.16); shot(1031,1.6)
 sequence(1227,1232,.24); sequence(1233,1234,1); shot(1235,2)
 sequence(1237,1241,.32); sequence(1242,1243,1); sequence(1244,1247,1.6)
 sequence(1248,1253,2); shot(1254,3); shot(1256,1.6)
 print "file 1256.png"
}' >"$tmp/cuts"
ffmpeg -v error -nostdin -f concat -i "$tmp/cuts" -vf 'fps=25,scale=1280:960:flags=neighbor' \
  -c:v libx264 -crf 15 -pix_fmt yuv420p -movflags +faststart -n "${1:-phlan.mp4}"
