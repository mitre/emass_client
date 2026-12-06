// A module of its own, outside src/go_client, because the generation workflow
// replaces that whole directory: tests kept inside it would not survive a
// regeneration. The replace points at the client in this repository, so these
// tests always run against the code about to be committed rather than a
// published version, and need no network to resolve.
module github.com/mitre/emass_client/test/go_consumer

go 1.23.0

require github.com/mitre/emass_client/src/go_client/v3 v3.0.0

replace github.com/mitre/emass_client/src/go_client/v3 => ../../src/go_client
