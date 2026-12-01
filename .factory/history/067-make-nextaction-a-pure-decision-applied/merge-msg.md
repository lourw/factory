Make nextAction a pure decision: it now returns a decision struct instead of
taking a dry flag and mutating state in place. A new runner.apply performs a
decision (reset, judging, hold, block, park, packet-ref fixes) for the live
loop, while dryRun only prints the decision's label. Extract the shared
missingPackets helper so nextAction, planJob and readyWithoutPlanning share
the one scan for todo tasks without a packet.
