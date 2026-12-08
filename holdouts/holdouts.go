// Package holdouts reads the CNCF foundation's project-maintainers.csv, which
// lists the projects that have not adopted a .project repo and still keep their
// registered maintainers there.
package holdouts

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
)

const (
	// Owner, Repo, Path and Ref locate the file in github.com/cncf/foundation.
	Owner = "cncf"
	Repo  = "foundation"
	Path  = "project-maintainers.csv"
	Ref   = "main"
)

// Block is one group of maintainers in the CSV. A block whose maturity column is
// set starts a project and has no Parent; a block with a blank maturity is a
// further team of the project above it, named by Parent.
type Block struct {
	Label  string
	Parent string
}

// aliases maps blocks to the names maintainer-d uses for them, where the two
// differ. The key is the normalized label, or "parent/label" for a team. Each
// entry was checked against the production project list; add one when a CSV
// block and its maintainer-d project are named differently.
var aliases = map[string][]string{
	"kubernetes steering":                        {"Kubernetes Steering Committee"},
	"kubernetes steering/kubernetes maintainers": {"Kubernetes"},
	"linkerd/steering committee":                 {"Linkerd Steering Committee"},
}

// Parse returns the blocks in the CSV.
func Parse(r io.Reader) ([]Block, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read project-maintainers.csv: %w", err)
	}
	if len(rows) == 0 {
		return nil, errors.New("project-maintainers.csv is empty")
	}
	header := rows[0]
	if len(header) < 2 || !strings.EqualFold(strings.TrimSpace(header[1]), "Project") {
		return nil, errors.New("project-maintainers.csv: second column is not \"Project\"")
	}
	var blocks []Block
	parent := ""
	for _, row := range rows[1:] {
		if len(row) < 2 {
			continue
		}
		label := strings.TrimSpace(row[1])
		if label == "" {
			continue
		}
		if strings.TrimSpace(row[0]) != "" {
			parent = label
			blocks = append(blocks, Block{Label: label})
			continue
		}
		blocks = append(blocks, Block{Label: label, Parent: parent})
	}
	if len(blocks) == 0 {
		return nil, errors.New("project-maintainers.csv lists no projects")
	}
	return blocks, nil
}

// Matches reports whether a maintainer-d project is listed in the CSV. A block
// that starts a project matches the project of the same name (ignoring case and
// spacing); every block also matches the names given for it in aliases. A team
// block is never matched by its bare label, which is not a project name.
func Matches(blocks []Block, projectName string) bool {
	name := normalize(projectName)
	if name == "" {
		return false
	}
	for _, block := range blocks {
		if block.Parent == "" && normalize(block.Label) == name {
			return true
		}
		for _, alias := range aliases[aliasKey(block)] {
			if normalize(alias) == name {
				return true
			}
		}
	}
	return false
}

func aliasKey(block Block) string {
	if block.Parent == "" {
		return normalize(block.Label)
	}
	return normalize(block.Parent) + "/" + normalize(block.Label)
}

func normalize(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}
