package doom

import _ "embed"

// WASM is the wasmdoom engine, embedded at build time through the
// ./wasmdoom.wasm symlink into the shared repo-root artifacts/ dir. Go only
// follows leaf-file symlinks in embed patterns when built with
// GODEBUG=embedfollowsymlinks=1, which the repo's mise.toml sets.
//
//go:embed wasmdoom.wasm
var WASM []byte
