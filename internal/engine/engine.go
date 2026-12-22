// Package engine runs the adventure scripts and the rules they invoke.
// The SDL front end and keyboard replays drive the same game loop: each
// supplies a function that shows a prompt and returns the next key.
package engine

import "pool/internal/assets"

// One installation serves the whole session. Keep it outside World so that
// saves and encounter checkpoints contain only the player's changing state.
var library *assets.Store
