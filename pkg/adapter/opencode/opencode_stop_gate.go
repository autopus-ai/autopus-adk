package opencode

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/insajin/autopus-adk/pkg/langgate"
)

// openCodeGate is what the V2 plugin adds beyond tool hooks: the `auto
// verify` checks run when a session's execution ends (the Claude Code Stop
// hooks), and the rule-version notice at each prompt. The zero value adds
// nothing, so a plugin rendered without it keeps its earlier behavior.
type openCodeGate struct {
	Checks  []string      // "stop", "language"
	Budget  time.Duration // passed to `auto verify stop --budget` when set
	Timeout time.Duration // kill timer for one check
	Notice  bool
}

// gateFor reads the same switches that decide the Claude Code Stop hooks.
func gateFor(cfg *config.HarnessConfig) openCodeGate {
	gate := openCodeGate{Notice: true, Timeout: 10 * time.Minute}
	if cfg == nil {
		return gate
	}
	if cfg.Hooks.IsVerifyStopEnabled() {
		gate.Checks = append(gate.Checks, "stop")
	}
	if cfg.Hooks.IsLanguageStopEnabled() && langgate.Supported(cfg.Language.AIResponses) {
		gate.Checks = append(gate.Checks, "language")
	}
	if budget, err := cfg.Hooks.VerifyStopBudgetDuration(); err == nil && cfg.Hooks.VerifyStopBudget != "" {
		gate.Budget = budget
		gate.Timeout = max(gate.Timeout, config.VerifyStopHookTimeout(budget))
	}
	return gate
}

// runtime renders the gate's JavaScript with its constants.
func (g openCodeGate) runtime() string {
	checks := g.Checks
	if checks == nil {
		checks = []string{}
	}
	encoded, _ := json.Marshal(checks)
	budget := "null"
	if g.Budget > 0 {
		budget = strconv.Quote(g.Budget.String())
	}
	timeout := g.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Minute
	}
	return strings.NewReplacer("__STOP_CHECKS__", string(encoded), "__STOP_BUDGET__", budget,
		"__STOP_TIMEOUT_MS__", fmt.Sprint(timeout.Milliseconds()), "__RULE_NOTICE__", strconv.FormatBool(g.Notice)).
		Replace(openCodeGateRuntime)
}

// openCodeGateRuntime is the Stop gate and the rule notice for OpenCode V2,
// checked against the installed 2.0.10 host (event names and payloads from
// @opencode/schema 2.0.10, behavior from a live server with a loopback
// model): the event stream a plugin subscribes to carries
// session.execution.started, session.text.ended {sessionID, text} and
// session.execution.succeeded/failed/interrupted; ctx.session.prompt after
// a succeeded execution starts a new one with that text as the user turn;
// the session "prompt" hook fires for every user turn, and a system part
// pushed in the "context" hook reaches the provider request.
//
// Only an execution that succeeded is judged, as Antigravity's gate judges
// only a stop the model chose. A session with parentID is a sub-agent's,
// left to its parent. The gate's own follow-up is judged with
// stop_hook_active set, so a misjudged reply costs one retry, never a loop.
const openCodeGateRuntime = `// STOP_CHECKS are the auto verify checks run when an execution succeeds;
// RULE_NOTICE runs auto rules notice at each user turn.
const STOP_CHECKS = __STOP_CHECKS__
const STOP_BUDGET = __STOP_BUDGET__
const STOP_TIMEOUT_MS = __STOP_TIMEOUT_MS__
const RULE_NOTICE = __RULE_NOTICE__
const GATE_SESSION_LIMIT = 1024
const GATE_OUTPUT_LIMIT = 1 << 20

function createGate(ctx, isDisposed) {
  const replies = new Map()
  const answering = new Set()
  const busy = new Set()
  const pending = new Set()
  const notices = new Map()
  const children = new Set()
  let stream

  // killTree stops a check and what it started: the check leads its own
  // process group (POSIX), which gets SIGTERM and, two seconds later, SIGKILL.
  function killTree(child) {
    const send = (signal) => {
      try {
        if (process.platform !== "win32" && child.pid) process.kill(-child.pid, signal)
        else child.kill(signal)
      } catch {}
    }
    send("SIGTERM")
    setTimeout(() => send("SIGKILL"), 2000).unref?.()
  }

  function runAuto(args, payload, cwd, timeoutMs) {
    return new Promise((resolve) => {
      let out = ""
      let child
      try {
        child = spawn("auto", args, { cwd, env: process.env, detached: process.platform !== "win32", stdio: ["pipe", "pipe", "ignore"] })
      } catch {
        resolve({})
        return
      }
      children.add(child)
      const timer = setTimeout(() => killTree(child), timeoutMs)
      child.stdout.on("data", (chunk) => {
        out += chunk
        if (out.length > GATE_OUTPUT_LIMIT) killTree(child)
      })
      const done = (value) => {
        clearTimeout(timer)
        children.delete(child)
        resolve(value)
      }
      child.on("error", () => done({}))
      child.on("close", () => {
        try { done(JSON.parse(out.trim() || "{}") || {}) } catch { done({}) }
      })
      child.stdin.on("error", () => {})
      child.stdin.end(payload)
    })
  }

  async function sessionDir(sessionID) {
    const session = await bounded(ctx.session.get({ sessionID }), 5000)
    const directory = session?.location?.directory
    if (session?.id !== sessionID || typeof directory !== "string" || !path.isAbsolute(directory) || directory.includes("\0")) return undefined
    return { directory, child: typeof session.parentID === "string" && session.parentID !== "" }
  }

  function remember(map, key, value) {
    if (!map.has(key) && map.size >= GATE_SESSION_LIMIT) map.delete(map.keys().next().value)
    map.set(key, value)
  }

  async function judge(sessionID) {
    if (isDisposed()) return
    if (busy.has(sessionID)) {
      // The follow-up can finish before this judgment returns; judge it next.
      pending.add(sessionID)
      return
    }
    if (process.env.AUTOPUS_VERIFY_STOP === "off" && process.env.AUTOPUS_LANGUAGE_STOP === "off") return
    busy.add(sessionID)
    try {
      const texts = replies.get(sessionID) ?? []
      replies.delete(sessionID)
      const active = answering.delete(sessionID)
      const session = await sessionDir(sessionID)
      if (!session || session.child) return
      const payload = JSON.stringify({
        session_id: sessionID,
        cwd: session.directory,
        stop_hook_active: active,
        last_assistant_message: texts.length > 0 ? texts[texts.length - 1] : "",
        turn_replies: texts,
      })
      const reasons = []
      for (const check of STOP_CHECKS) {
        const args = ["verify", check, ...(check === "stop" && STOP_BUDGET ? ["--budget", STOP_BUDGET] : [])]
        const result = await runAuto(args, payload, session.directory, STOP_TIMEOUT_MS)
        if (result?.decision === "block" && typeof result.reason === "string" && result.reason) reasons.push(result.reason)
      }
      if (reasons.length === 0 || isDisposed()) return
      answering.add(sessionID)
      try {
        await ctx.session.prompt({ sessionID, text: reasons.join("\n\n") })
      } catch {
        answering.delete(sessionID)
      }
    } catch {
    } finally {
      busy.delete(sessionID)
      if (pending.delete(sessionID)) void judge(sessionID)
    }
  }

  function onEvent(event) {
    const sessionID = event?.data?.sessionID
    if (typeof sessionID !== "string" || !sessionID) return
    switch (event.type) {
      case "session.execution.started":
        remember(replies, sessionID, [])
        break
      case "session.text.ended": {
        const text = event.data.text
        const list = replies.get(sessionID)
        if (list && typeof text === "string" && text.trim() !== "" && list.length < 256) list.push(text)
        break
      }
      case "session.execution.succeeded":
        void judge(sessionID)
        break
      case "session.execution.failed":
      case "session.execution.interrupted":
        replies.delete(sessionID)
        answering.delete(sessionID)
        break
    }
  }

  function subscribe() {
    if (STOP_CHECKS.length === 0 || typeof ctx.event?.subscribe !== "function") return
    stream = ctx.event.subscribe()
    ;(async () => {
      try {
        for await (const event of stream) {
          if (isDisposed()) break
          try { onEvent(event) } catch {}
        }
      } catch {}
    })()
  }

  async function notice(event) {
    try {
      if (!RULE_NOTICE || process.env.AUTOPUS_RULE_NOTICE === "off") return
      const sessionID = event?.sessionID
      if (typeof sessionID !== "string" || !sessionID || isDisposed()) return
      const session = await sessionDir(sessionID)
      if (!session) return
      const result = await runAuto(["rules", "notice", "--platform", "opencode"],
        JSON.stringify({ session_id: sessionID, cwd: session.directory }), session.directory, 10000)
      const text = result?.additionalContext
      if (typeof text !== "string" || text === "") return
      const list = notices.get(sessionID) ?? []
      list.push(text)
      remember(notices, sessionID, list)
    } catch {}
  }

  function injectNotice(event) {
    try {
      const list = notices.get(event?.sessionID)
      if (list && Array.isArray(event?.system)) event.system.push({ type: "text", text: list.join("\n\n") })
    } catch {}
  }

  async function stop() {
    for (const child of children) killTree(child)
    children.clear()
    try { await stream?.return?.() } catch {}
  }

  return { subscribe, notice, injectNotice, stop }
}`
