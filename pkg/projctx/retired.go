package projctx

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"time"

	"github.com/insajin/autopus-adk/pkg/fieldmetrics"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// retiredRel is the ledger of facts retired by moving up: their trap was
// eliminated or enforced, so their staleness check stopped holding. A fact
// a person rejected or removed is not in it. It lives in the git directory
// with the proposals: the count is shown by `auto context`, not kept in
// the repository's history.
const retiredRel = "autopus/context/retired.json"

// Retired is one fact retired by moving up.
type Retired struct {
	ID        string    `json:"id"`
	Claim     string    `json:"claim"`
	Rung      Rung      `json:"rung"`
	RetiredAt time.Time `json:"retired_at"`
	// Proof is the check result that showed the trap gone.
	Proof string `json:"proof"`
}

type retiredLedger struct {
	Retired []Retired `json:"retired"`
}

// RetiredFacts reads the ledger; a missing ledger is empty.
func (s Store) RetiredFacts() ([]Retired, error) {
	data, err := harnessfb.ReadFile(s.Git, retiredRel)
	if err != nil {
		return []Retired{}, nil //nolint:nilerr // no ledger yet
	}
	var l retiredLedger
	if err := json.Unmarshal(data, &l); err != nil {
		return nil, fmt.Errorf("은퇴 기록을 읽을 수 없습니다: %w", err)
	}
	if l.Retired == nil {
		l.Retired = []Retired{}
	}
	return l.Retired, nil
}

// Retire takes an admitted repository fact out because its trap is gone:
// its check must now fail, which proves the gap closed (the local
// verification runs the linter, the environment is provisioned). The fact
// leaves FactsDir and the index and enters the retired ledger with the rung
// it left by. A fact without a check, or whose check still holds, is
// refused: remove it with Reject instead, which does not count.
func (s Store) Retire(ctx context.Context, id string, opt CheckParams) (DecideResult, error) {
	f, where, err := s.Find(id)
	if err != nil {
		return DecideResult{}, err
	}
	if where != "repo" {
		return DecideResult{Fact: f}, fmt.Errorf("%s는 %s에 있어 은퇴시킬 수 없습니다: 승인된 repo 사실만 은퇴합니다", id, where)
	}
	if f.Rung == RungInform {
		return DecideResult{Fact: f}, fmt.Errorf("%s는 알린다 칸 사실이라 칸이 올라갈 수 없습니다; 지우려면 reject를 쓰세요", id)
	}
	if f.Check == "" {
		return DecideResult{Fact: f}, fmt.Errorf("%s에는 검사가 없어 함정이 사라졌는지 증명할 수 없습니다; 지우려면 reject를 쓰세요", id)
	}
	if opt.Progress == nil {
		opt.Progress = io.Discard
	}
	c := &checker{root: s.Root, env: opt.Env, allowCmd: opt.AllowCmd, progress: opt.Progress}
	v, detail := c.run(ctx, f)
	switch v {
	case Holds:
		return DecideResult{Fact: f}, fmt.Errorf("%s의 검사가 아직 통과합니다 (%s): 함정이 남아 있어 은퇴시키지 않습니다", id, detail)
	case Unknown:
		return DecideResult{Fact: f}, fmt.Errorf("%s의 검사가 함정이 사라졌음을 증명하지 못했습니다 (%s); 은퇴시키지 않습니다", id, detail)
	}
	return s.retire(f, detail, opt.Now)
}

// retire writes the ledger entry, then removes the fact.
func (s Store) retire(f Fact, proof string, now time.Time) (DecideResult, error) {
	if err := s.indexWritable(); err != nil {
		return DecideResult{Fact: f}, err
	}
	ledger, err := s.RetiredFacts()
	if err != nil {
		return DecideResult{Fact: f}, err
	}
	ledger = append(ledger, Retired{ID: f.ID, Claim: f.Claim, Rung: f.Labelled().Rung, RetiredAt: now.UTC(), Proof: proof})
	data, err := json.MarshalIndent(retiredLedger{Retired: ledger}, "", "  ")
	if err != nil {
		return DecideResult{Fact: f}, err
	}
	if err := harnessfb.WriteFile(s.Git, retiredRel, append(data, '\n')); err != nil {
		return DecideResult{Fact: f}, err
	}
	d := DecideResult{Fact: f, Where: path.Join(FactsDir, f.ID+".md")}
	if err := harnessfb.RemoveFile(s.Root, d.Where); err != nil {
		return d, err
	}
	if err := s.WriteIndex(); err != nil {
		return d, err
	}
	_ = fieldmetrics.Record(s.Git, fieldmetrics.Event{At: now, Kind: fieldmetrics.ContextRetired, Subject: f.ID, Detail: string(f.Labelled().Rung)})
	return d.warn(s.SyncRules()), nil
}
