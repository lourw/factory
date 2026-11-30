Style followed run-log lines with styleLogLine when stdout is a
terminal by routing attach and detach-run following through a new
lineWriter that holds back partial lines until their newline (or
Flush). Attach/detach messages now bold the pid, cyan the
factory attach/factory stop commands, and gray the rest.
Non-terminal output is unchanged.
