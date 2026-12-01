package debt

import (
	"path"
	"regexp"
	"strings"
)

// A capability is a role the code plays (scheduling work, holding requests
// for a decision, sending to a person's channel) recognised by what the
// code does, not by its names. The same role built twice under different
// names and shapes is debt the same-shape measures cannot see.

// The built-in roles.
const (
	RoleScheduler    = "scheduler"
	RoleApproval     = "approval-queue"
	RoleNotification = "notification-path"
	RoleSimilarTable = "similar-table"
)

// capHit is one piece of evidence that a file plays a role. Unit names the
// implementation it belongs to: hits with the same unit are one
// implementation (a package's several files, a table and its type).
type capHit struct {
	Role      string
	Line, End int
	Unit      string
	What      string
}

// capDecl is an `autopus:capability <role> replaces=<x>|extends=<x>|new`
// comment: the evidence after it in its file is declared.
type capDecl struct {
	Role string
	Line int
	How  string // "new", "replaces=<x>" or "extends=<x>"
}

var declRe = regexp.MustCompile(`autopus:capability\s+([A-Za-z0-9_.-]+)\s+(new|replaces=\S+|extends=\S+)`)

// decls are the capability declarations in a file's comments.
func decls(lines []string) []capDecl {
	var out []capDecl
	for i, l := range lines {
		if !strings.Contains(l, "autopus:capability") {
			continue
		}
		if m := declRe.FindStringSubmatch(l); m != nil {
			out = append(out, capDecl{Role: m[1], Line: i + 1, How: strings.TrimRight(m[2], "*/->")})
		}
	}
	return out
}

// Libraries and endpoints by role: an import path prefix (Go) or a package
// name (TypeScript/JavaScript), and URL fragments in string literals.
var (
	schedulerGo = []string{"github.com/robfig/cron", "github.com/go-co-op/gocron", "github.com/jasonlvhit/gocron",
		"github.com/reugn/go-quartz", "github.com/madflojo/tasks", "github.com/hibiken/asynq"}
	schedulerJS = []string{"node-cron", "cron", "node-schedule", "agenda", "bree", "croner", "toad-scheduler",
		"@nestjs/schedule", "bull", "bullmq"}
	notifyGo = []string{"net/smtp", "github.com/sendgrid/", "github.com/aws/aws-sdk-go/service/ses",
		"github.com/aws/aws-sdk-go-v2/service/ses", "github.com/resend/", "github.com/keighl/postmark",
		"github.com/mrz1836/postmark", "github.com/mailgun/", "gopkg.in/gomail", "gopkg.in/mail", "github.com/wneessen/go-mail",
		"github.com/jordan-wright/email", "github.com/slack-go/slack", "github.com/bwmarrin/discordgo",
		"github.com/go-telegram-bot-api/", "github.com/go-telegram/bot", "gopkg.in/telebot", "gopkg.in/tucnak/telebot",
		"firebase.google.com/go/messaging", "firebase.google.com/go/v4/messaging", "github.com/sideshow/apns2",
		"github.com/SherClockHolmes/webpush-go", "github.com/appleboy/go-fcm", "github.com/twilio/twilio-go"}
	notifyJS = []string{"nodemailer", "@sendgrid/mail", "resend", "postmark", "mailgun.js", "@aws-sdk/client-ses",
		"@aws-sdk/client-sesv2", "@slack/web-api", "@slack/webhook", "discord.js", "node-telegram-bot-api", "telegraf",
		"grammy", "firebase-admin/messaging", "web-push", "expo-server-sdk", "@parse/node-apn", "apn", "twilio"}
	notifyURLs = []string{"hooks.slack.com/", "discord.com/api/webhooks", "discordapp.com/api/webhooks", "api.telegram.org/bot",
		"fcm.googleapis.com", "exp.host/--/api/v2/push", "api.sendgrid.com", "api.postmarkapp.com", "api.resend.com",
		"api.mailgun.net", "onesignal.com/api"}
)

var (
	goImportRe = regexp.MustCompile(`^\s*(?:import\s+)?(?:[\w.]+\s+)?"([^"\s]+)"\s*$`)
	jsImportRe = regexp.MustCompile(`(?:\bfrom\s+|\brequire\(\s*|\bimport\(\s*|^\s*import\s+)['"]([^'"]+)['"]`)
	goFuncRe   = regexp.MustCompile(`^func\s+(?:\(\s*\w*\s*\*?(\w+)(?:\[[^\]]*\])?\s*\)\s*)?(\w+)`)
	// webhookPost is an outbound POST to a URL held in a webhook-named value.
	webhookPost = regexp.MustCompile(`(?i)(?:http\.NewRequest(?:WithContext)?\([^)]*(?:MethodPost|"POST")[^)]*webhook|http\.Post\(\s*[\w.]*webhook|fetch\(\s*[\w.]*webhook|axios\.post\(\s*[\w.]*webhook)`)
	repeatRe    = regexp.MustCompile(`\brepeat\s*:`)
	goStructRe  = regexp.MustCompile(`^type\s+(\w+)\s+struct\b`)
)

// outboundCalls are code that makes an HTTP request: a provider URL in a
// file without one is configuration (an allow list), not a send.
var outboundCalls = []string{"http.NewRequest", "http.Post", ".Do(", "fetch(", "axios", "got(", "ky("}

// isJS reports a TypeScript or JavaScript file.
func isJS(file string) bool {
	switch path.Ext(file) {
	case ".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs", ".mts", ".cts":
		return true
	}
	return false
}

// codeHits are the role evidence in one Go or TypeScript file's code: a
// scheduler library, a send to a person's channel. A Go send path is one
// implementation per receiver type (its methods across files are one), a
// file of plain functions one per file; a scheduler is one per package.
func codeHits(file string, lines []string, custom []customRole) []capHit {
	goFile, js := path.Ext(file) == ".go", isJS(file)
	var out []capHit
	recv := goRecvs(file, lines)
	sends := false
	for _, l := range lines {
		if containsAny(l, outboundCalls...) {
			sends = true
			break
		}
	}
	inImport := false
	sendUnit := func(i int) string {
		if r := recv.at(i); r != "" {
			return "type:" + path.Dir(file) + "." + r
		}
		if r := recv.firstType; r != "" {
			return "type:" + path.Dir(file) + "." + r
		}
		if r := recv.first; r != "" && goFile {
			return "type:" + path.Dir(file) + "." + r
		}
		return "file:" + file
	}
	for i, l := range lines {
		t := strings.TrimSpace(l)
		var imp string
		switch {
		case goFile:
			if t == "import (" {
				inImport = true
				continue
			}
			if inImport && t == ")" {
				inImport = false
				continue
			}
			if inImport || strings.HasPrefix(t, "import ") {
				if m := goImportRe.FindStringSubmatch(t); m != nil {
					imp = m[1]
				}
			}
		case js && (strings.Contains(l, "import") || strings.Contains(l, "require(") || strings.Contains(l, " from ")):
			if m := jsImportRe.FindStringSubmatch(l); m != nil {
				imp = m[1]
			}
		}
		if imp != "" {
			if (goFile && hasPrefixAny(imp, schedulerGo)) || (js && jsPkg(imp, schedulerJS) && (!strings.HasPrefix(imp, "bull") || repeatIn(lines))) {
				unit := "pkg:" + path.Dir(file)
				if js {
					unit = "file:" + file
				}
				out = append(out, capHit{Role: RoleScheduler, Line: i + 1, End: i + 1, Unit: unit, What: imp})
			}
			if (goFile && hasPrefixAny(imp, notifyGo)) || (js && jsPkg(imp, notifyJS)) {
				out = append(out, capHit{Role: RoleNotification, Line: i + 1, End: i + 1, Unit: sendUnit(i), What: imp})
			}
		}
		for _, c := range custom {
			if c.matchImport(imp) || c.matchLine(l) {
				out = append(out, capHit{Role: c.Name, Line: i + 1, End: i + 1, Unit: customUnit(file, goFile), What: c.Name})
			}
		}
		if isCommentLine(t) || !strings.Contains(l, "/") && !strings.Contains(l, "ebhook") && !strings.Contains(l, "EBHOOK") {
			continue
		}
		if !sends {
			continue
		}
		if u := urlIn(l, notifyURLs); u != "" {
			out = append(out, capHit{Role: RoleNotification, Line: i + 1, End: i + 1, Unit: sendUnit(i), What: u})
		} else if (strings.Contains(l, "ebhook") || strings.Contains(l, "EBHOOK")) && webhookPost.MatchString(l) {
			out = append(out, capHit{Role: RoleNotification, Line: i + 1, End: i + 1, Unit: sendUnit(i), What: "POST to a webhook URL"})
		}
	}
	return out
}

func customUnit(file string, goFile bool) string {
	if goFile {
		return "pkg:" + path.Dir(file)
	}
	return "file:" + file
}

func hasPrefixAny(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if s == p || strings.HasPrefix(s, strings.TrimSuffix(p, "/")+"/") || (strings.HasSuffix(p, "/") && strings.HasPrefix(s, p)) {
			return true
		}
	}
	return false
}

// jsPkg reports an import of one of the packages or a subpath of one.
func jsPkg(imp string, pkgs []string) bool {
	for _, p := range pkgs {
		if imp == p || strings.HasPrefix(imp, p+"/") {
			return true
		}
	}
	return false
}

func repeatIn(lines []string) bool {
	for _, l := range lines {
		if repeatRe.MatchString(l) {
			return true
		}
	}
	return false
}

// urlIn finds one of the endpoint fragments inside a quoted string of line.
func urlIn(line string, frags []string) string {
	for _, f := range frags {
		i := strings.Index(line, f)
		if i >= 0 && inString(line[:i]) {
			return f
		}
	}
	return ""
}

// recvs maps a Go file's lines to the receiver type of the function they
// are in.
type recvs struct {
	starts    []int
	names     []string
	first     string // the first receiver type the file declares
	firstType string // the first struct type the file declares
}

func goRecvs(file string, lines []string) recvs {
	var r recvs
	if path.Ext(file) != ".go" {
		return r
	}
	for i, l := range lines {
		if r.firstType == "" && strings.HasPrefix(l, "type ") {
			if m := goStructRe.FindStringSubmatch(l); m != nil {
				r.firstType = m[1]
			}
		}
		if !strings.HasPrefix(l, "func") {
			continue
		}
		if m := goFuncRe.FindStringSubmatch(l); m != nil {
			r.starts, r.names = append(r.starts, i), append(r.names, m[1])
			if r.first == "" {
				r.first = m[1]
			}
		}
	}
	return r
}

func (r recvs) at(i int) string {
	name := ""
	for k, s := range r.starts {
		if s > i {
			break
		}
		name = r.names[k]
	}
	return name
}
