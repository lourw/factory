Drop the 12 *Err forwarder methods for item, task, agent-session and
running-job rows from internal/factory/store.go; callers now invoke the
embedded internal/store methods (Item, Items, ItemsWithStatus, Task,
Tasks, AddAgentSession, ...) directly.

Adds TestNoItemTaskForwarders and TestNoJobForwarders guards so the
forwarders cannot creep back.
