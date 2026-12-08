package holdouts

import (
	"strings"
	"testing"
)

const sample = `,Project,Maintainer Name,Company,Github Name,OWNERS/MAINTAINERS
Graduated,Kubernetes steering,Janet Kuo,Google,janetkuo,https://git.k8s.io/steering#members
,,Kat Cosgrove,VillageSQL,katcosgrove,
,Kubernetes maintainers,Tim Pepper,VMware,tpepper,
Graduated,Prometheus,Alex Greenbank,Grafana,alexgreenbank,https://prometheus.io/governance/#team-members
Graduated,Linkerd,Oliver Gould,Buoyant,olix0r,https://github.com/linkerd/linkerd2/blob/main/MAINTAINERS.md
,Steering Committee,Andrew Campbell,Microsoft,campbel,
Graduated,TiKV,Sid Dong,PingCAP,siddontang,
`

func TestParseKeepsEveryBlockAndTheProjectAboveATeam(t *testing.T) {
	got, err := Parse(strings.NewReader(sample))
	if err != nil {
		t.Fatal(err)
	}
	want := []Block{
		{Label: "Kubernetes steering"},
		{Label: "Kubernetes maintainers", Parent: "Kubernetes steering"},
		{Label: "Prometheus"},
		{Label: "Linkerd"},
		{Label: "Steering Committee", Parent: "Linkerd"},
		{Label: "TiKV"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("block %d: got %v, want %v", i, got[i], want[i])
		}
	}
}

func TestParseRejectsOtherShapes(t *testing.T) {
	for name, body := range map[string]string{
		"empty":        "",
		"wrong header": "a,b,c\nx,y,z\n",
		"no projects":  ",Project,Maintainer\n,,someone\n",
	} {
		if _, err := Parse(strings.NewReader(body)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestMatches(t *testing.T) {
	blocks, err := Parse(strings.NewReader(sample))
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{
		"Prometheus":                    true,
		"prometheus":                    true,
		"  TiKV  ":                      true,
		"Linkerd":                       true,
		"Kubernetes":                    true,
		"Kubernetes Steering Committee": true,
		"Linkerd Steering Committee":    true,
		"Steering Committee":            false,
		"Kubernetes steering":           true,
		"Kubernetes AI Toolchain Operator (KAITO)": false,
		"Istio: Steering Committee":                false,
		"Kube":                                     false,
		"Argo":                                     false,
		"":                                         false,
	} {
		if got := Matches(blocks, name); got != want {
			t.Errorf("Matches(%q) = %v, want %v", name, got, want)
		}
	}
}
