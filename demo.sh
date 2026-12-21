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
 sequence(158,182,.12); shot(183,1.6)
 sequence(220,223,.8); sequence(224,245,.08); shot(246,1.6)
 shot(247,2); shot(248,1.6); sequence(249,276,.08); sequence(277,296,.16); shot(297,2)
 shot(424,1.6); sequence(425,430,.24); sequence(431,447,.12); shot(448,1.4)
 shot(593,1.6); shot(594,1.4); sequence(595,600,.2); shot(601,2)
 sequence(760,762,.4); shot(763,2.5); shot(765,3); shot(795,4); sequence(796,800,.28)
 shot(801,1.6); shot(802,2); shot(804,4); sequence(805,813,.24)
 shot(816,2.5); shot(817,2); sequence(818,824,.32); shot(825,1)
 sequence(826,829,.24); shot(830,1.6); sequence(980,983,.4); shot(984,2)
 sequence(985,989,.32); sequence(990,991,1); sequence(992,995,1.6)
 sequence(996,1001,2); shot(1002,1.6); shot(1003,3)
 print "file 1003.png"
}' >"$tmp/cuts"
ffmpeg -v error -nostdin -f concat -i "$tmp/cuts" -vf 'fps=25,scale=1280:960:flags=neighbor' \
  -c:v libx264 -crf 15 -pix_fmt yuv420p -movflags +faststart -n "${1:-phlan.mp4}"
