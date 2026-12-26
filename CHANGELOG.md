# Changelog

One line per change. Each release's page holds the detail.

Changes not yet released are files in [changes/](changes/). They join this file
at release.

Versions 0.2.0, 0.5.3, 0.6.8, 0.6.9 and 0.6.13 were never released. 0.2.0 was
tagged but shipped as 0.3.0. 0.7.2 was tagged but never published: its work
ships in 0.7.3.

## 0.7.4 (2026-12-26)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.7.4)

### Breaking

- **A key decides who uses an integration.** The action is `use` on
  `Integration::<name>`, such as `Integration::github`. It covers the tools, the
  HTTP paths and git. A key you have not narrowed uses every integration, as
  before.
- **Each call has a level: read, write, send or delete.** The package says which.
  A push and opening a pull request are `write`. A key that forbids `send` does
  not list a sending tool, and cannot call one.
- **An agent you made from Builder, Designer or Reviewer before keeps the lines
  it had.** New ones may not write through an integration, so they neither push
  nor open a pull request. To hold an older one to that, add `forbid write` on
  `Integration::*` to its key.
- **A key you gave `read` alone no longer pushes.** It still fetches and reads.
- **No integration call waits for you.** An Allow, Ask or Forbid that named one,
  such as `tool:github_git_push`, does nothing now. Put a line on the agent's key
  instead.
- **A key's tool list has the integrations' tools it may use.** Only a turn's
  list had them before.
- **A refused call is an `action.refused`** with the line, the tool and its kind.
  It was a `tool.refused`.
- **The record names a tool that a service has and its package does not,** once,
  as `integration.tool_unoffered`. No agent is offered it.
- **If you write packages:** `tool:write` is a new kind, for a tool that makes or
  changes something and does not post in public. The policy presets `builder` and
  `poster` name an integration now, and `poster`'s input is `integration`.
- **An agent's mode only says where its edits land:** in your folder, or in a
  copy. What the agent may do is up to the lines on its key.
- **A new Copy agent gets two lines on its key:** `forbid permissions` and
  `forbid applyWorkspace`. The reply to the create shows them in `policy`. If you
  send your own `policy`, or the package has one, the key gets only that. Add the
  two lines to it if you want them.
- **Changing an agent from Direct to Copy adds the two lines.** Changing it back
  takes none off. The reply says so.
- **A Copy agent can now read, stop and rename other sessions,** and remove their
  triggers. Before, it could only do that to its own work. To stop it, write a
  line, such as `{"forbid": [{"action": "stopTurn"}]}`. It still updates,
  discards and closes only its own copies.
- **A Direct agent can now apply any copy,** not only the ones its own session
  made. To stop it, write `{"forbid": [{"action": "applyWorkspace"}]}`.
- **An asked agent keeps its full key in a copy.** Before, a Direct agent asked
  by a Copy agent lost its permissions in the copy. Now it does not. If a Copy
  agent should not ask it, forbid `startTurn` on it.
- **A list with no `session` now holds every session the agent may read,** for a
  turn in a copy too. This holds for `GET /api/v0/turns` and `GET /api/v0/events`.
- **No tool call waits for you.** A call runs or is refused at once. Approvals
  are gone: `GET /api/v0/approvals` and `POST /api/v0/approvals/{id}` answer
  404, and a turn is never `waiting-for-approval`. To see something before it
  goes out, let the agent end its turn with a draft, and ask an agent that may
  send it.
- **The rules list is gone.** Allow, Ask and Forbid in Settings decide nothing
  now, and their routes, `/api/v0/settings/permissions`, answer 404. Rules you
  stored stop applying. The upgrade prints them once. If you had any, write the
  limit as a line on the agent's key:
  `{"forbid": [{"action": "startTurn", "on": "Agent::**"}]}`.
- **AgentBus reads no shell command.** A Forbid on `git push`, say, has no
  successor for a push with your own credentials: the box limits what an agent
  writes, not what it runs.
- **Sandbox is gone.** A Sandbox agent, and a Sandbox workspace, is now Copy, in
  the same wall. A request with `"mode": "sandbox"` gets 400.
- **In the box each tool's own permission checks are off.** The box is the
  limit. Before, a Sandbox turn kept them on.
- **Agents may apply is gone.** A line on an agent's key says it now:
  `forbid applyWorkspace`.
- **Three settings stay and have no route:** `home_files`, the history budget
  and the minutes before a copy is put away. They keep the values you set. To
  change one, do it before you upgrade.
- **Upgrade when no turn runs.** The upgrade refuses while a turn or a command
  runs. Old approvals in the record can still be read.
- **The cost cap, the idle days and the instructions text left Settings.** No
  cost stops work now: `GET /api/v0/costs` says what it cost. No session is
  archived by itself: you archive one. What you want an agent to be told is its
  description, or your folder's `AGENTS.md`. `GET` and `PUT
  /api/v0/settings/instructions` are gone, and so are `limits` and
  `archive_idle_days`.
- **A turn an agent or AgentBus starts stops at 180 minutes,** or at the
  `timeout_minutes` its request names, up to 240. No setting changes the 180.
  Your own turns have no limit, as before.
- **The upgrade prints your own instructions text if you wrote one.** The new
  release tells it to no turn and has no route that shows it. A turn limit you
  set above 180 minutes, or turned off, no longer applies either.
- **A new Direct agent runs in the box,** a wall around your folder: it writes
  there and nowhere else. Save the agent with `"box": "none"` to run it with no
  wall, as before. The upgrade does that for each Direct agent you have.
- **An agent's key decides if it may run with no box.** The line is
  `{"action": "box", "on": "Box::none"}`. Your root key holds it, and so does
  every key you did not narrow. Without it, a turn that asks for no box ends
  failed and names the line. `forbid permissions` takes it away too, unless you
  add `"except": ["box"]`.
- **Update your runners.** A turn in the box in your folder itself waits while
  its machine's runner is of 0.7.3 or older.
- **AgentBus's own tools now have one plain name everywhere, such as
  `mcp__agentbus__ask_agent`.** Before, the name had random digits in it, and it
  changed each time the runner restarted. A session lost its tools' names at each
  restart, and a prompt, a permission or a script could not name a tool. Nothing
  random protects the tools: each call is checked with the turn's key, as before.
  The first turn of a session after the upgrade loads the tools again, and the
  model reads the session once at the full input price. You have nothing to do,
  with one exception: if a config of yours has an MCP server named `agentbus`,
  rename it. That name is AgentBus's own. A turn does not use a server of yours
  named `agentbus`, and Codex will not start if yours runs a command. A longer
  name, such as `agentbus_reports`, is yours. Outside the box, OpenCode still
  follows your own rules for it, because AgentBus allows only its own tools, each
  by its full name. One case to avoid there: OpenCode joins the server's name and
  the tool's name with `_`, and writes a dot or a space in them as `_` too. So a
  server `agentbus_ask` or `agentbus.ask` with a tool `agent` has the same full
  name as AgentBus's `ask_agent`, and OpenCode cannot tell them apart.
- **Upgrade your data once.** Let your turns end, or stop them. Stop agentbus.
  Run `upgrade074`, which comes with this release, with your data folder:
  `upgrade074 ~/.local/share/agentbus`. Read what it prints, then start again.
  Until you run it, this release does not start on the folder.
- **From before 0.7.3, install 0.7.3 first** and run its `upgrade073`. That
  program is not in this release. The install script leaves an old one where it
  is.
- **Your agents run as before.** A Direct agent still runs with no box, and the
  keys above it are changed to allow it where they did not. A Copy agent's key
  gets `forbid permissions` and `forbid applyWorkspace`, which its mode did
  before.
- **What a Copy agent made keeps what it had.** Its keys and agents move up to
  the key above. Removing the Copy agent then no longer ends them. If the Copy
  agent's key had lines of its own, what it made stays there and loses those two
  things too. The upgrade names each one.
- **The upgrade says what changes for you:** the settings that stop applying,
  your instructions text, and what an agent may do now that it could not.
- **The way back.** The upgrade first copies `jobs.db` beside itself and prints
  the copy's name. Stop agentbus. Move `jobs.db` out of the folder, and
  `jobs.db-wal` and `jobs.db-shm` if they are there. Copy the copy to `jobs.db`,
  and start 0.7.3 here and on every runner. What you did since the upgrade is not in it.

### Added

- **An agent can set a time limit when it asks another.** `ask_agent` and
  `start_agent` take `timeout_minutes`, from 1 to 240, as the API does. Without
  it the limit stays 180 minutes. A value out of bounds is refused before
  anything is made, for `run_command` too.
- **One read says why a turn's model calls failed.** Each call in
  `GET /api/v0/turns/{id}/calls` now has its error, and says when the model or
  the tools changed from the call before. `GET /api/v0/turns/{id}` counts the
  failed calls by error, in `failed_calls`. Both work for past turns.
  From this release on, a failed call also has the vendor's error type and
  request id, and a call says what AgentBus left out of the session's history.
- **An integration can have its server on the runner's machine.** Its package
  names an address there, such as `http://127.0.0.1:9010/mcp`. The runner of the
  turn that asks makes the call. AgentBus decides and records it first, as every
  call.
- **No package for such a server comes with this release.** You write your own,
  for a server you run, and build AgentBus with it:
  `tools/pack-registry.sh --from <your registry>`.
- **Adding one asks no machine.** Its tools are listed once a turn runs where the
  server is. Where nothing answers, a call fails and names the address and the
  runner.
- **An API key cannot call one.** Only a turn runs on a machine.
- **Update your runners too.** The runner protocol is 20. On an older runner such
  a call fails and says so. All else works as before.
- **If you write packages:** `http` is for an MCP server on loopback that takes
  no credential (`auth: none`). Every other address is `https`.

### Fixed

- **Antigravity's own reports on background tasks** no longer read as a message
  from you.
- **The total of `GET /api/v0/costs` says it is incomplete** (`cost_complete` is
  false) when a session lost every reply it had in the range. It read as a
  complete total before, `$0` when no other session had a call.
- **A push that breaks half way is recorded as broken.** When a turn's git went
  away during a push, the record could say that the integration's service
  answered with something that is not git's. It now always says that the request
  ended before it was whole.
- **Codex turns on gpt-5.6-luna** now count toward the total cost.
- **A command started after a stop is stopped too.** A script that catches the
  stop can start another command. That command heard nothing until the turn was
  forced to end, and could use up the whole wait. It is now asked to stop soon
  after it starts.
- **A package's link takes no `'`,** as it takes no other quote.
- **A message sent as a turn ends is taken.** For a moment it could be refused
  with "a turn is already running in this session".
- **A Claude Code session with many tools no longer fails its next turn's first
  calls.** After AgentBus was restarted, or a tool server was removed, the API
  could refuse every call with "Tool definitions/code execution functions cannot
  be mixed with other content". Claude Code then went on without tool search, and
  sometimes on another model.
  The last call Claude Code then tries was refused too, for an effort setting on
  an earlier message, and no longer is.
- **The service log goes on after a rotation that fails.** Before, when
  `logs/service.log` was full and its new file could not be opened, nothing
  more was logged until a restart.

## 0.7.3 (2026-12-25)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.7.3)

### Security

- **Slack app-level tokens** (`xapp-1-...`) are hidden in error text, as `xox?-`
  tokens already were.

### Breaking

- **Upgrade your data once.** Stop agentbus. Run `upgrade073`, which comes with
  this release, with your data folder: `upgrade073 ~/.local/share/agentbus`.
  Then start again. It gives every agent a key and keeps every key as it was.
  An `on` whose key had been revoked is turned off: 0.7.1 refused what it
  delivered. The upgrade removes no files. Until you run it, this release does
  not start on the folder.
- **The way back.** The upgrade first copies `jobs.db` beside itself and prints
  the copy's name. Stop agentbus, put that copy in the place of `jobs.db`, and
  start the older version.
- **Every agent has a key of its own,** made with it. The agent's turns act with
  it, and every turn's record names it. It has no value, so nothing can use it
  from outside. `GET /api/v0/keys` lists it, and an agent's reply has `key_id`.
- **A revoke is simple.** The key and every key made below it are refused from
  their next use. Turns the key asked for still run, those that wait too: a turn
  acts with its agent's key. Stop them yourself after a leak (`SECURITY.md`).
- **A turn whose agent's key ended asks for no more work.** It finishes, but a
  turn, an apply or another folder job it asks for gets 403.
- **Your first key is the root.** Revoking it ends every key and every agent.
- **Removing an agent ends its key,** and every key and agent made below it. A
  turn that names it gets 403, not 400.
- **`made_by` is always a key.** For what an agent's turn made, it is that
  agent's key.
- **A key has a policy, and it decides.** A key starts with everything the key
  that makes it may do. Its policy only takes away: `allow` keeps only what it
  names, `allow: []` keeps nothing, and `forbid` wins. Every request must pass
  every key up to the root key, your first one.
- **Nothing you use changes by the upgrade.** Every key and every agent may do
  after it what it could before. Narrow them yourself, when you want to.
- **A refused call says why.** The 403 names the action, the line that refused
  it, whose act it was and the keys that decided. The record keeps it as
  `action.refused`, refused reads too.
- **A running turn keeps the lines it started with.** A change to its
  agent's key, or its end, reaches the agent's next turn. Press Stop to end a turn now.
- **`by_turn` names the turn** that asked for a key, beside `made_by`.
- **An agent's name may not hold `*`**, since a policy reads it as a pattern.
- **The event stream leaves out what a key may not read.** An event of no
  session, such as a key's change, goes only to a key that may read what it
  holds. A key with no lines taken away sees every event, as before.
- **A revoked key's open event stream closes,** within 15 seconds, and sends
  nothing recorded after the revoke. A changed policy holds on an open stream.
- **A refusal repeated within a minute is counted, not recorded.** The next one
  says how many were left out, in `repeats`.

### Added

- **See what work cost** with `GET /api/v0/costs?by=…`: by the key a turn acted
  with (`acting_key`), the key that started the work (`starting_key`), agent,
  session or turn, the most expensive first, over any time range. Calls with no
  known price are listed by model, never counted as 0. The first start after the
  upgrade builds an index for it: about 7 seconds on a record of 5 GB.
- **Claude Opus 5.6 and Sonnet 5.6 have prices.** Calls recorded before this
  release stay without one.
- **Change a key's policy** with `PATCH /api/v0/keys/{id}` and the version you
  read; a stale one answers 409. A key may only narrow itself, and a key above
  it may give back what it took away.
- **Read one key** with `GET /api/v0/keys/{id}`, the one you call with at
  `/keys/me`, and what a revoke would end, and which turns go on, at
  `/keys/{id}/made`.
- **Signing in to the cockpit again ends nothing.** What you make in the browser
  belongs to the key the sign-in acts with.
- **Make an agent that may do less** with `policy` on `POST /api/v0/agents`: its
  own key takes the lines.
- **A cockpit sign-in takes no policy.** Change the key it holds; the refusal
  names it.
- **A package says what it needs and how to get it.** An integration package says
  which token to make, with which rights, and where. A package can also name what
  a runner must have, such as `codex`, and how to install it. `GET
  /api/v0/packages` and `GET /api/v0/integrations` show each need, and whether it
  is met now. Beside its `how`, a need can have a `short` line of a few words
  and the `url` of the page where a person meets it.
- **Saved agents show `ready` and `why`,** as integrations do. `why` is the first
  need that is not met, in the package's own words. A turn on a machine without
  the agent's program ends with those words too, when its package has them.
- **An unmet need never stops an add.** You can add first and set up after.
  AgentBus installs nothing. Until an integration's needs are met, its calls are
  refused and not sent.
- **If you write packages:** an integration package whose service takes a secret
  must now have `needs.secret.how`. One whose service takes none may not.
- **A package says what its agent may do.** An agent package can list the
  policy lines its role needs, under `needs.policy`. `GET /api/v0/packages`
  shows them before you make the agent, and the agent's own key gets them. Your
  key must hold each `allow` line. Send `policy` to use your own lines instead.
- **Agents you already have keep their keys as they are**, whatever a newer
  package lists.
- **Add an integration, then set its token.** Add GitHub from its package with
  `POST /api/v0/integrations`, then save a GitHub token as the secret
  `integration/github`. There is no second form and no repository to name. Until
  the token is set, the integration is not ready, says what it needs, and sends
  nothing. If GitHub refuses the token or does not answer within 30 seconds, the
  token stays saved and the answer says why.
- **A policy line decides each step:** `createIntegration` for the add and
  `setSecret` for the token. A Direct agent has both.
- **A token goes only to its package's own addresses.** The package fixes them,
  and no request can name another. A service at another address is another
  package.
- **The token decides which repositories agents reach.** GitHub's own rules
  limit pull requests, as they limit pushes. AgentBus keeps agents to no
  repository and no branch. This replaces what the 0.7.2 list says of pull
  requests (one repository, from `agent/*` onto `main`), which no release had.
  It also replaces three more lines of that list: an add is from a package
  only, the token is set after the add, and a Direct agent may do both.
- **`GET /api/v0/integrations` says whether each one is ready**, or why not, and
  lists the ones you can add.
- **Each call through an integration is recorded** with its repository, when it
  names one: a tool's call as well as git's.

### Fixed

- **A stopped turn's script does not go on to its next line.** When a turn ended
  or was stopped, a script's running command could be stopped a moment before
  the script itself, which then started its next command. AgentBus now stops the
  script first. A script that ignores the stop still runs until it is forced to
  end, 5 seconds later.
- **A secret an agent sets through `call_api` stays out of the record** when a
  rule holds or refuses the call. Before, that record held the value.
- **A Claude Code turn no longer fails with the 400 that asks for the
  `inline-tools` beta** (`tool_addition blocks require anthropic-beta`). A
  request that does not carry the beta is sent without the earlier turns'
  tool announcements, and they stay out for the rest of that turn.
- **A Copy or Direct turn waits for no one again.** A command named by a
  variable, such as `$DIR/tool`, was held for a person and then refused, though
  no rule asked, and `run_command` refused it too. It now runs, unless one of
  your Forbid rules could be it.
- **The runner that `agentbus up` starts leaves when `up` stops during a
  restart.** It could stay behind and keep trying to reach the stopped `up`.
  Since 0.7.1 a restarted runner waits for a control that does not answer.
  The one `up` starts now stops instead, and an `up` that still runs starts
  the next one.

## 0.7.2 (2026-12-23)

Tagged, never published. Everything here ships in 0.7.3.

### Security

- **A Copy or Sandbox turn no longer reads the secrets' list**:
  `GET /api/v0/secrets` is now at level permissions, as setting and removing
  a secret are, and answers such a turn 403 (it answered 200 with the names).
  An API key and a Direct turn read it as before.

### Breaking

- **A Forbid rule applies in every mode**: Direct and Copy turns still allow
  every command and tool, but no longer what you forbid. An OpenCode or
  Antigravity turn with a forbidden command now refuses to start in Copy and
  Direct too, as it does in Sandbox. So does an OpenCode or Antigravity Copy
  turn when you forbid `tool:edit`: with its own checks off it could not
  keep edits off.
- **Archiving a session now removes its files.** Its own home and its
  workspace's copy go from every machine that holds them, with any work in
  the copy you did not apply. Nothing checks for such work first: apply what
  you want to keep. Your folder is never touched, and what happened stays in
  the record. A turn that runs then finishes first, and a machine that is off
  removes them when it is back. A copy that another open session of the
  workspace shares stays until that session is archived too.
- **AgentBus can archive idle sessions for you. It is off unless you turn it
  on.** Set `[workspaces] archive_idle_days` in Settings (Permissions) to a
  number of days. AgentBus then looks once a day, and archives each session
  with no turn or message for that long. Its home and copy go, with any work
  you did not apply. 0, the default, is off: no session goes by itself.
- **Only you archive a session by hand.** An agent's turn, in any mode, can no
  longer archive one; it can still rename one or bring one back.
- **A message to an archived session brings it back**, as `archived: false`
  does. Its next turn runs in a fresh copy of your folder and goes on from
  the record; an agent that kept its history in the session's home, such as
  Antigravity, gets the earlier turns as text.
- **Removing a saved agent removes its own home** (`home: agent`) from every
  machine it ran on, with the files it keeps there.
- The record says what went: each machine writes `files.removed` with the
  home, the copy, their bytes, the reason and the event that decided it.

  **Upgrade:** upgrade control and every machine together. An older runner
  refuses the removal, and the record says so. Sessions you archived and
  agents you removed before this release keep their files; to clear such a
  session, bring it back and archive it again.

### Added

- **Integrations**: add another service's MCP tools at the tools edge
  (`POST /api/v0/integrations`), from a package or by hand, with a person's
  own API key only: never a turn's token, nor a key a turn made. Control
  adds its secret (`integration/<name>`) to each call; no turn holds it,
  and removing the integration removes the secret. Set the secret before
  you add one. Setting it again later is taken at once; a call that had not
  left yet then fails, and is made again.
- **GitHub through the edge**: the `github` package offers GitHub's reading
  tools and pull requests from `agent/*` branches of one repository onto
  `main` (no merge, no edits to pull requests), and git's own clone, fetch
  and push.
- **What a push may do is GitHub's to say.** Its rulesets and the token's own
  rights are what limit a push. AgentBus limits no branch and refuses no tag,
  delete or forced push. Set the rulesets and choose the token's rights
  before you add the integration, and check that the token cannot bypass
  them.
- **git is passed through.** A turn's git reaches the service through
  control, which adds the token and passes git's bytes on as they come,
  without reading them. A refused push shows the service's own reason. No
  header of the service reaches the turn, and its error pages are replaced
  by fixed words. No size or time limit, and a small fixed buffer of memory
  for each request. A turn or a key has at most 16 git requests under way at
  once, and all of them 128.
- Your rules decide git by two names, `<name>_git_read` and
  `<name>_git_push`: allow, ask or forbid. An ask shows the repository. A
  push over 1 MiB asks twice, because git sends it as two requests.
- Each git request is recorded with its turn, repository, status and the
  bytes each way. A status of 200 on a push does not say the service took
  it: only git's own answer says that.
- Integrations stay a generic pass-through, never an adapter per service. An
  HTTP form never passes git's smart HTTP: that is the git form.
- **The record tells of machines asking to join and coming back**:
  `runner.asked` when a machine asks to join, `runner.declined` when that
  request is refused, withdrawn or expires, and `runner.back` when a runner
  that was gone asks for work again. A cockpit follows its Machines page on
  the event stream instead of polling. `agentbus join` withdraws its request
  on Ctrl-C (`DELETE /api/v0/runner/login`). `runner.gone` is now found from
  control's queue, so a restart of control neither repeats nor loses one;
  a runner's `runner.gone` and `runner.back` always take turns.
- **Policy packages**: a package of kind `policy` holds a key's or an
  agent's rules (allow, forbid, budget), and `POST /api/v0/packages/check`
  checks one, naming any unknown level, action or resource. Every build lists
  five presets: `default`, `read_only`, `builder`, `poster` and `organiser`.
  Nothing reads them yet: no preset limits anything in this release.
- **The event stream says when a turn is asked and taken, and when an on comes
  or goes.** `GET /api/v0/events` has four new kinds: `turn.asked` (a turn
  appeared in `GET /api/v0/turns`), `turn.taken` (a runner started on it, and
  makes its copy next), `on.registered` and `on.removed` (with why). A client
  can follow them in place of polling `GET /api/v0/turns` and
  `GET /api/v0/ons`. Each is stored once, and carries ids and reasons, never a
  prompt. A message a running turn takes in as a note is no turn, and gets no
  `turn.asked`. Turns and ons from before the upgrade get none.
- **Every operation names its level** in `openapi.json`, as
  `x-agentbus-level`: read, write, delete, send or permissions. It decides
  nothing yet; the classes still do.
- **A queued turn says when it may start.** `not_before` on a turn is the time
  it starts no earlier than, such as when AgentBus continues a turn after its
  vendor could not be reached. It is gone once a runner takes the turn.
- **A turn knows AgentBus's address**: every agent's environment holds
  `AGENTBUS_URL` beside `AGENTBUS_TOKEN`, the address its runner reaches
  control at, never plain http to another machine. An integration's `remote`
  is now a path a turn joins to it.
- **Wait for a turn to end with one read.** `GET /api/v0/turns/{id}?wait=25`
  answers as soon as the turn ends, or after that many seconds (25 at most) with
  the turn as it stands. A script or an assistant calls it in a loop, with no
  sleeps of its own.

### Changed

- **A long list of changed files is folded.** In a turn's result message, a
  list of more than 20 files shows a folder with many as one line, with how
  many files were added, modified and deleted. The note that your folder
  changed folds the same way. The record, the changes route and the diff are
  as before.

### Fixed

- **A turn set up while control restarts goes on once control is back.** It
  ended failed ("control's record of this session could not be read"), and
  so did a session's next turn when the runner still held an earlier turn's
  end to send first. The setup now waits for control, through a proxy's 502
  too, and a stop meanwhile ends the turn as stopped.
- **A turn queued while control restarts starts within 5 s of control's
  return.** A runner whose takes failed while control was away waited up to
  30 s between them, so such a turn could start a minute after control
  stopped. The runner now tries again at most 5 s apart.
- **An agent is told when a discard reset its session's copy.** The changes
  nobody applied are dropped, but the conversation still shows them. The next
  agent turn is now told so, once. When the copy was also removed since, it
  reads one text that says both.
- **A turn that gets the earlier turns as text is no longer told that dropped
  files are there.** On every such turn, the text says after which turn the
  working folder was removed or reset, and claims only the files changed since.
- **A finished preview is never answered "not found" to its runner.** When the
  one who asked read a preview the moment it ended, the runner could be told
  that its job was unknown, though its end was saved. A cancel had the same gap.
- **An integration says when the service refused its token.** Adding one with
  a wrong token used to say the service could not be reached. Now the add, an
  agent's later calls and git each say which it was: the token was refused
  (401), the request was refused (403, which can also be a rate limit), the
  service could not be reached, or it answered in a way AgentBus does not read.
- **After a machine is lost during a turn, the session's next message runs.**
  When it was already waiting, it could fail with "a turn is already running
  in this session": the queue let it go a moment before the record showed the
  lost turn as ended.
- **An agent is told when its session runs in a new copy.** An archive, a
  close or AgentBus's own put-away removes a session's copy, and its next turn
  runs in a new one. The first agent turn there is now told so, and that work
  the earlier turns did, commands included, and nobody applied is not in it.
  Before, the agent could still report files from the old copy. The record
  keeps the words in the turn's `context.added`, or in `context` on its
  `turn.started` when they go before the prompt, as for Antigravity.
- **A runner no longer makes an empty `.isolation` folder where it was
  started.** It did so when it asked git for its version.
- **On Linux, when the machine runs out of memory, the kernel picks a turn's
  process before the runner.** Every process of a turn or command is ahead of
  the runner for the kernel's own memory killer; a service such as
  systemd-oomd or earlyoom picks by rules of its own. A failed turn says when the
  kernel stopped a process for memory while it ran. A runner run by systemd
  needs `OOMPolicy=continue` in its unit; the README shows one.
- **A session's body may leave `workspace` out in the OpenAPI document**, as
  the field's description says: with `agent` and `folder` or `folder_ref`,
  AgentBus picks the workspace (#379).
- The OpenAPI document lists the 500 that `GET /api/v0/harnesses`,
  `GET /api/v0/folders` and `POST /api/v0/packages/check` send when the store
  cannot be read, as it already did for `GET /api/v0/runners`.
- **OpenRouter's cache writes are counted.** A Chat Completions reply's cache
  write tokens are now recorded as such, no longer as plain input. Its video
  and image token counts no longer raise a warning about an unknown field.
- **A runner behind a proxy with a body limit gets its turns' ends and
  records through.** A proxy such as nginx answers 413 to a body over its
  limit (1 MB by default). A turn's record now goes in smaller batches until
  they get through, and grows back to larger batches after a run of them goes
  through, so a limit that was raised is used again; a finish too big for the
  proxy goes again with its changes' diffs and contents left out, and marked
  as left out. Before, such a turn ended as lost, and every next turn of its
  session failed for up to 7 days.
  Not covered yet: a single changed file larger than the proxy's limit, since
  a file is uploaded whole, and a limit under about 350 KB. Raising the
  proxy's limit to 10 MB avoids most of these (nginx: `client_max_body_size`).
- **A proxy's 404 while control restarts no longer stops a running turn.** A
  runner read any 404 to its heartbeat as "this turn is no longer yours" and
  stopped the turn, and other refusals from a proxy in front of control could
  end a turn's setup, its changes or a restarted runner's sign-in. A runner now
  takes a status as control's only when control marked the reply as its own,
  and waits out any other as it waits out control being away.
- **One call that never gets through no longer holds a turn.** When control
  answers a runner but one call of a turn does not reach it (a proxy that
  refuses a big record batch with 413, or answers one route 503), the runner
  stops waiting after three tries in a row: the turn's end goes without what
  did not get through, and a record batch kept for later is tried less and
  less often instead of every two seconds. The turn's finish itself is tried
  for at least the attempt's lease first, so a proxy with one bad backend
  does not make a turn that finished well end as lost.
- **A turn's large events reach the record.** An event too big for one record
  batch, such as a long reply or a tool's whole output, now reaches control
  whole and in its place, sent in parts. Before, an event over about 1.5 MB
  was left out with only a line in the runner's log, on any runner, and one
  over a proxy's body limit held back the rest of its turn's record. When
  control is busy taking other large events, a turn's end waits for them, for
  about half a minute at most, and then goes without the rest of its record.
  What names a model call follows later; an event that names none, sent after
  the turn's end, is not stored. A turn that cannot start because a proxy
  refused its session's earlier turns as too large, or because control had no
  room for them, now says which.
  Still left out for their size: an event over 16 MiB, which a
  `record.left_out` in its place names with its kind and size; and every event
  over about 1.5 MB of a runner older than this release, as before. Behind a
  proxy whose limit is under about 350 KB, an event larger than that limit
  stays in the runner's outbox and holds back the rest of its turn's record.
  Behind a proxy with a body limit, turn changes now go in smaller packs too.
- **A runner's report reaches control as soon as control is back.** A report
  that met a stopped control (a new runner's first one, or one that changed:
  a login that ran out, a tool that appeared) now goes once control answers
  again, where it waited for the next probe, a minute later; until then a new
  runner was routed no turn.
- **Sign-in's 503 reply is described** in the OpenAPI document, so clients
  can handle sign-in being unavailable here.
- **A copy of a folder in a partly checked-out repository follows all of the
  repository's ignore rules.** When a sparse checkout left a `.gitignore` off
  the disk, above the folder, in it or below it, or in a repository's top, the
  copy did not see it, so files a turn generated, such as Python's caches,
  counted as its changes. The copy now reads that file from the repository's
  index, as git does. Where a partly downloaded repository never fetched an
  ignore file for a folder you have on disk, the copy, or its update, is
  refused with a message saying so; running `git status` in the folder
  fetches it. For a folder not on your disk nothing is refused: if a turn
  makes it, its files count as changes, as before. With git older than 2.35,
  a repository's top with a sparse index opens as before, without these
  rules.
- **Every end of a turn or command has one deadline.** A process that ignores
  SIGTERM could get a second grace period, or a third, when a turn or command
  was stopped, its runner stopped, or a turn ran on after its result. Now all
  it started gets SIGTERM when the end begins, also a process that detached
  itself, and SIGKILL when the one grace period ends. The end of a
  command begins when its shell exits, also when a process it left still holds
  its output; that process had a grace period of its own before.
- **The end of a turn cannot hang on a paused parent process** where the runner
  runs in its own user namespace on Linux. It waits for a listing of processes
  until 5 seconds after its deadline at most. When none came, the runner's log
  says so on a `run.unswept` line, and the runner's sweep looks again within
  about a minute.
- **A turn's end does not wait on a process that has already ended** where
  nothing reaps it, as in a container with no init process. It waited 5
  seconds.
- **On Linux, a process whose main thread has ended is still stopped** while
  its other threads run. It read as ended, so a turn's end could leave it.
- **A restarted runner on Linux stops what an ended turn left running again.**
  A runner in its own user namespace could not read the turn tags of
  processes its earlier start left, so its sweep stopped none of them. Its
  parent, outside the namespace, now reads them for it.
- **A turn whose take met a record write that failed starts on the next
  take.** Control kept the job it had claimed, so the turn waited out a 30 s
  lease before any runner could take it again. Control now gives the claim
  back at once.
- **A turn or command that ends leaves nothing running.** One that left a
  process which ignores SIGTERM could be reported ended a moment before that
  process was. AgentBus now waits until it is gone, for a second at most.
- **One usage field of the wrong type no longer loses a reply.** The text and
  tool calls are recorded, that count is left unknown, the call's cost is
  marked incomplete, and `schema.unexpected` names the field.

## 0.7.1 (2026-12-23)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.7.1)

### Security

- **A fork reads a repo's excludes file only when it is a plain file inside
  the copy.** A turn could set it to a pipe, and the fork then waited for
  good.
- **An AgentBus key in a Basic credential is refused however its base64 is
  written.** Spaces, line breaks or other stray characters inside it,
  base64url, and `basic+` in a query no longer let the key reach a vendor.
  The value is read the way lenient decoders read it. Ordinary credentials
  still go through.
- **A runner no longer learns whether another session's files exist.**
  Asking control which blobs it lacks now answers "missing" for any blob
  outside the runner's own jobs, held or not. The runner sends such a file
  again, and control keeps it only when its content has the hash it was
  sent with.
- **A Claude Code or Codex turn's prompt is no longer on its command line.**
  It goes in on stdin. Claude Code's gateway settings, stand-in key, tool
  server config and instructions go in private files of the turn's own,
  removed when it ends. Other users of the machine can no longer read them
  in the process list.
- **A copy's checkpoints, forks and removal stay inside the copy.** The runner
  reads and changes a copy only within the copy's own folder, so nothing a
  turn does there can bring a file from outside into a checkpoint or a fork,
  or change a file outside.
- **A fork no longer takes git settings or objects from outside the copy**
  that a repo made in the copy points to.
- **A vendor's echo of a credential header no longer reaches the record**,
  even when the credential came in a hop-by-hop reply header or was shorter
  than 16 bytes. A credential header's value of 8 bytes or more is hidden
  as a whole word, whatever its letters. A shorter one is hidden only next
  to its name, in the shape it was sent in (`sid=7031`,
  `X-Auth-Token: ab12`), never as a bare word. One echoed as a JSON number
  is hidden as the string `"[hidden]"`.
- **Apply never writes a Windows spelling of `.git`**, such as `git~1` or
  `.git.`, matching git's own rules. On a Windows disk (WSL `/mnt/c`) a
  turn on the overlay could write a repo's hooks through one.
- **Built with Go 1.27.5, klauspost/compress 1.20.5 and golang.org/x/text
  0.39.0.** A crafted zstd body sent to the gateway no longer panics its
  handler (GO-2026-6865). A file name with invalid UTF-8 no longer hangs the
  same-name check of a copy or an apply (GO-2026-5970). Go's fixes since
  1.27.1 are in too, most of them in `net/http`. File names now case-fold by
  Unicode 17.0 instead of 15.0. Building from source needs Go 1.27.5.
- **A passphrase is hidden as a password is.** In error text, the value after
  `passphrase=`, `"passphrase":` or a `--passphrase` flag is hidden. The value
  of a variable or header named like `SSH_PASSPHRASE` is remembered and hidden
  wherever it appears, within the limits SECURITY.md lists.
- Redact quoted credentials after `Bearer` or `Basic` in error text.
- **A revoke ends a turn's use of your stored keys at once.** Before, a
  turn below a revoked key could still get a stored vendor key from
  control's relay until its runner stopped it, up to 30 seconds.
- **A revoked key's message no longer reaches a later turn as a note.** A
  message a working turn held when its key was revoked is never given to the
  session's next turn: it ends withdrawn.
- **The built-in runner's enrollment token is better kept.** `agentbus up`
  hands it to its runner privately, no longer in the runner's environment.
  The token adds one runner only. A new runner can no longer take over a
  machine whose runner is still running: only `agentbus join`, which you
  approve, can do that.
- **A runner's report that names another machine** than the one it joined as
  is refused before any of its plan usage is recorded.
- **A request to join a machine is taken only from a program.** Web pages can
  no longer ask to join or read the reply. `agentbus join` works as before.
- **A waiting machine whose id belongs to a machine running now says so**
  (`machine_online` on the Runners list), so you know approving it moves
  that machine.
- **A turn's own files are private to it.** The file that gives an
  Antigravity turn its tool server now sits where no other turn can read
  it, in Direct and Copy alike. A Copy turn now sees no other session's
  folders on its runner, including sessions opened after it started.
- **Redaction keeps a running turn's secrets** however many other calls
  reach the runner's gateway meanwhile.

### Breaking

- **Runner ids in the API are now machine ids.** A machine has one id,
  `con_` and 16 hex digits, which it makes once and keeps in its data folder.
  `GET /api/v0/runners` lists it as `id`, and `GET /api/v0/runners/{id}`,
  `POST /api/v0/runners/{id}/remove` and
  `PUT /api/v0/runners/{id}/turns-at-once` take it. A `run_` id answers 404:
  a script that saved one uses the machine id instead. The `runner` field of
  the harnesses, folders, a session's copy, plan usage and the `runner.*`
  events names the machine too. Events stored before this release keep the
  `run_` id they were written with.
- **Approving a machine answers 204, with no body.** The machine is listed by
  its machine id, which `agentbus join` now sends from its data folder.
- **A machine that joins again keeps its row.** Running `agentbus join` again
  on the same data folder no longer leaves a second row: the machine keeps
  its turns at once, and its sessions keep taking turns.
- **Model keys moved to the secret store. Set each key again after
  upgrading.** Use `PUT /api/v0/secrets/model/<name>` with
  `{"value": "..."}` and `If-None-Match: *` (to replace one, `If-Match:
  "<version>"`, in quotes). The names are `openrouter`,
  `anthropic`, `openai`, `gemini` and `xai`. Until a key is set, a turn
  that needs it ends with a sentence naming the secret to set.
- **A value already stored under `model/<name>` before this release is used
  from now on.** Check `GET /api/v0/secrets` after upgrading.
- **`PUT` and `DELETE /api/v0/subscriptions/{name}/key` are removed.** They
  answer 410 with the route to use instead. `GET /api/v0/subscriptions`
  still shows in `api_keys` whether each key is set, and `env_keys` is gone.
- **Control no longer reads an OpenRouter key from its environment.** An
  agent's `key_env` names the variable its CLI reads. That variable holds
  only a placeholder.
- **Your old key files stay where they were.** They are
  `<data folder>/subscriptions/<name>.key.json`. AgentBus no longer reads
  them and does not remove them. They hold your keys in plain text, so
  remove them yourself once the new keys work.
- A key can be set and removed, never read back. Control sends each model
  call with the key on it, and only to that key's vendor.
- **Upgrading from a release older than 0.7.0 means upgrading to 0.7.0
  first.** Start 0.7.0 once, then install this release. Control no longer
  brings an older record, settings or copy up to date at its start.
- **Control no longer copies its data folder or imports the settings files
  of 0.4** (`permissions.toml`, `instructions.md`, `agents.json`). Settings
  live in `settings.db` only.
- **A retired policy key is refused** like any unknown key, in a
  `PUT`/`PATCH /api/v0/settings/permissions` body and in a file: `edit`,
  `subagents`, `[agent_api] tools`, `isolation`, `unlisted` and the rest.
  Send the rules instead (`allow`, `ask`, `forbid`).
- **A copy made before 0.6.11 is refused**, never repaired: close its
  session and start a new one.
- **The machine id has one key, `machine`.** Runners and control no longer
  send or read `connector`, and `GET /api/v0/folders/{id}/home-files` no
  longer reads `?connector=`. Upgrade every runner with control.
- **`POST /api/v0/workspaces` no longer takes `sandbox`.** Send `mode`
  (`direct`, `copy` or `sandbox`). A body that still sends `sandbox` gets
  400, as any unknown field does.
- **The runner has its own folder.** It is `~/.local/share/agentbus-runner`,
  or `$AGENTBUS_RUNNER_HOME` (it must be an absolute path). Its record,
  sign-in and folder list are in `state/`, which no walled turn can read. Its
  copies and homes are in `work/`. `AGENTBUS_HOME` now names control's data
  folder only, and a runner never reads it. The same rule holds for
  `agentbus up`, `agentbus runner` and `agentbus join`. A runner started by
  hand beside `agentbus server` hides control's folder from its turns with
  `-hide <control's data folder>`; `agentbus up` does this on its own.
  AgentBus moves no data. Before you upgrade:
  1. Upgrade when nothing is running: the Machines page shows no running
     turns, so each runner has sent everything to control.
  2. With the old version, apply or close every open copy. Copies do not
     move: a turn of a session whose copy stayed behind ends failed and
     says so.
  3. Before you start the new version, move each runner's machine id and
     sign-in into its new folder, so it stays the same machine and its
     sessions keep taking turns. On the machine that runs `agentbus up`:

     ```sh
     mkdir -p -m 700 ~/.local/share/agentbus-runner/state
     mv -n ~/.local/share/agentbus/folders.json \
       ~/.local/share/agentbus/runner.json ~/.local/share/agentbus-runner/state/
     ```

     `agentbus up` refuses to start until you have, and prints the lines
     with your own folders. If both folders already hold these files and
     they name different machines or sign-ins, it refuses without printing
     any line: it names both sets, and you choose one and move the other
     aside. On a machine that ran only a runner, move the
     same two files from its old folder the same way.
  4. Upgrade and start AgentBus.
  5. Move the old folders aside, and do not remove them yet. AgentBus no
     longer reads them, but an old copy may hold work you never applied, or
     commits an agent made there. On the machine that runs control,
     `agentbus up` or `agentbus server` (use your `AGENTBUS_HOME` in place
     of `~/.local/share/agentbus` if you set one):

     ```sh
     mkdir -m 700 ~/agentbus-old
     mv ~/.local/share/agentbus-copies ~/agentbus-old/
     cd ~/.local/share/agentbus && find . -maxdepth 1 \( \
       -name runner -o -name 'runner.json.replaced-*' -o -name outbox \
       -o -name finishes -o -name homes-made -o -name homes -o -name walls \
       -o -name blob-cache -o -name connector -o -name turn-folders \
       -o -name sessions -o -name worktrees -o -name login.lock \) \
       -exec mv -n {} ~/agentbus-old/ \;
     ```

     On a machine that ran only a runner:

     ```sh
     mkdir -m 700 ~/agentbus-old
     mv ~/.local/share/agentbus ~/.local/share/agentbus-copies \
       ~/agentbus-old/
     ```

     Then look for work you still want. Each old copy is a folder `ws_...`
     in `~/agentbus-old/agentbus-copies`. On Linux most copies keep their
     changed files in `.isolation/ws_.../u` there instead. Copies from
     before 0.6.9 are in folders named `sessions` and `worktrees`, in
     `~/agentbus-old` or in `~/agentbus-old/agentbus`. Copy the files you
     want out by hand. Do not run git inside an old copy: an agent could
     write its git settings, and git can run programs they name. Remove
     `~/agentbus-old` when you need nothing in it.
  Two installs on one machine: set both `AGENTBUS_HOME` and
  `AGENTBUS_RUNNER_HOME` for each.

### Added

- **Make an agent from a package.** `POST /api/v0/agents` takes
  `from: {package}` and `with` (the package's inputs). Fields you send win
  over the package's. A wrong input is refused with its field named. The
  agent records once what it was made from: it carries
  `from: {package, version}`, read-only, and the create's `settings.changed`
  event carries the same under `package`. Nothing updates it later; a newer
  package is a new agent to make.
- **An agent can have its own setup.** Create it with `home: agent`, and
  Claude Code and Codex read a config folder of the agent's own on each
  machine, not yours. It starts empty and lasts across the agent's sessions.
  `home` is set when the agent is created.
- The login comes from the **local login**, the login source of AgentBus on
  your own laptop: your login at its default place on that machine (Claude
  Code's default login, Codex's `~/.codex/auth.json`). A `CODEX_HOME` of
  your own is not reached.
- Release runner and control together: an older runner ignores `home` and
  runs the agent in your setup.
- **An agent with its own home can sign in once on a machine**: each
  machine lists its agent homes under `logins` on `GET /api/v0/runners`,
  with each home's path, whether it is signed in, and `line`, the tool's
  own sign-in for that home (such as
  `CLAUDE_CONFIG_DIR=<home>/.claude claude auth login`). Run that line on
  the machine as you; the tool keeps and renews the login in the home.
  The agent's turns then use that login, not yours, and never a key or
  token set in the runner's environment or a settings file. Until it is
  signed in, a Claude Code or Codex agent uses your login there. Once its home has been
  read signed in, it never moves to your login on its own: if the tool
  reads it signed out, the turn ends and names the line to run again.
  `home` cannot be changed later: to use your own login again, create another
  agent and start a new session with it. Codex
  keeps that login in a file in the home. The agent's home never holds
  anything of your login: a Codex turn on your login runs with a Codex
  folder of its own for that turn, removed when it ends, and the next turn
  continues from AgentBus's record. Runner protocol 18: a runner sends
  `logins` only to a control of 18 or more, so run the same release on
  control and every runner.
- **An Antigravity agent with its own home (`home: agent`) runs on its
  home's own login only**, never yours: agy keeps the login in a file in
  the home. It runs once someone runs its home's line on each machine it
  runs on. `GET /api/v0/runners` lists each home's line under `logins`;
  until then its turns end with a sentence that names the line.
- **Each home's sign-in line runs as the agent's turns there do**: it
  starts with `env -u` for every variable they run without, and sets what
  they set. For agy, the SSH variables are removed, since they change where
  it stores the login, and D-Bus is off, so a sign-in over SSH stores the
  login where the turns look.
- **Packages: ready-made agents.** `GET /api/v0/packages` lists the agent
  packages bundled into the release from the public registry
  (StaysUp/agentbus-registry), and `GET /api/v0/packages/agent/{name}`
  reads one. The registry is still empty, so 0.7.1 comes with none.
  `POST /api/v0/packages/check` and `agentbus packages check FILE...` check
  a package without storing it.
- **The runner manages its own disk.** Under its tight mark (15% of the disk
  or 20 GB free, whichever is less) it clears what rebuilds itself: temps and
  caches of copies with no running job, its blob cache, its store's free
  pages and its rotated service logs. A session's run log is never cleared
  to make room: it can't be rebuilt, so it goes only by the 30-day rule
  below. A copy's own files and unapplied work stay. Under
  its full mark (5% or 5 GB) it asks for no new turns; running turns, apply,
  discard and put-away carry on. The runner's storage report says `state`,
  `taking`, `why`, `freed_bytes` and `outside_bytes`.
- **Some clearing runs all the time, whatever the marks say.** A copy's
  caches and temps go after 24 hours with no turn there. A session's run log
  goes after 30 days unwritten. A job that runs keeps its files. The next
  turn makes what went again. Each removal is logged and counted in
  `freed_bytes`.
- **Session homes are kept.** The runner never removes a session's home,
  after a close or a put-away too. A home can hold a conversation that
  AgentBus cannot rebuild from its record: agy keeps its own in `.gemini`,
  and other agents keep their resume state there. A close can be undone, so
  a home goes only when a person removes it.
- **On macOS a copy counts only its own bytes.** A copy is a clone of the
  folder and shares its blocks, so ignored output such as `build/` no longer
  counts in full. Two limits: blocks that two copies share only with each
  other count in neither, so the figure is a lower bound; on Linux, reflink
  copies still count in full.
- **Runner protocol 17** for the disk marks: run the same release on
  control and every runner.
- **Each machine reports what its runner's folder holds**, in `storage` on
  `GET /api/v0/runners`: copies, caches, temps, agent and session homes, the
  store, blob cache, logs, and anything nobody made, with free disk and a
  `low` mark under 8 GB. It is a report only: nothing is removed for it.
- **Control has a secret store.** `PUT /api/v0/secrets/{kind}/{name}` sets a
  secret, such as `model/anthropic`, and `DELETE` removes it. A write names
  the version it read (`If-Match`), or `If-None-Match: *` for a new name.
  `GET /api/v0/secrets` lists names, versions, when and by whom. A secret is
  never read back. Each change is recorded as `secret.set` or
  `secret.removed`, with the name and who, never the value. Secrets are plain
  text files (0600) in control's data folder, not encrypted.
- **A turn names its agent and its folder by name.** `POST /api/v0/turns`
  takes `agent` as a saved agent's id or name, and a first turn may send
  `folder` (a folder's name, as `GET /api/v0/folders` lists it) or
  `folder_ref` in place of `session`: one call opens the session and starts
  its turn. When two folders share the name, add `on` (a machine's name or
  id); without it the answer is 409, naming each. An unknown agent, folder or
  machine is 400, naming it. Ids work as before. A first turn that is refused
  leaves nothing behind: no workspace, no session, and its key unused.
- **A turn's diff says when its changes were discarded**: `discarded` on
  GET /api/v0/turns/{id}/diff, as GET /api/v0/turns/{id} already says.
- **Each turn records its CPU time and peak memory.** A turn's `run.ended`
  and `GET /api/v0/turns/{id}` carry `resources`: user and kernel CPU time
  of the agent and the processes under it that ended before it, and the
  peak memory of the largest one. `run_command` commands are not in it. A
  turn whose runner was lost has none. Nothing acts on these numbers yet.

### Changed

- **An agent's description is its role, up to 16 KiB** (it was 500 bytes).
  Write one line on what the agent is for, a blank line, then the role. A
  turn is told it whole.
- **A session's copy belongs to its machine, not to a runner's sign-in.** A
  machine that signs in again (`agentbus join`, or a new enrollment) takes
  its sessions' next turns at once, with nothing to move. A machine removed
  and then joined again with the same data folder takes its sessions' new
  turns again; turns that were waiting when it was removed stay failed.
- Copies made under a 0.7.0 sign-in still take no turns after an upgrade:
  apply or close them first, as the 0.7.1 upgrade notes say.
- **Each document says who it is for** in its first line: the README,
  `/docs/llms.txt`, `AGENTS.md` and `CONTRIBUTING.md` (#482).
- **Claude Code's background commands go to `run_command`.** A `Bash` call
  with `run_in_background` is refused at the gateway with a reply that names
  `run_command`, and recorded as a refusal; `Monitor`, `TaskOutput` and
  `TaskStop` are hidden on turns with AgentBus tools.
- **A walled turn's `$TMPDIR` is short and its own:**
  `/tmp/ab-<uid>/<runner>/<turn>/`, about 31 bytes, made for the turn and
  removed when it ends. A Unix socket there fits under macOS's 104-byte
  limit, so agents and tests no longer fall back to the shared `/tmp`. A
  runner clears what a crash left in its own folder there as it starts, and
  never another runner's. A runner inside an agent's turn uses that turn's
  `$TMPDIR` instead.
- **A turn's `idempotency_key` matches the request exactly as sent, and is
  its caller's.** An agent or folder by name is another request than by id
  (409). An agent's key is its own session's; the person's API keys share
  theirs, as before.
- **A retry sent across this upgrade does not find its turn.** The person's
  gets 409 (check `GET /api/v0/turns` before sending a new key); an agent's
  starts a new turn.
- **A downgrade may fail to open the queue** once two callers used the same
  key. Upgrade again to this release.

### Fixed

- **Antigravity 1.6 runs walled on its own login again.** A Copy or Sandbox
  agy turn now finds the login, and one with no login ends at once with
  "Run `agy` on this machine", instead of after a 60 s sign-in wait.
- **A walled Codex turn starts on Linux** on a machine where Codex never ran
  outside a wall. The runner now makes Codex's `installation_id` and
  `thread-writer-locks` in `~/.codex` when they are missing; before, the
  turn failed at start with "Read-only file system".
- **A Claude Code turn whose prompt runs a command or skill continues its
  session** (a command of the project, the user or a plugin). Claude Code
  sends such a prompt as the command's name and arguments, then its text, and
  own replay did not read that as the prompt: such a turn after a session's
  first failed with `replay.failed`.
- **A command's result says how long it ran by the record,** from its turn's
  start to its end. It showed only the runner's last attempt.
- **A Claude Code turn whose prompt runs a command or a skill has its reply
  again** (a command of the project, the user or a plugin, `/init`). Its calls
  were marked as side calls, so the turn ended with no reply (#574). `/review`
  and a skill with `context: fork` still end with none.
- **A retry no longer runs over a stop or a newer turn.** After a vendor
  outage, AgentBus retries the failed turn later. That retry is now dropped
  when you stop the turn, or when its session gets a newer turn. The record
  says it was not needed, and why (#275, #281, thanks @sunit-dev1).
- **Codex turns on gpt-6.3-astra have a cost,** the model Codex now starts
  on. They were recorded at $0, and the cost cap did not count them.
- **A done report no longer waits for ever on a message sent as a note.**
  When a session lower in the work got a message as a note while it ran, the
  asker above was never told the work was done. Now it is told once.
- **Forbid sees a command in an argument with a variable,** such as
  `ssh host "git push $R"` or `tar -I "$HOME/bin/gzip"`.
- **The command guard reads each line in bounded time and memory**, so a
  huge brace expansion or a long `eval` chain no longer stalls the gateway.
- **Session and turn lists no longer read every approval in the record** to
  show which turns wait for approval; they read only the listed turns'. This
  keeps the lists' cost flat as approvals pile up. It is a scaling fix, not
  the cause of slow session lists seen under heavy load.
- **LiteLLM `provider_specific_entry` multipliers** keep working alongside
  unknown sibling keys and apply `fast` to long-context tiers too.
- **A release build no longer stops on one slow download** (#522): the
  tools pack retries each download, and keeps musl's licence text in the
  repo instead of fetching it from git.musl-libc.org.
- **A runner's report lands once.** One report of a runner's CLIs records
  one `runner.reported`, not two, and a runner no longer lists its CLIs
  without `reported_at` while its first report lands.
- **Every Anthropic model on sale has a price.** A call on Claude Opus 5,
  Sonnet 5, Fable 5, Opus 4.5 to 4.8, Sonnet 4.6, Haiku 4.5 or Mythos 5 to
  5.2 was recorded as $0 and incomplete, so the cost cap never counted it.
- **A runner's check of its CLIs leaves nothing running.** Antigravity's
  `agy usage` started a background updater that kept running after the check,
  and after the runner stopped. The runner now stops what each check started.
- **On macOS, a runner restarted mid-turn now stops what the turn left
  running**, once the turn has ended, including processes that carry no
  AgentBus tag. On some Linux machines a restarted runner does not
  find them yet. The
  runner saves each turn's process tree in its state folder. On macOS 13,
  Apple's own programs such as `/bin/sh` carry no readable tag, so the saved
  tree is the only way to find them; newer macOS (26) shows their tags.
  Still missed: an untagged program that left the turn's tree within 200 ms
  of starting, or whose parent ended while no runner ran.
- **A hook that calls the model before the agent no longer takes over the
  turn.** The turn's own line is now the one whose requests carry the
  person's message. A program that calls first, such as a hook, is a side
  call, and the agent's calls stay the turn's reply (#544).
- **Model calls of other programs in a turn no longer read as its reply.** A
  `claude -p` the agent's shell runs, or a subagent, calls the model under a
  system prompt of its own. Its calls are now marked `side`, as a harness's
  checks are: still recorded with their cost, but never the turn's reply and
  never its end.
- **A slow control no longer fails a runner's work.** A finish waits for control
  however long it takes, instead of answering 503 after 5 seconds; a runner's
  calls no longer give up after 10 seconds; and a restarted runner waits for
  control, as its other calls do, instead of stopping when its first call or
  report was not answered.
- **`agentbus up` says one line when it stops,** also when no turn is
  running. Before, a stop with no turn running said nothing (#482).
- **Starting a turn waits less on a busy service.** The key check and the
  turn route's own reads no longer stand in line with every write, and the
  count of jobs ahead is one read instead of one per job. Under a polling
  cockpit and busy writers, the slowest answer in a load test fell from
  about 264 ms to about 68 ms. A turn's own request to start a turn no
  longer waits in that line for its token's check either. What writes still
  does: a key's last-used time, once a minute, and a session's first turn.
- **git on macOS no longer fills a walled turn's record with refusals.**
  Apple's git shim keeps its cache of tool paths in the session's own cache
  now, not in the system's temp folder, which the wall refuses. Other
  writes there are still refused and recorded.

## 0.7.0 (2026-12-17)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.7.0)

### Security

- **Command guard treats `git --exec-path=<dir>` as opaque** and scopes git's
  data-only options (`-m`, `-S`, `-e`) to the subcommands that take a value, so
  `git rebase -m --exec=...` cannot skip a `forbid` or `ask` rule.
- An allow entry of git and only its options, such as `git -C repo` or
  `git --no-pager`, no longer allows every git command (`git push --force`
  too). It allows nothing, and saving one to allow is refused with a reason
  that asks for the subcommand. In ask or forbid it still covers every git
  command, and "always" on a command it holds adds that command's own entry.
- **A revoked API key cannot write or keep streaming**: in-flight writes
  check the caller's key chain with the write and return 401 if revoked,
  and open event streams stop when their key or an ancestor key is revoked.
- Hide values after bare `--credential` and prefixed secret flags (such as `--github-token` and `--db-password`) in error text.
- **A key right after an escaped line break or space is hidden in the
  record**, as in a JSON error body, Go's `%q` or a URL (`\n`, `\u000a`,
  `%0A`, `%20`), the same as in the text unquoted. So is an AgentBus key
  there in tool output and kept bodies, and a secret known by its place:
  after `Bearer` or `Basic`, after a flag such as `--token`, after a name
  such as `password`, and under a header's name.
- **Credential headers returned by a vendor (including `Set-Cookie`) are
  remembered and hidden** in recorded events and kept bodies, leaving
  `Set-Cookie` attributes and ordinary headers untouched.
- **Kept finishes on disk** hide credentials before writing to `finishes/`.
- **A Copy or Sandbox turn can no longer replace a folder an agent's tool
  reads on its next start.** Codex's `.tmp*` names are no longer writable,
  and on Linux a writable name pattern covers regular files only, never a
  folder.

### Breaking

- **One route asks a machine to act.** `POST /api/v0/folders`,
  `POST /api/v0/folder-lists`, `POST /api/v0/folder-makes` and
  `GET /api/v0/folder-checks/{id}` are removed. Send
  `POST /api/v0/machine-actions` with `kind` `folder.check`, `folder.list` or
  `folder.make`, and read the answer at `GET /api/v0/machine-actions/{id}`:
  `queued`, then `done` with `result`, or `refused`. A typed folder's 202 from
  `POST /api/v0/workspaces` and `POST /api/v0/sessions` is now this shape.
- **Old stored tokens are no longer listed or removed.**
  `DELETE /api/v0/subscriptions/{id}` is gone, and `GET
  /api/v0/subscriptions` no longer has `left_at`. A token file Connect kept
  on control before 0.6.11 stays in the `subscriptions` folder of control's
  data folder. AgentBus never reads it. Remove it by hand if you want it gone.

### Added

- **Turns that an agent or AgentBus starts now have a time limit**, so a
  stuck one no longer holds its workspace until someone presses Stop. It
  is the new `[limits] max_minutes_per_agent_turn` setting, 180 minutes by
  default (0 turns it off). Your own turns have no limit, and
  `timeout_minutes` on a request is used instead. A turn past its limit
  ends failed and says so, and the agent that asked for it hears so.
- **The AgentBus icon shows in the browser tab** on every page agentbus
  serves itself: the docs, the page a build without the cockpit shows at `/`,
  and the page that opens the sign-in link.
- **`agentbus record compact` writes a smaller copy of the record.** With
  the service stopped, it writes `events.new.db` beside `events.db`. The copy
  leaves out transport copies and the search index, and keeps each call's
  large top values once. It then checks the copy against the record, event
  by event and call by call. `-runner` does the built-in runner's record, and
  leaves out the turns control holds whole. The record is never written.
- **It never fills the disk.** It stops before the disk's free space falls
  under `-floor` (2GB by default), measured as it writes, and removes what it
  wrote. A failed check or a Ctrl-C removes it too.
- **`agentbus record swap` puts the checked copy in place.** It runs only if
  both files are still the ones the check passed. The record stays beside it
  as `events.db.before-compact`, and nothing removes it.
- **`GET /api/v0/runners/{id}` reads one runner's report**, the same as its
  row in `GET /api/v0/runners`, which now also holds its `folders` and its
  report's `generation`. Runners, folders, harnesses and machine actions are
  listed under Machines in the API docs.
- **A Copy turn that hits its wall is told what was refused and what to use
  instead**: the refused write by its path, with `$TMPDIR` for a temporary
  file or the paths the turn may write for any other. A refusal the wall's
  report does not hold, such as a refused `ps`, lists where the turn may
  write, its own `$TMPDIR`, and where its own processes are listed.

### Changed

- **Control starts and lists faster on a large record.** A start's upgrade
  checks read only the events since the last start. The first session list
  after a start, and every turn list, read the replies' usage from an index
  instead of each reply. The first start of this build makes that index once,
  which on a record of a few GB takes some seconds.
- **The service log times each startup step** (`startup.step`, `startup.done`,
  `startup.first_fold`), so a slow start shows where its time went.
- **The record grows more slowly.** Control no longer keeps the copies a
  runner sends a call in (its manifest, and an older runner's whole top) once
  it has kept the call. The search index now covers only what search reads,
  and keeps no positions: on a test store it went from 628 MB to 9 MB. It
  rebuilds itself once after the upgrade. Old rows are not touched.
- **See the record's size.** `GET /api/v0/runners` has `record`: the disk
  its file takes, how many bytes it adds a day, the free space on its disk,
  and a warning naming the free space and the data folder when under 8 GB
  are free.
- **Stopping `agentbus up` says when turns are still running.** The built-in
  runner keeps them going without `up`, and Ctrl-C printed nothing, so it read
  as having stopped the agents. The line names how many run and how to stop
  them: start `agentbus up` again.

### Fixed

- **An Antigravity command that runs in the background is recorded with its
  real result.** A command longer than its wait showed agy's "Tool is running
  as a background task" placeholder as its output; it now gets the output and
  exit code agy reports when the task ends.
- **An Antigravity turn's context is measured against Gemini's 1M window.**
  The gemini adapter keeps no request body, so the view found no model and
  used the 200k fallback: a turn 30% full read 150%. The window now takes the
  model the reply names when the request is not kept.
- **"Always" on an interpreter running a script** (`python scripts/check.py`)
  adds that script, not the interpreter alone, which also allowed `python -c`
  or `node -e` with any code.
- **Whoever asks hears.** An agent's turn sent into a session another
  session opened now reports back to the asking session, so its result is no
  longer lost.
- **A workspace still being made says so.** `GET /api/v0/workspaces/{id}`
  names the folder check to wait on, or why it was refused, instead of only
  "no such workspace".
- **Claude Sonnet 4 and Opus 4 are assumed to hold 200k,** not 1M, when the
  id has no minor (`claude-sonnet-4-20250514`, `anthropic/claude-opus-4`), so
  own replay's history budget no longer overruns their window.
- **A claude session's second and later turns no longer fail** with "the
  first system message has no \"# Environment\" section". Own replay now
  reads the first system message in either shape Claude Code sends it: the
  bare heading, or each section wrapped in its own `<system-reminder>` block.
- **A change's diff and its line counts are git's own.** A file changed in many
  places, such as a lockfile with 519 lines added in 40 places, was shown as
  its whole middle removed and added again (+6202/-5683). The runner now asks
  the git in AgentBus's tools bundle for each diff, so the text and the counts
  are what `git diff` shows. A runner with no git says so on the preview
  (`diffs_why`) instead of showing a count.
- **Committed events survive a power cut or hard stop.** Each event is synced
  to disk before control or a runner acts on it.
- Permissions reject an infinite cost limit and name the setting to fix.
- Long folder names no longer break runner reports at a split UTF-8 character.
- **A body past 64 MiB is refused, not buffered whole.** A watched model
  request that big gets 413 and is sent nowhere, and the refusal is recorded
  under its turn. A vendor reply that big, a quota answer that big, or an SSE
  line that never ends stops the copy at the bound and fails that one call.
  Before, any of them could grow the gateway's memory until the process
  died, losing every turn it served.
- **Homebrew 7 install instructions** add `brew trust --formula
  staysup/tap/agentbus` before `brew install`.
- **A rule no agent can apply is refused when saved**, with a reason that
  names the rule, the agents and why: `tool:Edit` or `tool:Write` (did you
  mean `tool:edit`?), `tool:read`, `tool:subagent`, `ask` on `tool:edit`
  (no agent can hold an edit), and commands the guard reads as other words,
  such as `a && b`. Before, they were saved and did nothing. Rules saved
  before are kept, and the policy lists them in `not_applying`.
- **"Always" adds only what the approval showed.** An approval lists every
  rule an always adds, in `rules`. `git -C repo status` suggests
  `git status`, not `git`, and a command with an option before its
  subcommand suggests no rule.
- **A turn you started is no longer lost when your machine sleeps** (#183). If
  your machine slept, or control stalled, for more than half the 30 s lease
  while a turn ran, control found the lease run out the moment it woke and ended
  the turn `runner_lost`, though control and its runner both came back. Control
  now adds the time it was away to the lease of each attempt that still had one,
  as it already did when it starts. A runner that stops answering still loses
  its turn, and so does one whose own machine sleeps while control runs.
- **A message sent after a Discard is no longer given to the turn the discard
  drops.** With a turn still working, a message sent after a discard, update
  or close of the workspace was asked for went to that turn as a note: the
  discard then dropped what the turn did with it, and nothing ran afterwards.
  The message now waits behind it, as a turn does, and runs after the discard.
- **A note no longer breaks a Claude turn's history.** A note sent while
  Claude Code worked went after its own system message, so Anthropic refused
  the call. Claude Code then resent it in its older layout, and AgentBus read
  that as a compaction and sent the turn on without the session's history.
  Notes now go before that message. The older layout carries the history.
  A compaction needs the harness's summary. A refused call is never the next
  turn's history. Sessions that already hold the bad pair are read mended.
- **The record says when AgentBus changed a model call.** `model.responded`
  has `edited` (`notes`, `history`). A new `note.held` event says why notes
  waited for a later call.
- **`agentbus open` on a build with no cockpit** prints the sign-in code for
  the API, not a link to the page that says the cockpit is missing.
- **The API reference names every harness an agent can be saved on**: a saved
  agent's `harness` said "claude or codex", missing agy and opencode. The list
  is now built from the harnesses themselves.
- The OpenAPI document lists `submitted` among the states of
  `GET /api/v0/turns/{id}/diff` and `/record`, which give it for a turn no
  runner has started.
- **An OpenCode preview build is not refused as older than 2.** A build of its
  beta or dev channel says a version such as 0.0.0-beta-19507, which read as 0.
- **A failed usage check no longer repeats a plan reading**: the next check
  that says the same records nothing new.
- **A huge `put_away_after_minutes` no longer puts a copy away at once.** From
  about 124 million minutes the deadline overflowed, so a number meant as
  "never" came due immediately. It now waits as long as it can.
- **A turn starts on a busy machine.** Control's queue answered a runner's
  idle requests for work by taking its one write connection each time, and
  handed that connection to a random waiter, so a turn's start or heartbeat
  could wait behind them without limit. An idle request now answers from a
  read, and the write connection serves callers in the order they asked.
- **A session's next turn reads its conversation from the prompt cache**
  instead of writing it all again. The tool server keeps one name per
  session. Who asked for a turn now comes after the history as a note,
  never in the system prompt. Claude Code's header is the session's first.
- **A model call the vendor refused is never a session's history.** The
  next turn is built from the last call the vendor accepted, with a note
  saying what came after it.
- **A turn never runs on less history without saying so.** When the record
  lacks part of an earlier turn, the turn's context names that turn, and a
  `history.missing` event records it.
- **OpenCode turns are told who asked for them.** They had no place for it
  before.
- **A runner no longer keeps a second copy of control's record.** A runner
  now reads a session's earlier turns from control. Once control holds a
  finished turn whole, the runner removes it from its own store. From start,
  beside its jobs, it removes what older runners left, turn by turn, only
  where control lacks nothing. The file stops growing; shrinking it is a
  maintenance step. Runner protocol is 15; control still takes runners of 13
  and 14, which keep their stores.
- **A turn whose history cannot be read from control does not start.** It
  ends failed and says to check that the runner reaches control.
- **A runner frees its store of large turns again.** Control took 10 to 23 s
  to say what it lacked of a turn with thousands of events, past the runner's
  10 s, so the runner kept every large turn with "control could not be asked".
  Control now answers in a few queries, whatever the turn's size, and stops
  when the runner stops waiting. A turn kept for another reason now says which:
  control did not answer in time, could not be reached, refused the
  connection, or sent a reply the runner could not read. A runner trims only
  against a control of this version or later.
- **Searching a session finds what Claude sent a tool** under any key, such as
  an issue `id` or a `status`. Those were skipped, while Codex's calls were read
  whole (#393).
- **A harness's own side calls no longer read as the agent's reply.** A model
  call that offers no tools, such as Claude Code's auto-mode check of a
  command, is recorded on its turn with `side` on its events. It never ends
  the turn, is never the turn's reply or one of its answers, and AgentBus
  passes it on as the harness sent it. A cockpit can fold it under its turn.
- **A turn is no longer lost when control answers its start too slowly.** A
  runner that did not hear control's answer to a turn's start sends it again,
  and control now counts each one as a sign of life. Before, a turn whose
  start answers kept arriving too late ended `runner_lost` 30 s after the
  first start, though its runner never stopped calling.
- **A queued apply, discard, update or close that is stopped or revoked
  has an outcome.** Its `GET /api/v0/workspaces/{id}/outcome` answered 404
  for good. It now reads the failed outcome, like one whose runner was lost.
- **An asked workspace stopped before its turn started is put away**: a turn
  stopped while its copy was still being made left the workspace neither put
  away nor kept. `turn.ended` now names the job's workspace
  (`job_workspace`).
- **A long session keeps what you told a working turn.** A message sent to a
  session while its turn works is given to that turn as a note. Once the
  history budget summarised that turn, the message was gone from the
  conversation, and so were AgentBus's own notes to the turn. The turn's log
  in the summary now keeps both, for Claude, Codex and OpenCode. A turn that
  was given many, or that many command lines ran after, keeps the newest of
  each kind, and a line says how many earlier ones are left out, so its log
  stays small enough to keep.
- Tool approval previews keep whole characters before the ellipsis.
- **The runner's trim says why it keeps each turn**: one `history.kept` line
  per kept turn, and its summary counts them by why. A turn whose only events
  the runner never sends is now removed once control says it ended there.
- **A turn no longer stays open while its agent waits on a background job.**
  Claude Code and Codex end their turn with a result line. If the agent has
  not exited 10 seconds later, AgentBus ends it and what it started. The turn
  ends as the agent's result said, and its `run.ended` says `lingered`.
- **What a scratch `agentbus up` runs inside a turn now ends with that
  turn.** Its turns and commands carry the outer turn as `AGENTBUS_WITHIN`,
  so the outer turn's end and the process sweep stop them too.
- **A retried turn is found again, whichever API key sends the retry.** Since
  0.6.15, `POST /api/v0/turns` with the same `idempotency_key` and the same
  fields answered 409, "other fields", when the turn was started before the
  upgrade to 0.6.15, or when another of the person's API keys sent the retry.
  The retry now finds the turn the key first started and answers for it, as a
  retry through the first key does.
- Retrying `POST /api/v0/turns` with the same `idempotency_key` now reports
  `failed` when the turn timed out or its changes could not be saved.
- Automatic cleanup keeps unrecorded workspace edits, including after a runner
  stops mid-turn and on upgrade from older workspace snapshots. Discard resets
  those edits. A failed reset keeps the original files and checkpoints, and an
  interrupted replacement is recovered before the copy is used again.
- **`agentbus up` says when Copy and Sandbox can't run** on a machine, and
  why (for example, srt is not installed), as soon as that machine's runner
  finds it, not at the first failed turn. It says again when they can.
- **A turn's update that takes nothing in names the right files.** Only the
  files conflict markers cannot show are named as such. The other files
  changed on both sides are named as held back with them.
- Negative token counts no longer lower the price tier for long prompts.
- **On macOS a Copy turn records every write its wall refused.** Refused
  writes that reached the system log together were recorded as one, so a
  busy Mac could record few of a turn's refusals, or none. The wall now
  starts its command once it is reading the log.
- **A turn's record says when its list of refused writes may be
  incomplete** (`refused.incomplete` on its last `wall.refused`), when the
  wall could not read the system log whole. The turn runs as usual.

## 0.6.16 (2026-12-13)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.6.16)

### Security

- **Keys have a policy, and Direct agents act as you.** Every API key
  stores a policy and who made it; every key is Direct in this release, and
  keys made before stay Direct. A Direct agent can now manage AgentBus as you
  can: settings, saved agents, keys and approvals. Copy and Sandbox agents act
  only on their own work and make no keys. Revoking a key revokes the keys
  made below it and stops their running turns.

### Breaking

- **A new agent needs a mode.** `POST /api/v0/agents` without `mode`, or
  with a word other than `direct`, `copy` or `sandbox`, is refused with 400:
  `mode must be direct, copy or sandbox`. Before, it made a Copy agent. An
  edit that leaves `mode` out still keeps the agent's mode.

### Added

- **ask_agent can follow up in the same session.** Name the session an
  earlier ask gave you: the agent gets the message in the same copy, as its
  next turn, or steered into its running turn. Only sessions your session
  opened, or ones below them, can be continued.
- **Browse and make folders on a machine through the API.** POST
  /api/v0/folder-lists lists the folders in one folder, starting at the home
  of the machine's runner. POST /api/v0/folder-makes makes a new folder.
  GET /api/v0/folder-checks/{id} reads the result of each. A new folder is
  not a session: start one in it with a typed folder, as before.
- **Every turn names its key and its policy**, including turns an agent asked
  for, delivered results and retries. A runner cannot set them.
- **Settings changes and approval answers name who made them** (`by`).
- **Every call is priced at API prices**, subscription calls included. A call
  with no known price reads as unknown in every total, never $0.
- **`turn.started` says where its model came from**: `request`, `agent`,
  `session` or `harness`.
- **Search in a large session is faster**: a background index skips pieces
  that cannot match.
- **start_agent starts an agent in a new copy of your folder** in one tool
  call, in the agent's mode narrowed to yours, and its result comes back to
  you once. It never holds up your own session, as ask_agent's can.
- **See the processes a turn started.** GET /api/v0/turns/{id}/processes
  lists each one still running, with its pid, command line and how long it
  has run. The machine that ran the turn answers.

### Changed

- **On a Mac, Copy and Sandbox turns run the developer tools' own `git`,
  `make` and `python3`** in place of the `/usr/bin` shims, which wrote a
  refused cache file and started slowly when HOME was changed. The folder
  goes just ahead of `/usr/bin` on PATH, so a Homebrew `git` still wins.
- **A turn's end stops the processes it started**, detached ones too, as
  best it can: a process that clears its own environment can slip past.
  Before, a turn that finished by itself left its servers running. A
  restarted runner stops what its ended turns left, and closing a copy
  stops what still runs in it. Run a long-lived process in your turn or
  with `run_command`.
- **The turn list, the plan usage on Subscriptions and control's once-a-second
  check for lost runners read only the rows they need**, so they no longer
  slow down as the record grows. A store gets its kept plan readings on its
  first start after the upgrade.

### Fixed

- **Antigravity finds its login in Copy and Sandbox on a Mac.** agy 1.5.29
  keeps it only in the Keychain. Its session's home now links your Keychains
  folder, so the turn works as in Direct. With no Antigravity login in the
  Keychain, the turn ends at its start and says how to log in, instead of
  waiting a minute on a sign-in link.
- Saving an app with a streaming step now returns a validation error.
- **The record no longer grows with every call by a list the agent resends
  whole.** A large value in a model request's top-level fields is now kept
  once and named by its hash, as the conversation is. A runner sends it the
  same way (runner protocol 14); control still takes runners on 13. Calls kept
  before read as they did.
- **zsh here-documents and macOS `tar` work in Copy and Sandbox.** zsh's
  temp files (`TMPPREFIX`) go in the turn's own temp folder, and `$TMPDIR`
  ends in a slash, as macOS's does.
- **Go no longer makes refused writes for its telemetry in Copy and
  Sandbox.** Its counts go to the session's cache, and your `go telemetry`
  setting still holds there.
- **A refused write in the system's temp folder says what to do:** use
  `$TMPDIR`, and give `mktemp` a template there.
- **The record shows the refused writes that matter.** Writes an agent's
  CLI makes that the wall refuses on purpose are marked `expected` and no
  longer use up a turn's 20. Names that differ only in a random part are
  one event with a `count`.
- **A folder inside a git repo, not at its top** (one package of a monorepo),
  now keeps the repo's .gitignore rules and tracked files in its copy, so
  Apply carries the same files git would (#428).
- **A list of models no longer waits on a process the harness left running:**
  Antigravity's models on an API key held the request, and each one after it,
  until that process ended (#339).
- **Each turn is told its real mode.** A Direct turn was told it worked in
  a copy and could not apply. The context now names the mode its workspace
  runs in, and points to the tools and the guide for the rest. Instructions
  still holding an old default read as the new one; edited ones are kept.
- **The OpenAPI document marks `mode` as required for `POST /api/v0/agents`**
  with its three values (`direct`, `copy`, `sandbox`), and restricts `mode` on
  edits to those values or empty/null to keep the current mode.
- The OpenAPI document no longer marks every policy key as required in the
  body of `PUT` and `PATCH /api/v0/settings/permissions`: a client sends only
  the keys it sets, as the service has always taken them.
- **An OpenCode older than 2 is refused with why.** A turn on OpenCode 1.x ended
  with OpenCode's own usage text. The turn is now refused, and the reply names
  the version found, the one needed and how to install it (#347).
- **A machine control refuses for running an older AgentBus now reads as that,
  whatever protocol its last call named** (#337). One whose call named no
  protocol at all read as "has not reported", or, for up to three probe
  intervals after a report it sent under a newer release, as signed in with its
  tools available.
- **A session in a workspace still being checked is accepted.** POST
  /api/v0/sessions no longer answers "no such workspace" while a typed
  folder is checked: its turns wait, then run, or end failed with the
  check's reason.
- **A Claude session you keep going no longer fails after its history is
  shortened** (#181). The `thinking` blocks from the first message a step
  changed on are left out, so Claude no longer answers 400 ("The block is
  bound to a different conversation"). A reply that held only reasoning becomes
  a note. Codex and OpenCode reasoning is not touched.
- **A queued turn's ahead count includes a job that is still finishing.** The
  previous job holds the workspace until it ends on control, including after
  its agent exits.

## 0.6.15 (2026-12-09)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.6.15)

### Security

- **API keys replace the main token.** Every key is the same kind: a name and
  your authority, shown once, kept only as a hash. Any key can be revoked,
  the last one too (`/api/v0/keys`). Every call is recorded under the key's
  name. Your old token keeps working as your first key. A new install shows
  its first key once, on the terminal. Keep keys where you like.
- **`agentbus open` needs no key.** It asks `up` through a socket in the data
  folder that only your OS user can open, with a proof read from the data
  folder, which no Copy or Sandbox turn can read. Run it on the machine to sign in
  again, even with every key revoked. Each sign-in is a key named after the
  browser and the day, which you can revoke.
- **Upgrade to 0.6.15 when no turn is running.** Turn tokens are now signed
  with keys of their own, made at the first start, never from a key. A turn
  that runs across the upgrade loses its token and ends.
- **A header credential written after a tab is hidden** in the record, as one
  after a space was (#301, thanks @ishahbazhassan).

### Breaking

- **Each saved agent has a `mode`**: direct, copy or sandbox.
  `POST /api/v0/agents` and `PUT /api/v0/agents/{id}` take it; a new agent
  with none is copy, and an update with none keeps it. `GET /api/v0/agents`
  shows it.
- **A session's turns are held to its agent's mode.** A copy or sandbox
  agent's turn in a workspace that works in the folder as it is, or a sandbox
  agent's in a copy workspace, is refused with 409 and starts nothing. The
  409 names the agent, both modes, and the call that changes the agent's
  mode. A direct agent works in any workspace, in that workspace's mode.
- **Asking a narrower agent gets it its own workspace.** When `ask_agent` or
  `review_turn` asks an agent whose mode gives less room than the asker's
  workspace, its session opens in a new workspace of the agent's mode, marked
  `asked`. From a direct workspace it is a copy of the same folder. From a
  copy (a sandbox agent) it is made from the asker's copy as it is now, so
  the agent sees the unapplied work; its own changes there are never applied.
  Its `.git` is a repo of its own, as in any copy: no remote, hook, stash or
  reflog of the asker's comes with it. This holds for every workspace made
  from another's copy.
  The agent's writes stay in its workspace. Both tools now return the
  workspace. `POST /api/v0/sessions` takes `agent` for this.
- **A reviewer reads only what it reviews.** `review_turn`'s reviewer may read
  the reviewed turn (the turn, its diff, changes and record), or the asker's
  unapplied set, and nothing else of the asker's. A turn the asker may not
  read is refused with 403. `POST /api/v0/sessions` takes `reviews`.
- **An asked workspace is put away by itself.** When a turn in it ends with
  nothing to apply, stopped turns too, its copy is removed at once. With
  changes it stays until they are applied or discarded. A later turn in the
  session makes a fresh copy: from the asker's copy while that still holds
  the work it was made from, else from the folder.
- **On upgrade, each agent takes the mode of its latest session**, once.
  Existing workspaces keep their mode. ⚠️ An agent never used in a session,
  such as a default agent (claude, codex, agy), becomes **copy**, so its
  turns in a direct workspace now get 409. To set it direct, send
  `PUT /api/v0/agents/{id}` with its name, harness and access, and
  `"mode": "direct"`.
- **A Copy or Sandbox turn never applies**, even with Agents may apply on: its
  token gets 403. A Direct turn applies a copy its session made, and any other
  in its reach when Agents may apply is on. The person's own token applies.
- **A turn's mode decides what its token may do**, read from the turn's job:
  where it reaches and whether it applies. Nothing else about the turn does.

### Added

- **A turn knows its agent.** Claude and Codex turns are told their saved
  agent's name and description, read at each turn's start.
- **A session starts from an agent and a folder**: `POST /api/v0/sessions`
  takes `agent` with `folder_ref` (or `folder`), and the agent's mode picks
  the workspace. A copy agent gets a new copy, a sandbox agent a new
  Sandbox copy, and a direct agent the folder's direct workspace. Naming a
  workspace still works, and one wider than the agent's mode is refused.
- **A message to a busy agent reaches it while it works.** The working turn
  gets the message at its next model call, as a note that names who sent it.
  The message stays a message: no turn of its own runs or shows, and
  `GET /api/v0/sessions/{id}/messages/{message}` says `delivered`, with
  `delivered_to` naming the turn that got it. If that turn ends first, the
  message runs next, as before. Not yet for agy, or messages over 2,048
  bytes: these queue as turns, and the answer's `steer` says why.
- **Withdraw a pending message.** `DELETE` on the message, or a stop of its
  turn id, withdraws it: it is never given and never runs, and it reads
  `withdrawn`. A message pending when its session ends is withdrawn too.
- **Runner protocol 13.** Run the same AgentBus release on control and every
  runner.

### Changed

- **A session's row shows its own agent**: `shell` for a command session,
  the session's agent for any other, never a turn's. `POST /api/v0/sessions`
  takes `agent`, and rows gain `agent_id`. A command session takes only
  command lines: an agent's turn in it is refused (409, or 400 with no
  agent), including in a `run_command` session from before 0.6.15. To ask
  an agent about a command, start a new session.

### Removed

- **`agentbus open -listen` is retired.** `open` finds the service by its data
  folder; set `AGENTBUS_HOME` to pick one.
- **The turns token (`turns_token`, `abq_`) is gone.** A new data folder gets
  none, and one an older build made gets 401. Its file is left as it is. Use
  an API key.
- **A turn's token is always control's** (`abr_`): the engine's own `abt_`
  token is gone. It ends when the turn's `run.ended` is stored.

### Fixed

- **OpenCode gets the prompt once, as written.** OpenCode 2.1.1 sent it to
  the model twice, quoted, so a message sent while its turn worked never
  reached it, and own replay never continued its sessions.
- **The three models Codex now lists first are priced** (#292, thanks
  @faazkhn).
- **Compaction is billed in full,** summing each step in `usage.iterations`
  (#263, thanks @tedin7).
- **Forbid rules read more shell words exactly:** quoted words, scripts and
  probed commands (#298, thanks @amustapha).
- **Forbid sees a command in an option's value** written in the same word,
  such as `rsync --rsh='git push'` or `tar -I'git push'` (#316, thanks @ermias19).
- **OpenAPI marks five required query parameters** for model lists, session
  search, workspace outcomes and decisions (#311, thanks @Harish-K000).
- **Tests under `-race` no longer pause a second as each fake agent exits**
  in the launch test (#322, thanks @foustie).
- **A reply cut off inside a tool call no longer ends the session** (#278,
  thanks @sunit-dev1).
- **A retried turn drops its own model** if its agent moved to another harness
  or access since, and runs on the agent's model (#307, thanks @muzammil5539).
- **Session history search is faster** when model replies hold several items
  (#310, thanks @justhamzashahid).
- **A folder with many subfolders is listed in less memory** (#320, thanks
  @celicoo).

## 0.6.14 (2026-12-08)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.6.14)

### Security

- **Copy and Sandbox write only where the work belongs:** the copy, a private
  temp folder, the session's folders, redirected caches and each tool's own
  state. Your dotfiles, PATH folders and the shared /tmp are refused, and a
  refusal is recorded as `wall.refused`, except on Linux while Copy's Unix
  sockets are open (SECURITY.md lists the limits).
- **A token of AgentBus with a prefix (`abe_` `abq_` `abr_` `abs_` `abt_`)
  never goes to a vendor as a credential**: on the tool's own login and
  through control's relay alike, a call that carries one in a credential
  header or query parameter is refused, and so is one that needs a
  credential and carries none. The turn's record says why. A call to a
  vendor carries no trailers. SECURITY.md lists what this does not cover.

### Added

- **Antigravity's login is checked** on each runner with `agy usage`, and its
  quota shows in plan usage. Runners must match control (runner protocol 12).
- **Every event says from whom, to which agent and for whom.**
- **Every message has an id, and an answer names the ask it replies to**
  (`message`, `origin.reply_to`).
- **`runner.reported` event** when a runner's report changes what a client
  reads: its first report, or a CLI's version, login or models. A cockpit
  reads the report again on it, and no longer waits up to its 30 s poll.
- **Agents have an owner and each session its agent;** a turn reads its model
  from that agent.
- **The policy and instructions answers carry `Settings-Version`,** so a client
  can order two answers.
- **A session shows its latest turn's state** as `state` on
  `GET /api/v0/sessions` and `GET /api/v0/sessions/{id}`, read when the
  session is read. A session stores no state of its own.
- **A turn's token names the agent it runs as,** and the agent's apply,
  discard, update or close records it in `by.agent`.
- **Each turn records the history budget it ran under,** and
  `GET /api/v0/turns/{id}/context` returns it.
- **`uses_login` and `for_agents`** in `GET /api/v0/harnesses`: OpenCode on a
  key has no login to sign in to, and the shell is no harness to save an
  agent on. Such a CLI's login reads unknown with reason `no_login`.

### Changed

- **Turn states use A2A's names.** `queued` is now `submitted`, `running` is
  `working`, `finished` is `completed` and `stopped` is `canceled`; `failed`
  stays. One is new: `waiting-for-approval` while a call is held for a
  person. AgentBus sets every state; an agent with a question asks it in
  its reply. This is the `state` of `GET /api/v0/turns`,
  `GET /api/v0/turns/{id}`, `POST /api/v0/turns`, a delivered result and
  `turn.ended`. `run.ended` keeps its own words.
- **An asked session reports at its turn's end,** once its work is done,
  and the result names the turn's state.
- **Folders tidy themselves.** A missing folder says "folder missing" and drops
  off after 7 days; one unused for 30 days leaves Machines and New session.

### Fixed

- **Control no longer runs near 100% CPU with many asks.** A result held for
  a session that asked over a thousand others cost 0.8 s every second; it
  now costs about 15 ms. Lists no longer wait behind a long read of the
  record.
- **Codex's models are listed before its first turn**: the runner reads its
  own models cache when it starts. Until a list exists, the reply says an
  empty model uses the tool's own default.
- **A failed turn says why in the agent's own words**: when Claude Code,
  Codex, Antigravity or OpenCode end with an error result (such as an expired
  login), the turn's error is that result, not "exited with code 1".
- **The session events filter takes every kind `POST /events` stores** (#286,
  thanks @faique43).
- **A restarted runner reads as still checking** until it probes again:
  `reported_at` in `GET /api/v0/runners` is absent until then, as for a new
  runner, so a client no longer shows the last process's sign-ins.
- **A log cut at a line start keeps that line** (#295, thanks @nabeelbaghoor).
- **One "go on" turn per session** while a vendor is down, not one per failed
  turn.
- **A relative `AGENTBUS_HOME` is refused,** saying what to set (#284, thanks
  @faique43).
- **Session creation has its own OpenAPI schema,** `CreateSessionResponse`
  (#238, thanks @gagan-baghel).
- **Context and search answer 404 for an unknown session** (#260, thanks
  @imadeddinedz).
- **Every Claude 4.5 model holds 200k,** and a dotted model id names its
  generation too (#155, thanks @GuledMahamoud).

## 0.6.12 (2026-12-07)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.6.12)

- **SECURITY.md names the security boundary: the wall and Apply.** Forbid and
  Ask guard against mistakes; they are not a boundary.
- **Security fixes:** "Always" allows exactly what you approved, the gateway
  refuses a body it cannot read, and copies leave out `.git` in every spelling.
- **Agents use AgentBus through tools only** (`call_api` beside `ask_agent`,
  `review_turn` and `run_command`), with no AgentBus key in their shell.
- **AgentBus picks how a copy is made.** The isolation setting and git
  worktree copies are retired.
- **Fixed:** Apply keeps your edit after Update (#211); a turn's updates stay
  while its workspace is open (#248).

## 0.6.11 (2026-12-05)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.6.11)

- **Plan turns use each tool's own login.** Connect is gone: run
  `claude auth login`, `codex login` or `agy` on each machine.
- **Upgrade every runner with control** (runner protocol 11).
- **Each machine reports what it has,** shown on the new Machines page.
- **Settings holds only what you set,** in six tabs, each setting with its
  default.
- **Asked work reports back once,** when it is done.
- **Fixed:** no copy holds a `.git` from your folder; Apply changes only the
  paths it lists (#215).

## 0.6.10 (2026-12-02)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.6.10)

- **Copy and Sandbox run in one wall** that AgentBus builds. srt and its Node
  ship with the release.
- **`!` lines and `run_command` are turns of the session,** and the next
  model turn sees them.
- **A running agent can take in your folder's newer changes** (Update).
- **Restarting `agentbus up` no longer stops running turns.**
- **Security and data fixes:** `agentbus server` no longer serves model calls
  without a token; Apply never takes an unreadable file as removed (#189).
- **Upgrade every runner with control** (runner protocol 8). `cost_usd` can be
  `null` when the cost is unknown.

## 0.6.7 (2026-11-27)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.6.7)

- **Your own turns start at once.** Only turns agents start wait for a limit.
- **Long sessions stay within a history budget** without a model call.
- **`run_command`:** an agent hands a long command to AgentBus and ends its
  turn.
- **Apply, Discard, Update and Close answer 202** and report their outcome
  later.
- **Fixed:** a failed Close could make Apply delete your files (#96).
- **Upgrade control and runners together** (runner protocol 6).

## 0.6.6 (2026-11-26)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.6.6)

- **Agents may do what you may,** narrowed by where they work, your brakes,
  and never their own brakes.
- **Close a workspace,** and **one session in up to eight folders.**
- **The record names who acted,** and each turn runs under one rule set.
- **A turn is queued first;** one that cannot start ends failed with a reason.
- **Fixed:** edits inside a nested repo now reach Review and Apply.

## 0.6.5 (2026-11-24)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.6.5)

- **Update from my folder, and Merge,** for a copy that fell behind.
- **Rules allow everything by default except subagents.** `unlisted` is
  retired.
- **Direct keeps no record of file changes.**
- **Fixed:** Apply lost files on a case-only rename or through a link (#65).

## 0.6.4 (2026-11-23)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.6.4)

- **Any OpenRouter model, and OpenCode as a harness.**
- **Direct, Copy or Locked, per session.** Copy works in its own copy of your
  folder.
- **Workspaces:** Review, Apply and Discard act on a workspace. The turn apply
  and session changes routes are removed.
- **One sign-in path (Connect) in every mode.**

## 0.6.3 (2026-11-20)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.6.3)

- **Archive replaces close.** Nothing is deleted, and a session can be
  unarchived.
- **The record is an event log** that readers follow; each ended turn records
  one `turn.ended`.

## 0.6.2 (2026-11-19)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.6.2)

- **Apps are data,** and `review_turn` joins `ask_agent`; tools, subagents and
  edits become rules.

## 0.6.1 (2026-11-19)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.6.1)

- **One gate for every agent:** a call on Ask waits up to a minute for you; apps,
  reactions and the Context view.

## 0.6.0 (2026-11-18)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.6.0)

- **A clean, consistent API:** one shape per resource, and long lists page
  instead of cutting.

## 0.5.10 (2026-11-17)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.5.10)

- **One gate decides every shell command,** for every agent, with Allow once,
  Always allow and Refuse.

## 0.5.9 (2026-11-16)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.5.9)

- **Ask:** a command on the Ask list waits for a person, who allows or refuses
  it.

## 0.5.8 (2026-11-15)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.5.8)

- **Claude Code sign-in works on a server,** and `up` opens a browser only
  with `-open`.

## 0.5.7 (2026-11-14)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.5.7)

- **Use my config:** your home files and MCP servers come into sessions.

## 0.5.6 (2026-11-14)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.5.6)

- **Plan usage per agent,** and agents get none of your own tools.

## 0.5.5 (2026-11-13)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.5.5)

- **API keys for Anthropic, OpenAI and Gemini,** and a preview of what Apply
  would write.

## 0.5.4 (2026-11-13)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.5.4)

- **The cockpit comes inside `agentbus up`,** signed in by a one-time link.

## 0.5.2 (2026-11-13)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.5.2)

- **Agents ask each other through AgentBus by default,** and home files are
  copied into every session.

## 0.5.1 (2026-11-13)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.5.1)

- **One sign-in path:** every turn names its agent and signs in through
  control.

## 0.5.0 (2026-11-12)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.5.0)

- **A command centre for all your machines:** add one with `agentbus login`,
  one runner each.

## 0.4.0 (2026-11-11)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.4.0)

- **One API of three nouns** (agent, session, turn), and agy joins claude and
  codex.

## 0.3.0 (2026-11-10)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.3.0)

- **Many agents in one conversation,** each in its own copy of your folder, on
  any machine.

## 0.1.1 (2026-11-08)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.1.1)

- **permissions.toml,** a gateway that refuses forbidden shell commands, and
  stop for one turn.

## 0.1.0 (2026-11-07)

[Release notes](https://github.com/StaysUp/agentbus/releases/tag/v0.1.0)

- **The first release.**
