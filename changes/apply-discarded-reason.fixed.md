- **Applying a discarded Copy turn names the discard.**
  `POST /api/v0/workspaces/{id}/apply` on a turn whose changes were discarded
  now says `"this turn's changes were discarded, so there is nothing to apply"`
  instead of claiming it did not run in an isolated copy (#638).
