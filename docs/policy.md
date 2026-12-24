# Policy

Everything haha is allowed to do comes from one file, `policy.yaml`, in the directory you start the daemon in.

**The governing rule: anything not matched by a rule is denied.** There is no default allow, no free `*`, and an empty `rules` list means the daemon can do nothing at all. Every new action you want the agent to be able to take is a line you write on purpose.

## The format

```yaml
apiVersion: haha/v1
rules:
  - path: "~/code/haha/**"
    action: read
    require: allow

  - path: "~/code/haha/**"
    action: write
    require: approve

  - path: "~/code/haha/**"
    action: exec
    require: approve
```

Three fields per rule:

- **`path`**: a glob, matched against the absolute, cleaned path of the file. `~` expands to your home directory. `*` matches inside one path segment, `**` matches across as many directories as it likes.
- **`action`**: one of `read`, `write`, `exec`. `exec` matches the command line as a string, not a path.
- **`require`**: one of `allow` (go ahead), `approve` (ask on the terminal first), `deny` (refuse).

The top level has one other field:

- **`apiVersion`**: `haha/v1`. The daemon refuses to start on an `apiVersion` it does not know, rather than guessing at what the file meant.

## Precedence: first match wins

Rules are read top to bottom. The first rule whose `path` and `action` both match decides, and nothing below it is looked at.

That means narrow rules go above wide ones:

```yaml
apiVersion: haha/v1
rules:
  - path: "~/code/secrets/**"
    action: write
    require: deny

  - path: "~/code/**"
    action: write
    require: approve
```

If those two were the other way round, the deny would never be reached and the agent could write to `secrets/`.

There is no scoring, no "most specific wins", no longest-glob tiebreak. First match wins, in file order. It is one sentence to remember and one loop to implement.

Because a new rule is appended to the end of the list when you answer `always`, an approval can never widen past a `deny` that sits above it. That is deliberate: approving once teaches the policy file, it does not rewrite it.

## Versioning

`apiVersion` exists from the first commit so the format can change without breaking anyone's file. A future `haha/v2` may rename fields, add actions or change what a missing field means; a v1 daemon reading a v2 file stops with an error instead of quietly applying half of it. When v2 lands, the daemon will read both for a while and `haha check` will tell you what to change.

## What the policy file cannot do

- It cannot stop a command you approved. Matching `exec` on a command-line string is a weak check: a shell can run the same thing in a hundred spellings. `require: allow` on `exec` is close to handing over a shell, so prefer `approve`.
- It cannot protect a path that a command touches. If `exec` is allowed, the policy file is out of the loop once the command starts.
- It cannot see through symlinks for you. Resolving a path before matching it is part of the work in milestone 5, and the README says so rather than pretending it is solved.

## Writing your own

Start from `policy.example.yaml`, change the paths to your own directories, and run `haha check` after every edit. Two habits worth having:

1. Allow `read` widely inside your project and `write` narrowly. Reading is recoverable; writing is not.
2. Keep a `deny` list at the top for `.env`, `~/.ssh` and anything with a secret in it, even inside a directory you otherwise trust.
