package cli

// composeTableLabels is every word the table prints. Values written to
// autopus.yaml never come from here, so only the screen depends on locale.
type composeTableLabels struct {
	group, agent, tier                     string
	override, ompRequested                 string
	tierDefault, tierInvalid               string
	platformDefault                        string
	sessionModel, legacyPreset, routeError string
	noAgentModels, changedLegend           string
}

var composeTableLabelsKo = composeTableLabels{
	group: "그룹", agent: "에이전트", tier: "등급",
	override: "개별 설정: %s", ompRequested: "요청 route · catalog 확인 전",
	tierDefault: "기본값(%s)", tierInvalid: "잘못된 값→%s",
	platformDefault: "플랫폼 기본값",
	sessionModel:    "세션 모델", routeError: "route 오류",
	legacyPreset:  "모델과 추론 강도는 도구의 세션 설정을 따릅니다. 등급과 effort는 이전 프리셋 값이며 명시한 리뷰 모델은 따로 표시합니다.",
	noAgentModels: "설치된 플랫폼은 에이전트별 모델을 쓰지 않습니다", changedLegend: "* = 바뀌는 칸",
}

var composeTableLabelsEn = composeTableLabels{
	group: "Group", agent: "Agent", tier: "Tier",
	override: "override: %s", ompRequested: "requested route · before catalog check",
	tierDefault: "default(%s)", tierInvalid: "invalid→%s",
	platformDefault: "platform default",
	sessionModel:    "session model", routeError: "route error",
	legacyPreset:  "Roles use the session model and effort. Tiers and efforts are legacy preset values. Explicit review models appear separately.",
	noAgentModels: "No installed platform uses per-agent models", changedLegend: "* = changed cell",
}

// composeTableLabelsFor answers Korean for "ko" and English otherwise.
func composeTableLabelsFor(lang string) composeTableLabels {
	if lang == "ko" {
		return composeTableLabelsKo
	}
	return composeTableLabelsEn
}
