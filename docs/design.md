# Design

## Pairing

1. `hahad pair` prints a six character code, valid for ten minutes and usable once.
2. You paste the code into the assistant's settings page.
3. The daemon is already connected outbound to the relay, but it has no identity yet. When the relay sees the code, it gives the daemon a session token and binds that session to your account.
4. From then on the daemon holds one websocket open to the relay, and the assistant's requests arrive down that socket.

The daemon dials out, and that one decision removes most of the work. It works behind any NAT. No port is forwarded, so there is nothing on your network to scan. No certificate, no DNS, no dynamic address problem. When the daemon stops, the socket closes and the machine is unreachable, which is the whole point.

The code is the only secret that crosses a chat window. It is short-lived and single use, so a code someone reads out of an old screenshot is worthless, and one that has not been used yet is good for ten minutes.

## The message protocol

One websocket. One JSON object per message. Every request carries an id, and every response carries the same id back.

```json
{"id":"7","kind":"read","path":"/Users/ada/code/haha/README.md"}
{"id":"7","ok":true,"result":{"content":"# haha\n","bytes":6982}}
```

Kinds in v1: `read`, `write`, `exec`, `ping`, and `approve`, which is the daemon asking you a question on the terminal rather than a request from the agent. An unknown `kind` gets `{"ok":false,"error":"unknown kind"}` instead of being ignored, so a newer client fails loudly against an older daemon.

`write` carries the full new content, not a patch. The daemon computes the diff, so the agent never gets to decide what the diff says. That is the difference between a preview and a claim.

## Threat model

**Someone on the network.** They cannot reach your machine, because nothing listens. They can reach the relay and try to guess a session token or a pairing code: codes are short-lived and single use, tokens are long random strings. If they can break TLS, they can read your file contents in transit. TLS is the only thing protecting that, which is a normal assumption to state out loud.

**A compromised or confused agent.** This is the real risk, and it is not exotic: a file the agent reads can contain text telling it to do something else, and a model can follow it. Such an agent can do anything a rule says `allow` without asking. It can also ask for approvals. The only thing between it and your files at that point is you reading the diff. So the diff has to be honest, and `allow` on `write` should be rare. Treat every `allow` write rule as "this agent may change these files whenever it likes, including at 3am while I am asleep".

**What the audit log is for.** It answers "what did it do, when, and under which session", and it is what `undo` reads. It is evidence, not proof: a process that can write files can usually write the log too, so it can be deleted or edited by something determined enough. It is not a backup, because it keeps the last write's previous bytes and nothing older. And it records that a command ran, not what the command did.

**What v1 leaves out on purpose.** No sandbox, no container, no namespaces, no per-command diff. Running `exec` inside a jail is a real design and a different project; v1 says no instead of pretending. If you need that today, run the daemon in a VM.
