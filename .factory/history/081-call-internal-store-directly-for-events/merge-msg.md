Drop the last five thin forwarders in internal/factory (eventErr,
setStatusErr, setMetaErr, putDocErr, execErr); callers now call the
embedded store's Event, SetStatus, SetMeta, PutDoc and Exec directly.
meta and getDoc delegate to store.Meta/store.GetDoc, keeping their
return-"" on error behaviour. The layering test now forbids these
forwarders and the raw meta/docs queries in store.go.
