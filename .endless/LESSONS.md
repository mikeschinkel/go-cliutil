# Lessons Learned

A capture log of corrections, newest last. Entries are appended by
`endless lesson write`, which commits this file on the main checkout as it
writes — so recording a lesson never waits on a task landing, and never
dirties a worktree.

## Format

```
### [YYYY-MM-DD] One-line summary
<the lesson — what went wrong, why, and the rule that replaces it>
- **Project**: <project>
```

---

## Entries

### [2026-10-17] Write each task for a reader who knows only its own project: no user names, no driving app, no other projects' task IDs
While filing follow-up tasks across repos for E-2289, I wrote contexts such as 'This repo is a dependency of Endless. Mike's goal (during go-cliutil E-2289) is...'. A reader of the dependency repo doesn't know what Endless is, who Mike is, or what E-2289 means. Mike pointed out that a dependency's tasks must not be driven by, or explained in terms of, the app that wanted them. Rule: describe an upstream dependency well enough to stand alone (e.g. 'go-cliutil is changing RegisterCommand to return nothing'), express cross-project relations only as structured links (blocked-by, relates-to), and never name the user or the session that drove the work.
- **Project**: go-cliutil

### [2026-10-17] Record corrections with endless lesson write, never in Claude Code memory files
I saved two corrections as Claude Code memory files in Claude Code's per-project memory directory, following the global CLAUDE.md. Mike wants no memory writes: memory makes Endless behave better for him than for a product user on first install, and it hides the pain he needs to feel to fix the product. Corrections go to endless lesson write; facts about work go into Endless tasks or decisions.
- **Project**: go-cliutil

### [2026-10-27] Explain what findings mean before listing details
During E-2374 (go-cliutil), I reported main's working tree drifting from the wip snapshot and staged .endless gitlinks as raw facts: diffs, file modes, index entries. My options were phrased in terms Mike hadn't seen. He said it 'gave me a lot of minute details but did not explain to me what it actually all meant, and your options all presented details I do not understand.' When surfacing a finding, first say in plain words what it means for him and whether anything is at risk, then give options in those same plain terms; keep low-level evidence out unless he asks for it.
- **Project**: go-cliutil

### [2026-10-27] Fetch remote tags before claiming a version is unreleased
During E-2374 (go-cliutil), I said go-cliutil's latest tag was v0.2.1 and that v0.3.0 did not exist, from `git tag` in a local clone that hadn't fetched tags. v0.3.0 had been released on GitHub on 2025-12-05. That wrong fact shaped the release analysis and the 'ready to tag v0.3.0' handoff; Mike caught it from the GitHub releases page. Before stating which versions exist or proposing a next version, read the remote's tags (`git ls-remote --tags origin`, or fetch tags first).
- **Project**: go-cliutil

### [2026-10-29] Search accepted decisions across all projects before raising a conflict as open
While planning go-doterr's E-2383, Mike said his Q1-Q3 answers apply to all of go-pkgs. I raised as an open conflict that dropping replace directives contradicts go-pkgs/CLAUDE.md, and asked him to settle it. He had already settled it in at least three sessions, and it was recorded as accepted decision ED-1639 in the gomion project. I also proposed putting the rules in go-pkgs/CLAUDE.md as if it were my idea, when that was what he had asked for. Rule: before presenting a conflict or open question, run endless decision list --all and search for it; a decision filed in a sibling project (gomion for Go module policy) still governs. When the user asks whether to add something somewhere, the answer is to do it, not to recommend it back.
- **Project**: go-cliutil

### [2026-10-29] Read the user's request as written, and don't cite a plan as a rule binding the user
Planning go-doterr's E-2383, Mike asked 'Can we not duplicate the effort and have E-2383 also update release.yml?', meaning duplicated effort was acceptable. I read it as him wanting to avoid duplication, argued against the edit, and cited E-2465's plan item forbidding hand-edits to generated workflows as if it bound him. A plan is guidance for the agent working it, not a rule for the user; the user can change it at any time. When a request's phrasing is ambiguous, take the reading that does what was asked, or ask, rather than attributing a goal the user didn't state.
- **Project**: go-cliutil

### [2026-10-31] Link a Go package's tasks with blockers so their changes ship in one tagged release
When filing or reviewing tasks for a Go package project, add blockers whenever leaving them out would make the user publish and tag the package more than once in a short span. Several versions in quick succession tell users the project is disorganized, so changes meant for one version should wait on each other and ship together. Changes that never reach a tagged module, such as edits confined to an unversioned examples/ or test/ module, need no such grouping.
- **Project**: go-cliutil

### [2026-10-31] Propose a task and wait for approval before filing it
File a task only when the user asked for that task or approved it. When something seems worth a task, describe the proposed task and ask; the user may want a different fix (for an init/register help gap they wanted the duplicate command dropped, not documented).
- **Project**: go-cliutil

### [2026-10-31] Report only actionable items and questions the user must answer
In replies, give only what the user must act on and the questions only they can answer. Leave out background, explanations of what was found or done, and offers of further summaries; the user will ask when something is unclear. Said while preparing the go-pkgs dependencies for release, after long replies made the process far slower than doing it by hand.
- **Project**: go-cliutil

### [2026-10-31] Report a blocker instead of working around it
While doing E-2469 (adopt gomion's generated workflows in go-cliutil), gomion's main checkout would not build: gommod imports go-tealeaves/teautils/teacolor, but the go-tealeaves checkout has teacolor as its own module and teautils v0.1.0 requires an unpublished teacolor v0.0.0. I started building gomion through a scratch go.work with an extra replace. Mike stopped me: a blockage is a blocker, and his #1 focus right now is cleaning up all the blockers, so do not work around one. When a task's prerequisite is broken, stop, report what is broken and why, and let him decide, rather than inventing a local workaround that hides the blocker.
- **Project**: go-cliutil

### [2026-10-31] Add missing task relations without asking; do not pose a question the facts already answer
In go-cliutil E-2469 I reported missing blocked-by links across twelve tasks and asked Mike whether to add them, and I presented moving E-2511 ahead of E-2510 as a decision even though I had already found that go-testutil's go.mod requires only published versions, which answers it. Mike: a missing blocked-by link is trivial and reversible, so add it and report that you did; asking first on matters that small wastes his attention. And when the facts you gathered settle a question, state the conclusion and act on it rather than handing the question back to him.
- **Project**: go-cliutil

### [2026-11-01] Release handoff: notify Mike, propose version and description; never release
While reviewing go-cliutil E-2430 and the release-prep tasks (E-2510 and siblings), Mike said a session must not do a release itself. When work is ready to tag, notify him that it is ready and give him the proposed version plus a release description he can paste, written in active voice with backticks around code identifiers. Mike tags through the Release workflow.
- **Project**: go-cliutil

### [2026-11-01] Go 1.27 is settled everywhere; do not raise it again
During go-cliutil E-2469 I mentioned that gomion's local go.work still said go 1.25.7 and asked about raising it. Mike: everything bumps to Go 1.27, go.work files included, and he does not want to be asked about that again. Treat the go-pkgs baseline's Go 1.27 rule as applying to every Go file that carries a go line, raise it as part of whatever task touches it, and just report that you did.
- **Project**: go-cliutil

### [2026-11-01] Check how a workflow consumes text before proposing it as input
In E-2430 (go-cliutil, 2026-11-01) I proposed a release description with backticks around code identifiers, as the plan item asked, for Mike to paste into the Release workflow's description input. release.yml interpolates that input into a double-quoted bash echo, so bash ran every backticked identifier as a command; one was test/infinite-fuzz.sh, which hung the runner until Mike cancelled it. I had read and edited release.yml that session, so the facts were in front of me. Mike called it 'REALLY SLOPPY'. The lesson: before handing over text that a script will interpolate (a workflow_dispatch input, a shell heredoc, a Makefile variable), read the consuming line and ask what shell metacharacters it will see: backticks, $(, double quotes. Either make the text safe for that consumer, or say up front that the consumer must be fixed first (pass the input through an env var and echo "$VAR"). A plan item that asks for backticks does not override checking the consumer; it means both must be reconciled.
- **Project**: go-cliutil

### [2026-11-01] Check a module has _test.go files before giving it a gotest verify check
In go-cliutil the root module has no _test.go files; its tests live in test/. A gotest check on such a module reports 0 tests and the verify runner counts that as a failure, and 'go test -coverprofile' on it prints a coverage line rather than 'ok' or '[no test files]', so a shell check grepping for 'ok' fails too. Run 'ls *_test.go' and the exact command once before writing the check, and point the fail-fast gotest check at the module that actually holds the tests.
- **Project**: go-cliutil

### [2026-11-01] Record agreed vocabulary as decisions when planning
While planning E-2522 (renaming the project states to noted, initialized and ignored), I put the agreed terms only into the plan. Mike asked whether the plan or I should define them as decisions, since Endless has no glossary yet. When Mike and I settle user-facing vocabulary during planning, file it with endless decision add --decides <task>, so the definitions outlive the task's plan.
- **Project**: go-cliutil

### [2026-11-02] File a decision only for vocabulary, not for what one task does
While planning E-2522, Mike asked me to record the agreed project-state terms as decisions. I filed ED-1648 (projects are noted, initialized or ignored), which Mike accepted, plus ED-1649 (deinit replaces project unregister and register). Mike said ED-1649 does not rise to the level of an architecture decision because it only documents what the task will do. When recording terms from a plan, file the definitions as a decision and leave the task's command changes in its plan.
- **Project**: go-cliutil

### [2026-11-02] Keep the user's general ask when filing and planning a task
While planning E-2486 I treated it as correcting tasks.status only. Mike had asked for a general-purpose capability to change the state of anything the ledger tracks; he said state, and the task I wrote in another session narrowed that to a task's status. The narrowed task text is not Mike's words: when filing a task from what he asked, keep the scope he stated, and when planning, check a task's wording against what he said rather than taking my own earlier text as the requirement.
- **Project**: go-cliutil

### [2026-11-05] Don't offer options that break Endless's invariants
While discussing a controller for work that spans projects (E-2504), I offered two readings: one task that changes several repos itself, and one task that controls a child task per repo. Mike said the first would violate the invariants of Endless's architecture. Before offering an option for Endless's own design, check it against those invariants, such as each task belonging to one project and changing only that project's repo, and leave out options that break them.
- **Project**: go-cliutil

### [2026-11-06] Commands handed to Mike to copy and paste must wrap at 70 columns with backslash continuations
While handing Mike the gh workflow run command to release go-cliutil v0.5.1 (E-2550), I gave it as one long line with a long single-quoted description. Mike said it breaks when copied and pasted, and asked for lines of at most 70 characters joined with backslash continuations. A long quoted argument cannot be continued inside the quotes, so split it into adjacent quoted pieces, each line ending in a backslash outside the quotes, which the shell concatenates.
- **Project**: go-cliutil

### [2026-11-16] Read the spawning session's transcript and linked decisions before opening a brainstorm
In go-cliutil E-2544 (filed by gomion session ES-1409 during E-2534), I opened the brainstorm with questions built from the task's plan alone, and several had already been answered by Mike in ES-1409 or by accepted decision ED-1647 (one positional per command, scalar or variadic). Mike said this meant rehashing what was already discussed and decided. Before opening a brainstorm that another session filed, read that session's history (endless session history <ES-id> --no-limit, or its JSONL for Mike's full words) and every decision linked to the task, and open with what they already settle.
- **Project**: go-cliutil

### [2026-11-16] Don't cite what Mike ruled out in earlier sessions as an argument
In go-cliutil E-2544, while weighing his proposed GetRegistry/SetRegistry option, I argued against it by saying it was the pattern he had ruled out for gomion E-2540's seam test. Mike asked me to stop telling him what he ruled out in the past, because the earlier call may rest on a misunderstanding, new information may have arrived, or the scenario may differ. Argue an option on its own costs in the current scenario; don't use his past choices as the argument.
- **Project**: go-cliutil

### [2026-11-16] Show code, don't explain code, when proposing a design
In go-cliutil E-2544, I described a registry redesign (constructors registered from init, fresh command values per run, targets as struct fields) in prose. Mike said: show me code, don't explain code to me. When proposing an API or code design to Mike, show the Go code itself (types, signatures, a call site) rather than a prose description of it.
- **Project**: go-cliutil

### [2026-11-16] Name a constructor type CommandFunc, not a factory
In go-cliutil E-2544, I proposed registering a constructor type named CommandFactory with a Registry field 'factory'. Mike said not to call it a factory because the term is Java-esque, and to call it CommandFunc. In Mike's Go code, name constructor function types <Thing>Func rather than using 'factory'.
- **Project**: go-cliutil

### [2026-11-17] Record new ADRs as Endless decisions, not adrs/ files
In go-cliutil E-2648's planning I proposed writing a new ADR file in adrs/ for the HandleArgs design. Mike said new ADRs are handled in the Endless database through endless decision commands. Record architecture decisions with endless decision add, not as new markdown files in a repo's adrs/ directory.
- **Project**: go-cliutil

### [2026-11-17] Don't cite gru as a reason or consumer
In go-cliutil E-2648's planning I kept FlagsOnlyMode because the gru project uses it. Mike said gru should be hidden or forgotten. Don't treat gru (go-cli/gru) as a consumer whose needs justify a go-cliutil feature, or cite it as a use case, as with xmlui.
- **Project**: go-cliutil

### [2026-11-18] Name who runs a release workflow
While planning go-cliutil E-2648's v0.6.0 release, I wrote a plan item saying the repo's Release workflow tags the version. Mike corrected it: a workflow is not an actor, so only he or the session can run it. For this release he prefers that the session give him the gh command that checks test.yml succeeded, then the gh command that runs release.yml, with backticks around code in the release description.
- **Project**: go-cliutil

### [2026-11-19] Clear token env vars in gh commands handed to Mike
While handing Mike the gh commands for E-2648's v0.6.0 release (checking test.yml, running release.yml), he said he needs to clear the environment to run them: a token variable in his shell overrides his gh login. When giving Mike a gh command to run, prefix it with env -u GH_TOKEN -u GITHUB_TOKEN rather than env -i, which would also drop PATH and HOME.
- **Project**: go-cliutil

### [2026-11-19] Name one-method getter interfaces XGetter, not XProvider
While drafting go-cliutil's help-config option (E-2654, 2026-11-19), I named the interface an app config satisfies to hand over its help settings HelpSettingsProvider. Mike called that Java-esque and asked for HelpSettingsGetter as more Gopher style. His packages already follow this pattern: go-dt FilepathGetter { Filepath() Filepath } and go-rfc9457 ContentGetter { Content() any }. The interface is named XGetter and its method is X(), without a Get prefix, per Effective Go. Mike's remark was about this one interface; applying it to every single-method getter interface in his Go code is my inference.
- **Project**: go-cliutil

### [2026-11-19] Research and brainstorm tasks get a brief, not a planning stage
While designing a 'plan' task type for Endless with Mike (2026-11-19, in go-cliutil session E-2654), I proposed that research and brainstorm tasks first go through a planning session whose output is a brief, and that the plan handoff document have a rule to stop that session from doing the brainstorm. Mike called this 'too much process theatre'. He knows a task is research or brainstorm when he files it, and those tasks are given a brief, not planned. The plan type is only for tasks that will become do types (todo, bugfix, docs). Mike made this point about the plan-type design; whether it applies to other process proposals is my inference.
- **Project**: go-cliutil

### [2026-11-19] Say 'filed', not 'spawned', for tasks a session creates
While wrapping up the E-2541 help brainstorm, I told Mike its synthesis 'spawned' four follow-up tasks. Mike corrected me: I FILED them. In Endless, 'spawn' means starting a session on a task (endless task spawn), so saying 'spawned' for a newly added task suggests sessions are already running on it. Use 'filed' for tasks created with endless task add.
- **Project**: go-cliutil

### [2026-11-20] A brainstorm plan is advisory and says so
Mike reviewed E-2616, a brainstorm whose plan read as a prescriptive design: nine questions each closed with a recommendation and a 'Decided without asking' list. He said the needs-plan prompting had led sessions to over-specify brainstorms, and asked that the plan state that everything in it is advisory and open to reconsideration, and that the task's point is to brainstorm with him, not to start answering the questions. Why: a brainstorm exists to think the problem through together; a recommendation is one session's first lean, not a decision, and a list headed 'Decided' reads as settled when nothing is settled until Mike says so. How to apply: when writing or revising a brainstorm plan, open it with a note that the questions, options, pros and cons, recommendations and assumptions are all starting points for discussion, and head any pre-settled items as working assumptions that may be reopened rather than as decisions.
- **Project**: go-cliutil

### [2026-11-26] Do not file decisions that restate code signatures
In go-cliutil E-2544 I filed ED-1666 (HandleArgs fields), ED-1668 (typed Default* fields), ED-1669 (Options embeds GlobalOptions) and ED-1672 (cliutiltest location). Mike: they seem to just document code signatures, not architecture, and he asked what ED-1672 would guard against if it did not exist. Once the code exists, a statement naming types, fields or packages is documentation: put it in doc comments and the brainstorm outcome. File a decision only for a choice that would bind future work and that a later session could plausibly undo without it.
- **Project**: go-cliutil

### [2026-11-28] Commit a task's release.sh before its first land
In E-2673 (go-cliutil v0.7.0) I wrote and committed release.sh on the task branch after the task had landed and its post-land item (the tag) was still open. The release worked, but the commit stayed off main, task unsettled flagged it, and getting it onto main meant reopening the assumed task: revisit, underway, reconcile, unverified, user verify, land again. When a task has a post-land release item, write release.sh before the first land so it lands with the code, or ask the user up front whether it should live on main at all.
- **Project**: go-cliutil
