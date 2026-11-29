package harnessfb

import "regexp"

// gitCommit is a shell command that runs git commit (not one that only
// mentions it, like grep "git commit"); commitFailed is a result that says
// it made no commit. `git commit -q` prints nothing on success, so success
// is the absence of a failure.
var (
	gitCommit    = regexp.MustCompile(`(^|&&|\|\||;|\n|\(|\$\()\s*(cd \S+ && )?([A-Za-z_][A-Za-z0-9_]*=\S*\s+)*git( -C \S+)?( -c \S+)* commit\b`)
	commitFailed = regexp.MustCompile(`(?i)nothing to commit|nothing added to commit|no changes added|^error|\berror:|fatal:|exit code [1-9]|\[ERROR\]|hook.*(fail|reject)|aborting commit`)
	// commitMade is git's summary of a commit it made: [branch abc1234] subject.
	commitMade = regexp.MustCompile(`(?m)^\[[^\]\s]+(?: \(root-commit\))? [0-9a-f]{7,}\] `)
	// chainedAfterCommit is a command that runs more after git commit.
	// (or, after a heredoc message, on a later line).
	chainedAfterCommit = regexp.MustCompile(`(?s)git( -C \S+)?( -c \S+)* commit\b.*?(&&|;|\|\||\n\s*\S)`)
)
