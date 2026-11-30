## Problem
The verify brief averages 7.5k chars, more than the build brief. 042-verify-t2 was 14.3k, ~4.5k of it 8 near-identical hunks across test/e2e/*.sh, and the packet it shows repeats the `## Read first` refs the verifier doesn't need (it reads the diff).

## Acceptance criteria
- **AC1**: in the verify brief's Diff section, a hunk whose +/- lines repeat in other files appears once, followed by a `same change in: <paths>` line naming the other files
- **AC2**: the verify brief's packet omits the `## Read first` section and keeps the other packet sections; the build brief still shows it

## Out of scope
- Collapsing hunks within the same file, or near-identical (not identical) hunks
- The build brief's Code section

## Assumptions
- Hunks match on their +/- lines only (context lines and @@ headers ignored)
- A file whose every hunk was collapsed into another file's is dropped from the diff block (it is named in "same change in")
