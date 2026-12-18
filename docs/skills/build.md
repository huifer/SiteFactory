# Pi build workflow

All build tasks run through Pi RPC. A task must define its working directory,
allowed commands, acceptance checks and a structured completion JSON object.
The Go executor applies file changes under the project workspace, rejects path
traversal, runs only the configured command allowlist, retries failures, and
writes task/execution logs to SQLite.
