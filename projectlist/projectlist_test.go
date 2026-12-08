package projectlist

import (
	"strings"
	"testing"
)

const sample = `project,project_id,project_name,github_org,project_dir,mailing_list_id,email_address,project_uid
OpenRL,openrl,OpenRL,openrl-dev,,1,list-address,u1
K2s,k2s,K2s,k2s-project,,2,list-address,u2
KubeRay,kuberay,KubeRay,kuberay-project,,3,list-address,u3
No Org,no-org,No Org,,,4,list-address,u4
,,,,,5,list-address,u5
`

func TestParseFindsColumnsByName(t *testing.T) {
	entries, err := Parse(strings.NewReader(sample))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 4 {
		t.Fatalf("got %d entries, want 4 (the row with no project is skipped): %v", len(entries), entries)
	}
	if entries[0] != (Entry{Project: "OpenRL", GitHubOrg: "openrl-dev"}) {
		t.Fatalf("first entry: %+v", entries[0])
	}

	reordered := "github_org,extra,project\nacme-dev,x,Acme\n"
	entries, err = Parse(strings.NewReader(reordered))
	if err != nil || len(entries) != 1 || entries[0].GitHubOrg != "acme-dev" || entries[0].Project != "Acme" {
		t.Fatalf("reordered columns: %v %v", entries, err)
	}
}

func TestParseRejectsOtherShapes(t *testing.T) {
	for name, body := range map[string]string{
		"empty":         "",
		"no org column": "project,project_id\nAcme,acme\n",
		"no projects":   "project,github_org\n,\n",
	} {
		if _, err := Parse(strings.NewReader(body)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestLookupIgnoresCaseAndWhitespaceButNotHyphens(t *testing.T) {
	entries, err := Parse(strings.NewReader(sample))
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"K2s":      "k2s-project",
		"k2s":      "k2s-project",
		"  K2S  ":  "k2s-project",
		"Kube Ray": "kuberay-project",
		"KUBERAY":  "kuberay-project",
		"Kube-Ray": "",
		"Argo":     "",
		"":         "",
		"No Org":   "",
	} {
		got, ok := Lookup(entries, name)
		if got != want || ok != (want != "") {
			t.Errorf("Lookup(%q) = %q, %v; want %q", name, got, ok, want)
		}
	}
}
