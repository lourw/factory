A builder, verifier or judge that ended without its return block used to
block, fail-round or park the work on the first occurrence, turning a
one-off agent flake into human attention.

Count consecutive no-result deaths per item+job label in the runner and
re-launch the job in place (statuses untouched, no fix rounds burned),
clearing the count whenever the agent answers. After the 3rd consecutive
death the existing give-up paths run unchanged: builder blocks+parks,
verifier fails the round, judge parks.
