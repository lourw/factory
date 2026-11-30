Shrink the verify brief so the reviewer reads less for the same coverage.

- collapseHunks drops diff hunks whose +/- lines already appeared in an
  earlier file; the first copy stays with a "# same change in: <paths>"
  note naming the other files, and fully-collapsed files are omitted.
- The verify packet drops the "Read first" section; the build brief keeps it.
