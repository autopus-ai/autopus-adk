package debt

import (
	"strings"
	"testing"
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
