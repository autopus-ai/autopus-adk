package experiment

import (
	"errors"
	"math"
	"strings"

	"github.com/insajin/autopus-adk/pkg/telemetry"
)

// ModelEvidence declares the full design independently of which attempts
// actually finished, so missing observations stay visible.
type ModelEvidence struct {
	Version         int                `json:"version"`
	Baseline        ModelCell          `json:"baseline"`
	Arms            []string           `json:"arms"`
	Models          []string           `json:"models"`
	ExpectedTaskIDs []string           `json:"expected_task_ids"`
	Observations    []ModelObservation `json:"observations"`
}

type ModelCell struct {
	Arm   string `json:"arm"`
	Model string `json:"model"`
}

// Quality is the measured score from the task's common oracle on a 0–100 scale.
// Runs are ordered attempts, including all failed calls prior to the final run.
type ModelObservation struct {
	HarnessObservation
	Quality *float64 `json:"quality"`
}

type ModelMeasurements struct {
	Quality       *float64 `json:"quality"`
	ElapsedMS     *int64   `json:"elapsed_ms"`
	ActualCostUSD *float64 `json:"actual_cost_usd"`
	ActualTokens  *int64   `json:"actual_tokens"`
}

type ModelRow struct {
	ModelCell
	TaskID            string           `json:"task_id"`
	Identity          *HarnessIdentity `json:"identity,omitempty"`
	HarnessRevision   string           `json:"harness_revision,omitempty"`
	HarnessConfigHash string           `json:"harness_config_hash,omitempty"`
	Status            string           `json:"status"`
	ModelMeasurements
	KnownActualTokens  int64              `json:"known_actual_tokens"`
	KnownActualCostUSD *float64           `json:"known_actual_cost_usd"`
	PerSecond          *float64           `json:"quality_per_second"`
	PerUSD             *float64           `json:"quality_per_usd"`
	PerThousandTokens  *float64           `json:"quality_per_1000_tokens"`
	ConditionsMatch    *bool              `json:"conditions_match"`
	Comparable         bool               `json:"comparable"`
	Excluded           []string           `json:"excluded"`
	Delta              *ModelMeasurements `json:"delta_from_baseline"`
}

type ModelReport struct {
	Version  int        `json:"version"`
	Mode     string     `json:"mode"`
	Baseline ModelCell  `json:"baseline"`
	Complete bool       `json:"complete"`
	Rows     []ModelRow `json:"rows"`
}

type observationKey struct {
	ModelCell
	task string
}

// CompareModels reports recorded evidence without running providers,
// assigning prices, ranking incomplete trials or changing any policy.
func CompareModels(e ModelEvidence) (ModelReport, error) {
	report := ModelReport{Version: 1, Mode: "observational", Baseline: e.Baseline, Complete: true}
	measured, err := indexModelEvidence(e)
	if err != nil {
		return ModelReport{}, err
	}
	for _, task := range e.ExpectedTaskIDs {
		base := measured[observationKey{e.Baseline, task}]
		for _, arm := range e.Arms {
			for _, model := range e.Models {
				key := observationKey{ModelCell{arm, model}, task}
				row, ok := measured[key]
				if !ok {
					row = ModelRow{ModelCell: key.ModelCell, TaskID: task, Status: "missing", Excluded: []string{"missing_observation"}}
				}
				row.compare(base)
				report.Complete = report.Complete && row.Comparable
				report.Rows = append(report.Rows, row)
			}
		}
	}
	return report, nil
}

// A model includes its serving provider and version. Arm configuration and
// model identity must remain stable across tasks and the other dimension.
func indexModelEvidence(e ModelEvidence) (map[observationKey]ModelRow, error) {
	if e.Version != 1 || len(e.Observations) > 3000 {
		return nil, errors.New("invalid model evidence version or size")
	}
	dimensions := [3]map[string]bool{}
	size := 1
	for i, values := range [][]string{e.Arms, e.Models, e.ExpectedTaskIDs} {
		if len(values) == 0 || len(values) > 1000 {
			return nil, errors.New("invalid comparison dimension")
		}
		dimensions[i] = map[string]bool{}
		for _, v := range values {
			if !validHarnessIdentity(v) || strings.TrimSpace(v) != v || dimensions[i][v] {
				return nil, errors.New("invalid or duplicate comparison identifier")
			}
			dimensions[i][v] = true
		}
		size *= len(values)
		if size > 3000 {
			return nil, errors.New("too many comparison cells")
		}
	}
	arms, models, tasks := dimensions[0], dimensions[1], dimensions[2]
	if !arms[e.Baseline.Arm] || !models[e.Baseline.Model] {
		return nil, errors.New("baseline must name a declared arm and model")
	}
	cells := map[observationKey]ModelRow{}
	calls := map[string]bool{}
	configs := map[string][2]string{}
	versions := map[string][3]string{}
	for _, o := range e.Observations {
		id := o.Identity
		key := observationKey{ModelCell{o.Arm, id.Model}, o.TaskID}
		if !arms[o.Arm] || !models[id.Model] || !tasks[o.TaskID] {
			return nil, errors.New("undeclared arm, model or task")
		}
		if _, exists := cells[key]; exists {
			return nil, errors.New("duplicate model observation")
		}
		if err := validateObservation(o.HarnessObservation, calls); err != nil {
			return nil, err
		}
		for _, s := range []string{o.HarnessRevision, o.HarnessConfigHash, id.Provider, id.ProviderVersion, id.ModelVersion, id.Effort, id.CacheStratum, id.TaskHash, id.OracleHash, id.EnvironmentHash, id.BudgetHash, id.Revision} {
			if !validHarnessIdentity(s) || strings.TrimSpace(s) != s {
				return nil, errors.New("missing or malformed model comparison identity")
			}
		}
		config := [2]string{o.HarnessRevision, o.HarnessConfigHash}
		if prior, seen := configs[o.Arm]; seen && prior != config {
			return nil, errors.New("inconsistent arm configuration")
		}
		configs[o.Arm] = config
		version := [3]string{id.Provider, id.ProviderVersion, id.ModelVersion}
		if prior, seen := versions[id.Model]; seen && prior != version {
			return nil, errors.New("inconsistent model identity")
		}
		versions[id.Model] = version
		if q := o.Quality; q != nil && (math.IsNaN(*q) || *q < 0 || *q > 100) {
			return nil, errors.New("quality must be between 0 and 100")
		}
		row, err := measureModel(o)
		if err != nil {
			return nil, err
		}
		cells[key] = row
	}
	return cells, nil
}

func measureModel(o ModelObservation) (ModelRow, error) {
	row := ModelRow{ModelCell: ModelCell{o.Arm, o.Identity.Model}, TaskID: o.TaskID, Identity: &o.Identity, HarnessRevision: o.HarnessRevision, HarnessConfigHash: o.HarnessConfigHash, Status: "unknown", Excluded: []string{}}
	row.Quality, row.ElapsedMS = o.Quality, o.ElapsedMS
	captured, costed := len(o.Runs) > 0, true
	for i, r := range o.Runs {
		if r.Attempt < 0 || i > 0 && r.Attempt < o.Runs[i-1].Attempt || r.Provider != "" && r.Provider != o.Identity.Provider || r.Model != "" && r.Model != o.Identity.Model || r.Effort != "" && r.Effort != o.Identity.Effort {
			return ModelRow{}, errors.New("inconsistent run identity or order")
		}
		captured = captured && len(r.Usage) > 0
		for _, u := range r.Usage {
			if c := u.ActualCostUSD; c != nil && (u.UsageSource != telemetry.UsageSourceProvider || (u.UsageStatus != telemetry.UsageStatusActual && u.UsageStatus != telemetry.UsageStatusCostOnly) || math.IsNaN(*c) || *c > 1e9) {
				return ModelRow{}, errors.New("invalid actual provider cost")
			}
			costed = costed && u.ActualCostUSD != nil
		}
	}
	summary := telemetry.SummarizeEfficiency(o.Runs)
	row.KnownActualTokens, row.KnownActualCostUSD = summary.RawTokens, summary.ActualCostUSD
	if captured && costed {
		row.ActualCostUSD = summary.ActualCostUSD
	}
	if captured && summary.ActualCoverage == 1 && summary.UniqueModelCallCount > 0 {
		row.ActualTokens = intPtr(summary.RawTokens)
	}
	if n := len(o.Runs); n > 0 {
		last := o.Runs[n-1]
		switch {
		case last.Status == telemetry.StatusFail || last.AcceptanceStatus == telemetry.StatusFail || o.Accepted != nil && !*o.Accepted:
			row.Status = "failed"
		case summary.PromotionBlocked:
			row.Status = "conflict"
		case o.Accepted != nil && *o.Accepted && (last.AcceptanceStatus == "" || last.AcceptanceStatus == telemetry.StatusPass):
			row.Status = "passed"
		}
	}
	if row.Status != "passed" {
		row.Excluded = append(row.Excluded, row.Status)
	}
	if row.Quality == nil {
		row.Excluded = append(row.Excluded, "missing_quality")
	}
	if row.ElapsedMS == nil {
		row.Excluded = append(row.Excluded, "missing_elapsed")
	}
	if row.ActualCostUSD == nil {
		row.Excluded = append(row.Excluded, "missing_cost")
	}
	if row.ActualTokens == nil {
		row.Excluded = append(row.Excluded, "missing_tokens")
	}
	return row, nil
}

func commonConditions(id HarnessIdentity) HarnessIdentity {
	id.Model, id.ModelVersion, id.Provider, id.ProviderVersion = "", "", "", ""
	return id
}

func (r *ModelRow) compare(base ModelRow) {
	if base.Identity == nil {
		r.Excluded = append(r.Excluded, "missing_baseline")
		return
	}
	if r.Identity == nil {
		return
	}
	match := commonConditions(*r.Identity) == commonConditions(*base.Identity)
	r.ConditionsMatch = &match
	if !match {
		r.Excluded = append(r.Excluded, "incompatible_conditions")
	}
	if base.Status != "passed" {
		r.Excluded = append(r.Excluded, "baseline_"+base.Status)
	} else if len(base.Excluded) > 0 {
		r.Excluded = append(r.Excluded, "baseline_incomplete")
	}
	if len(r.Excluded) > 0 {
		return
	}
	r.Comparable = true
	q, c := *r.Quality-*base.Quality, *r.ActualCostUSD-*base.ActualCostUSD
	r.Delta = &ModelMeasurements{Quality: &q, ActualCostUSD: &c, ElapsedMS: intPtr(*r.ElapsedMS - *base.ElapsedMS), ActualTokens: intPtr(*r.ActualTokens - *base.ActualTokens)}
	ratio := func(den float64) *float64 {
		if den <= 0 {
			return nil
		}
		rate := *r.Quality / den
		if math.IsInf(rate, 0) {
			return nil
		}
		return &rate
	}
	r.PerSecond = ratio(float64(*r.ElapsedMS) / 1000)
	r.PerUSD = ratio(*r.ActualCostUSD)
	r.PerThousandTokens = ratio(float64(*r.ActualTokens) / 1000)
}
