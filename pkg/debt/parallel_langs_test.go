package debt

import (
	"strings"
	"testing"
	"time"
)

func TestLangTypes_RecordFieldsPerLanguage(t *testing.T) {
	cases := map[string]string{
		"q.py":    "@dataclass\nclass ApprovalQueue:\n    id: str\n    state: str\n    created: int\n\n    def add(self):\n        self.lesson = 1\n",
		"q.rs":    "pub struct ApprovalQueue {\n    pub id: String,\n    state: String,\n    created: i64,\n}\n\nimpl ApprovalQueue {\n    fn add(&self) {}\n}\n",
		"Q.java":  "public class ApprovalQueue {\n    private String id;\n    private String state;\n    private long created = 0;\n    public void add() {}\n}\n",
		"Q.kt":    "data class ApprovalQueue(val id: String, val state: String, val created: Long)\n",
		"Q.cs":    "public class ApprovalQueue\n{\n    public string Id { get; set; }\n    public string State { get; set; }\n    public long Created { get; set; }\n}\n",
		"Q.swift": "struct ApprovalQueue {\n    let id: String\n    var state: String\n    var created: Int\n    func add() {}\n}\n",
	}
	for file, src := range cases {
		ts := types(file, []byte(src), strings.Split(src, "\n"))
		if len(ts) != 1 || ts[0].Name != "ApprovalQueue" {
			t.Errorf("%s: types = %+v", file, ts)
			continue
		}
		got := strings.Join(ts[0].Members, ",")
		if !strings.Contains(got, "created") || !strings.Contains(got, "id") || !strings.Contains(got, "state") || strings.Contains(got, "add") {
			t.Errorf("%s: fields = %s", file, got)
		}
	}
}

func TestLangEnums_IdentifierMembersAreLists(t *testing.T) {
	cases := map[string]string{
		"r.py":    "class Role(Enum):\n    PLANNER = \"planner\"\n    EXECUTOR = auto()\n    REVIEWER = 3\n",
		"r.rs":    "pub enum Role {\n    Planner,\n    Executor(String),\n    Reviewer { id: u32 },\n}\n",
		"R.java":  "public enum Role {\n    PLANNER, EXECUTOR, REVIEWER;\n    public String label() { return name(); }\n}\n",
		"R.kt":    "enum class Role { PLANNER, EXECUTOR, REVIEWER }\n",
		"R.cs":    "public enum Role\n{\n    Planner,\n    Executor,\n    Reviewer\n}\n",
		"R.swift": "enum Role {\n    case planner, executor\n    case reviewer\n}\n",
	}
	for file, src := range cases {
		ls := lists(file, strings.Split(src, "\n"))
		found := false
		for _, l := range ls {
			if strings.Join(l.Members, ",") == "executor,planner,reviewer" {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: lists = %+v, want the three roles", file, ls)
		}
	}
}

func TestParallels_PythonQueueMatchesGoQueueAsMirror(t *testing.T) {
	py := "class ApprovalQueue:\n    id: str\n    state: str\n    created: int\n    decided: int\n"
	goSrc := "package q\n\ntype ApprovalQueue struct {\n\tID, State string\n\tCreated, Decided int\n}\n"
	py2 := "class ApprovalQueue:\n    id: str\n    state: str\n    created: int\n    lesson: str\n"
	e := map[string]*fileEntry{
		"tools/q.py": {Types: types("tools/q.py", []byte(py), strings.Split(py, "\n"))},
		"agent/q.py": {Types: types("agent/q.py", []byte(py2), strings.Split(py2, "\n"))},
		"pkg/q/q.go": {Types: types("pkg/q/q.go", []byte(goSrc), strings.Split(goSrc, "\n"))},
	}
	kinds := map[Kind]int{}
	for _, it := range parallels([]string{"agent/q.py", "pkg/q/q.go", "tools/q.py"}, e) {
		kinds[it.Kind]++
	}
	if kinds[KindParallel] < 2 || kinds[KindMirror] < 1 {
		t.Fatalf("two Python queues are parallel, the Go one a mirror: %v", kinds)
	}
}

func TestLangTypes_BodilessDeclarationsTakeNoNextBlock(t *testing.T) {
	cases := map[string]string{
		"a.kt": "data class UserDto(val id: String)\n\nfun fetch() {\n    val request = 1\n    val response = 2\n}\n",
		"a.rs": "pub struct UserId(pub u64);\n\nimpl UserId {\n    fn max() -> u64 { 0 }\n}\n",
		"a.cs": "public record Point(int X, int Y);\n\npublic class Client\n{\n    private string name;\n    private int logger;\n}\n",
	}
	want := map[string]string{"a.kt": "id", "a.rs": "", "a.cs": "x,y"}
	for file, src := range cases {
		ts := types(file, []byte(src), strings.Split(src, "\n"))
		if len(ts) == 0 || strings.Join(ts[0].Members, ",") != want[file] {
			t.Errorf("%s: first type = %+v, want fields %q", file, ts, want[file])
		}
	}
}

func TestLangEnums_SwiftOnlyCaseLines(t *testing.T) {
	src := "enum Theme {\n    case light, dark, system\n    var label: String { \"x\" }\n    func apply() {}\n    static func current() -> Theme { .light }\n}\n"
	for _, l := range lists("t.swift", strings.Split(src, "\n")) {
		if strings.Join(l.Members, ",") != "dark,light,system" {
			t.Fatalf("Swift enum members are its cases only: %+v", l)
		}
	}
}

func TestLangEnums_LongOneLineBlockIsLinear(t *testing.T) {
	// Linear means four times the line takes about four times as long,
	// whatever the machine (CI runs with -race and coverage).
	// The fastest of three runs drops a run the shared runner preempted.
	took := func(n int) time.Duration {
		return fastestOfThree(func() {
			lists("r.kt", []string{"enum Role { A, B, C }" + strings.Repeat(" {x}", n)})
		})
	}
	took(1000) // warm up
	small, large := took(12500), took(50000)
	if large > 10*small+50*time.Millisecond {
		t.Fatalf("4x the line took %v vs %v: not linear", large, small)
	}
}

func TestLangEnums_StopAtMatchingBrace(t *testing.T) {
	lines := []string{"enum class Role { A, B, C } // sample { X, Y, Z }"}
	got := langEnums("role.kt", lines)
	if len(got) != 1 || strings.Join(got[0].Members, ",") != "a,b,c" {
		t.Fatalf("only declared members belong to Role: %+v", got)
	}
}
