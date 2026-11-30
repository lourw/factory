Teach the factory-feature skill the requires: mechanism now that
run waits for requirements within the same run: the import example
header shows requires:, and "Layer it" tells planners to declare
prerequisites with requires:/--requires and --ready every fully
planned item instead of holding layered items back from the queue.
README documents the import header field and factory set --requires
4,6|- alongside the same-run waiting behavior. Extends the skill
test to assert both.
