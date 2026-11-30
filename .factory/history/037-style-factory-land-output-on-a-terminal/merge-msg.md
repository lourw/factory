Style the four land status lines in cmdLand/landFactory via the existing
st helper: landed and pushed lines green (sha bold), the divergence notice
yellow, the up-to-date notice gray.

Lines are built by small plain-text builders so unstyled output stays
byte-identical to before; TestLandLines checks both plain text and that
tui.Strip of each styled line equals its plain form.
