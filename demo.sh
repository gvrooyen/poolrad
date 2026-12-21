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
 sequence(90,107,.12); sequence(139,141,.24); shot(142,1.2)
 shot(154,.8); shot(155,1.6); shot(156,.32); shot(157,1.2)
 sequence(191,193,.4); shot(194,1.4)
 shot(211,1); shot(212,.8); shot(213,1.6); shot(214,1.4)
 shot(216,1); shot(217,1.4); shot(219,1.2); shot(220,1.6); shot(221,2)
 shot(222,.4); sequence(223,243,.08); shot(244,1.6)
 shot(245,2); shot(246,.4); sequence(247,261,.08); sequence(262,293,.1); shot(294,2)
 shot(367,1); sequence(416,420,.24); shot(431,1); sequence(503,507,.24); shot(508,1.2)
 sequence(703,704,.32); sequence(705,713,.12); shot(714,1.4); shot(716,1.4)
 shot(729,2.5); shot(731,3); shot(761,4); sequence(762,766,.28)
 shot(767,1.6); shot(768,2); shot(770,4); sequence(771,776,.24)
 shot(791,2.5); shot(792,2); sequence(793,799,.32); shot(800,1)
 sequence(801,815,.2); shot(816,1.6); sequence(817,820,.24); shot(821,1.6)
 sequence(822,838,.16); sequence(920,923,.32); shot(924,1.2); shot(925,3)
 print "file 0925.png"
}' >"$tmp/cuts"
ffmpeg -v error -nostdin -f concat -i "$tmp/cuts" -vf 'fps=25,scale=1280:960:flags=neighbor' \
  -c:v libx264 -crf 15 -pix_fmt yuv420p -movflags +faststart -n "${1:-phlan.mp4}"
