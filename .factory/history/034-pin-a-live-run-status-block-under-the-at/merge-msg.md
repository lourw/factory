Attach (factory attach) and the run's detach view now pin a status block
below the log: header with pid, slots busy and uptime, plus one spinner
line per running job (item tag, label, agent, elapsed), refreshed once a
second via tui.Live and cleared cleanly on return or Ctrl-C detach. When
output is unstyled, behavior is unchanged: plain streaming, no Live or
ticker.
